package discordrpc

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	DefaultClientID = "1582154849406165035"
	MilaAssetKey    = "mila-discord-icon"

	opHandshake = 0
	opFrame     = 1
	opClose     = 2
)

type Button struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type ActivityPayload struct {
	Title       string   `json:"title"`
	Episode     string   `json:"episode"`
	LargeImage  string   `json:"largeImage"`
	LargeText   string   `json:"largeText"`
	SmallImage  string   `json:"smallImage"`
	SmallText   string   `json:"smallText"`
	Playing     bool     `json:"playing"`
	CurrentTime float64  `json:"currentTime"`
	Duration    float64  `json:"duration"`
	Buttons     []Button `json:"buttons"`
}

type Client struct {
	mu          sync.Mutex
	clientID    string
	conn        io.ReadWriteCloser
	nonce       uint64
	lastAttempt time.Time
}

func New(clientID string) *Client {
	id := strings.TrimSpace(clientID)
	if id == "" {
		id = strings.TrimSpace(os.Getenv("MILA_DISCORD_CLIENT_ID"))
	}
	if id == "" {
		id = DefaultClientID
	}
	return &Client{clientID: id}
}

func (c *Client) SetClientID(clientID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := strings.TrimSpace(clientID)
	if id == c.clientID {
		return
	}
	c.closeLocked()
	c.clientID = id
}

func (c *Client) SetActivity(p ActivityPayload) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.clientID == "" {
		return nil
	}
	if err := c.ensureConnectedLocked(); err != nil {
		return err
	}

	title := trimLimit(strings.TrimSpace(p.Title), 128)
	if title == "" {
		return nil
	}
	episode := trimLimit(strings.TrimSpace(p.Episode), 128)

	activity := map[string]interface{}{
		"type":                3,
		"status_display_type": 2,
		"details":             title,
	}
	if episode != "" {
		if !p.Playing {
			activity["state"] = trimLimit("▶ "+episode, 128)
		} else {
			activity["state"] = episode
		}
	} else if !p.Playing {
		activity["state"] = "▶ Paused"
	}

	if p.Duration > 1 && p.CurrentTime >= 0 {
		now := time.Now().Unix()
		cur := int64(p.CurrentTime)
		dur := int64(p.Duration)
		if cur > dur {
			cur = dur
		}
		startTs := now - cur
		endTs := startTs + dur
		activity["timestamps"] = map[string]int64{
			"start": startTs,
			"end":   endTs,
		}
	}

	assets := map[string]string{}
	if isValidAssetURL(p.LargeImage) {
		assets["large_image"] = p.LargeImage
	} else {
		assets["large_image"] = MilaAssetKey
	}
	if lt := trimLimit(strings.TrimSpace(p.LargeText), 128); lt != "" {
		assets["large_text"] = lt
	} else {
		assets["large_text"] = title
	}
	if isValidAssetURL(p.SmallImage) {
		assets["small_image"] = p.SmallImage
	} else {
		assets["small_image"] = MilaAssetKey
	}
	if st := trimLimit(strings.TrimSpace(p.SmallText), 128); st != "" {
		assets["small_text"] = st
	} else if p.Playing {
		assets["small_text"] = "Mila"
	} else {
		assets["small_text"] = "Paused"
	}
	activity["assets"] = assets

	var validButtons []Button
	for _, b := range p.Buttons {
		lbl := trimLimit(strings.TrimSpace(b.Label), 32)
		u := strings.TrimSpace(b.URL)
		if lbl != "" && isHTTPURL(u) {
			validButtons = append(validButtons, Button{Label: lbl, URL: u})
			if len(validButtons) == 2 {
				break
			}
		}
	}
	if len(validButtons) > 0 {
		activity["buttons"] = validButtons
	}

	return c.sendActivityLocked(activity)
}

func (c *Client) Clear() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.clientID == "" || c.conn == nil {
		return nil
	}
	return c.sendActivityLocked(nil)
}

func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn != nil {
		_ = c.sendActivityLocked(nil)
		c.closeLocked()
	}
}

func (c *Client) ensureConnectedLocked() error {
	if c.conn != nil {
		return nil
	}
	if !c.lastAttempt.IsZero() && time.Since(c.lastAttempt) < 8*time.Second {
		return errors.New("discord ipc backoff")
	}
	c.lastAttempt = time.Now()

	conn, err := dialIPC(1500 * time.Millisecond)
	if err != nil {
		return err
	}

	handshake := map[string]interface{}{
		"v":         1,
		"client_id": c.clientID,
	}
	if err := writeFrame(conn, opHandshake, handshake); err != nil {
		_ = conn.Close()
		return err
	}
	if _, _, err := readFrame(conn); err != nil {
		_ = conn.Close()
		return err
	}

	c.conn = conn
	return nil
}

func (c *Client) sendActivityLocked(activity interface{}) error {
	c.nonce++
	frame := map[string]interface{}{
		"cmd": "SET_ACTIVITY",
		"args": map[string]interface{}{
			"pid":      os.Getpid(),
			"activity": activity,
		},
		"nonce": fmt.Sprintf("mila-%d-%d", os.Getpid(), c.nonce),
	}

	if err := writeFrame(c.conn, opFrame, frame); err != nil {
		c.closeLocked()
		return err
	}
	if _, _, err := readFrame(c.conn); err != nil {
		c.closeLocked()
		return err
	}
	return nil
}

func (c *Client) closeLocked() {
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
	}
}

func writeFrame(w io.Writer, opcode uint32, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.Grow(8 + len(body))
	_ = binary.Write(&buf, binary.LittleEndian, opcode)
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(body)))
	buf.Write(body)
	_, err = w.Write(buf.Bytes())
	return err
}

func readFrame(r io.Reader) (uint32, []byte, error) {
	header := make([]byte, 8)
	if _, err := io.ReadFull(r, header); err != nil {
		return 0, nil, err
	}
	opcode := binary.LittleEndian.Uint32(header[0:4])
	length := binary.LittleEndian.Uint32(header[4:8])
	if length > 1<<20 {
		return opcode, nil, errors.New("discord ipc frame too large")
	}
	body := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(r, body); err != nil {
			return opcode, nil, err
		}
	}
	if opcode == opClose {
		return opcode, body, io.EOF
	}
	return opcode, body, nil
}

func isHTTPURL(s string) bool {
	return strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")
}

func isValidAssetURL(s string) bool {
	s = strings.TrimSpace(s)
	return len(s) > 0 && len(s) <= 256 && isHTTPURL(s)
}

func trimLimit(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 1 {
		return string(runes[:max])
	}
	return string(runes[:max-1]) + "…"
}
