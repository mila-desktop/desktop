package anime

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"mila/internal/cache"
	"mila/internal/logger"
)

const (
	fribbAnimeListURL     = "https://raw.githubusercontent.com/Fribb/anime-lists/master/anime-list-full.json"
	cinemetaSearchSeries  = "https://v3-cinemeta.strem.io/catalog/series/top/search=%s.json"
	cinemetaSearchMovie   = "https://v3-cinemeta.strem.io/catalog/movie/top/search=%s.json"
	metahubLogoMediumTpl  = "https://images.metahub.space/logo/medium/%s/img"
	metahubLogoLargeTpl   = "https://images.metahub.space/logo/large/%s/img"
	fribbIndexFreshPeriod = 7 * 24 * time.Hour
	logoMissTTL           = 30 * time.Minute
	maxBatchLogoWorkers   = 6
)

// LogoQuery identifies an anime for transparent PNG title logo resolution.
type LogoQuery struct {
	Key          string `json:"key,omitempty"`
	MalID        int    `json:"mal_id,omitempty"`
	ShikiID      int    `json:"shiki_id,omitempty"`
	Title        string `json:"title,omitempty"`
	TitleEnglish string `json:"title_en,omitempty"`
}

// LogoResolver discovers and caches transparent PNG anime title logos (clearlogos)
// using Fribb's MAL->IMDb mapping, Cinemeta fallback search, and Metahub verification.
type LogoResolver struct {
	http      *http.Client
	indexHTTP *http.Client
	log       *logger.Logger
	urlCache  *cache.Cache[string, string]
	indexDir  string

	mu          sync.RWMutex
	loadMu      sync.Mutex
	malToIMDb   map[int]string
	indexLoaded time.Time
}

// NewLogoResolver initializes a persistent PNG clearlogo resolver.
func NewLogoResolver() *LogoResolver {
	urlCacheDir, err := cache.DefaultDiskCacheDir("anime_logo_urls")
	if err != nil {
		urlCacheDir = ""
	}
	indexDir, err := cache.DefaultDiskCacheDir("anime_logo_index")
	if err != nil {
		indexDir = ""
	}
	return &LogoResolver{
		http:      &http.Client{Timeout: 6 * time.Second},
		indexHTTP: &http.Client{Timeout: 25 * time.Second},
		log:       logger.Make("anime.logos"),
		urlCache: cache.New[string, string](
			cache.WithMaxEntries[string, string](4096),
			cache.WithDiskDir[string, string](urlCacheDir),
		),
		indexDir: indexDir,
	}
}

// Peek returns a cached PNG title logo URL synchronously without performing network I/O.
func (r *LogoResolver) Peek(malID, shikiID int, title string) (string, bool) {
	if r == nil {
		return "", false
	}
	for _, key := range logoCacheKeys(LogoQuery{MalID: malID, ShikiID: shikiID, Title: title}) {
		if val, ok := r.urlCache.Get(key); ok {
			return val, val != ""
		}
	}
	return "", false
}

// ResolveIMDb resolves the IMDb ID (e.g. "tt0434665") for an anime using Fribb's index
// with a Cinemeta title-search fallback.
func (r *LogoResolver) ResolveIMDb(ctx context.Context, q LogoQuery) string {
	if r == nil {
		return ""
	}
	if imdbID := r.lookupIMDbByID(ctx, q.MalID, q.ShikiID); imdbID != "" {
		return imdbID
	}
	for _, candTitle := range []string{q.TitleEnglish, q.Title} {
		if strings.TrimSpace(candTitle) == "" {
			continue
		}
		if foundIMDb := r.searchCinemetaIMDb(ctx, candTitle); foundIMDb != "" {
			return foundIMDb
		}
	}
	return ""
}

// Resolve finds and verifies a transparent PNG title logo URL for the requested anime.
func (r *LogoResolver) Resolve(ctx context.Context, q LogoQuery) string {
	if r == nil {
		return ""
	}
	keys := logoCacheKeys(q)
	if len(keys) == 0 {
		return ""
	}
	for _, k := range keys {
		if cached, ok := r.urlCache.Get(k); ok {
			return cached
		}
	}

	imdbID := r.lookupIMDbByID(ctx, q.MalID, q.ShikiID)
	var logoURL string
	if imdbID != "" {
		logoURL = r.verifyMetahubLogo(ctx, imdbID)
	}

	if logoURL == "" {
		for _, candTitle := range []string{q.TitleEnglish, q.Title} {
			if strings.TrimSpace(candTitle) == "" {
				continue
			}
			if foundIMDb := r.searchCinemetaIMDb(ctx, candTitle); foundIMDb != "" && foundIMDb != imdbID {
				if verified := r.verifyMetahubLogo(ctx, foundIMDb); verified != "" {
					logoURL = verified
					break
				}
			}
		}
	}

	ttl := cache.TTLMetadata
	if logoURL == "" {
		ttl = logoMissTTL
	}
	for _, k := range keys {
		r.urlCache.Set(k, logoURL, ttl)
	}
	return logoURL
}

// ResolveBatch resolves transparent PNG title logos concurrently for multiple anime items.
func (r *LogoResolver) ResolveBatch(ctx context.Context, items []LogoQuery) map[string]string {
	out := make(map[string]string, len(items))
	if r == nil || len(items) == 0 {
		return out
	}

	// Warm index once before fanning out workers so everyone shares the loaded map.
	r.ensureIndexLoaded(ctx)

	var mu sync.Mutex
	sem := make(chan struct{}, maxBatchLogoWorkers)
	var wg sync.WaitGroup

	for _, item := range items {
		resultKey := logoResultKey(item)
		if resultKey == "" {
			continue
		}
		q := item
		wg.Add(1)
		go func(k string, query LogoQuery) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			url := r.Resolve(ctx, query)
			if url != "" {
				mu.Lock()
				out[k] = url
				mu.Unlock()
			}
		}(resultKey, q)
	}
	wg.Wait()
	return out
}

func logoResultKey(q LogoQuery) string {
	if strings.TrimSpace(q.Key) != "" {
		return strings.TrimSpace(q.Key)
	}
	if q.ShikiID > 0 {
		return strconv.Itoa(q.ShikiID)
	}
	if q.MalID > 0 {
		return strconv.Itoa(q.MalID)
	}
	return NormalizeTitle(firstNonEmpty(q.TitleEnglish, q.Title))
}

func logoCacheKeys(q LogoQuery) []string {
	var keys []string
	seen := make(map[string]bool, 3)
	add := func(k string) {
		if k != "" && !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	if q.MalID > 0 {
		add("mal:" + strconv.Itoa(q.MalID))
	}
	if q.ShikiID > 0 {
		add("shiki:" + strconv.Itoa(q.ShikiID))
	}
	for _, t := range []string{q.TitleEnglish, q.Title} {
		if n := NormalizeTitle(t); n != "" {
			add("title:" + n)
		}
	}
	return keys
}

func (r *LogoResolver) lookupIMDbByID(ctx context.Context, malID, shikiID int) string {
	r.ensureIndexLoaded(ctx)
	r.mu.RLock()
	defer r.mu.RUnlock()
	if malID > 0 {
		if id := r.malToIMDb[malID]; id != "" {
			return id
		}
	}
	// Shikimori anime IDs mirror MyAnimeList IDs for mainline catalog entries.
	if shikiID > 0 && shikiID != malID {
		if id := r.malToIMDb[shikiID]; id != "" {
			return id
		}
	}
	return ""
}

func (r *LogoResolver) ensureIndexLoaded(ctx context.Context) {
	r.mu.RLock()
	loaded := r.malToIMDb != nil && time.Since(r.indexLoaded) < fribbIndexFreshPeriod
	r.mu.RUnlock()
	if loaded {
		return
	}

	r.loadMu.Lock()
	defer r.loadMu.Unlock()

	r.mu.RLock()
	loaded = r.malToIMDb != nil && time.Since(r.indexLoaded) < fribbIndexFreshPeriod
	r.mu.RUnlock()
	if loaded {
		return
	}

	// 1. Try compact persisted disk index first.
	if r.indexDir != "" {
		cachePath := filepath.Join(r.indexDir, "fribb_imdb_v1.json")
		if st, err := os.Stat(cachePath); err == nil && time.Since(st.ModTime()) < fribbIndexFreshPeriod {
			if raw, readErr := os.ReadFile(cachePath); readErr == nil {
				var saved map[int]string
				if json.Unmarshal(raw, &saved) == nil && len(saved) > 0 {
					r.mu.Lock()
					r.malToIMDb = saved
					r.indexLoaded = st.ModTime()
					r.mu.Unlock()
					return
				}
			}
		}
	}

	// 2. Fetch Fribb anime-lists index from upstream.
	parsed, err := r.fetchFribbIndex(ctx)
	if err != nil {
		if r.log != nil {
			r.log.Warn("logos.fribb_fetch_failed", "err", err.Error())
		}
		// Keep any stale disk copy rather than failing completely.
		if r.indexDir != "" {
			if raw, readErr := os.ReadFile(filepath.Join(r.indexDir, "fribb_imdb_v1.json")); readErr == nil {
				var stale map[int]string
				if json.Unmarshal(raw, &stale) == nil && len(stale) > 0 {
					r.mu.Lock()
					r.malToIMDb = stale
					r.indexLoaded = time.Now()
					r.mu.Unlock()
					return
				}
			}
		}
		return
	}

	r.mu.Lock()
	r.malToIMDb = parsed
	r.indexLoaded = time.Now()
	r.mu.Unlock()

	if r.indexDir != "" {
		if err := os.MkdirAll(r.indexDir, 0o755); err == nil {
			if encoded, mErr := json.Marshal(parsed); mErr == nil {
				_ = os.WriteFile(filepath.Join(r.indexDir, "fribb_imdb_v1.json"), encoded, 0o644)
			}
		}
	}
}

type fribbEntry struct {
	MalID  int             `json:"mal_id"`
	IMDbID json.RawMessage `json:"imdb_id"`
}

func (r *LogoResolver) fetchFribbIndex(ctx context.Context) (map[int]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fribbAnimeListURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MilaDesktop/1.0")
	resp, err := r.indexHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fribb status %d", resp.StatusCode)
	}

	var entries []fribbEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return nil, err
	}

	out := make(map[int]string, 10000)
	for _, e := range entries {
		if e.MalID <= 0 || len(e.IMDbID) == 0 {
			continue
		}
		if imdb := extractIMDbID(e.IMDbID); imdb != "" {
			out[e.MalID] = imdb
		}
	}
	return out, nil
}

func extractIMDbID(raw json.RawMessage) string {
	var single string
	if json.Unmarshal(raw, &single) == nil {
		single = strings.TrimSpace(single)
		if strings.HasPrefix(single, "tt") {
			return single
		}
	}
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		for _, item := range list {
			item = strings.TrimSpace(item)
			if strings.HasPrefix(item, "tt") {
				return item
			}
		}
	}
	return ""
}

type cinemetaCatalogResp struct {
	Metas []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Logo string `json:"logo"`
	} `json:"metas"`
}

func (r *LogoResolver) searchCinemetaIMDb(ctx context.Context, title string) string {
	normQuery := NormalizeTitle(title)
	if normQuery == "" {
		return ""
	}
	escaped := url.PathEscape(strings.TrimSpace(title))
	for _, tpl := range []string{cinemetaSearchSeries, cinemetaSearchMovie} {
		endpoint := fmt.Sprintf(tpl, escaped)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "MilaDesktop/1.0")
		resp, err := r.http.Do(req)
		if err != nil {
			continue
		}
		var payload cinemetaCatalogResp
		decErr := json.NewDecoder(resp.Body).Decode(&payload)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK || decErr != nil {
			continue
		}
		for i, meta := range payload.Metas {
			if i >= 4 {
				break
			}
			if !strings.HasPrefix(meta.ID, "tt") {
				continue
			}
			normMeta := NormalizeTitle(meta.Name)
			if normMeta == normQuery || strings.Contains(normMeta, normQuery) || strings.Contains(normQuery, normMeta) {
				return meta.ID
			}
		}
	}
	return ""
}

func (r *LogoResolver) verifyMetahubLogo(ctx context.Context, imdbID string) string {
	if !strings.HasPrefix(imdbID, "tt") {
		return ""
	}
	for _, tpl := range []string{metahubLogoMediumTpl, metahubLogoLargeTpl} {
		candidate := fmt.Sprintf(tpl, imdbID)
		if r.checkPNGURL(ctx, candidate) {
			return candidate
		}
	}
	return ""
}

func (r *LogoResolver) checkPNGURL(ctx context.Context, rawURL string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, rawURL, nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", "MilaDesktop/1.0")
	resp, err := r.http.Do(req)
	if err == nil {
		ct := strings.ToLower(resp.Header.Get("Content-Type"))
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK && strings.HasPrefix(ct, "image/") && ct != "image/svg+xml" {
			return true
		}
		if resp.StatusCode == http.StatusNotFound {
			return false
		}
	}

	// Fallback ranged GET check if HEAD wasn't informative.
	getReq, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return false
	}
	getReq.Header.Set("User-Agent", "MilaDesktop/1.0")
	getReq.Header.Set("Range", "bytes=0-31")
	getResp, err := r.http.Do(getReq)
	if err != nil {
		return false
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK && getResp.StatusCode != http.StatusPartialContent {
		return false
	}
	buf, _ := io.ReadAll(io.LimitReader(getResp.Body, 16))
	return len(buf) >= 8 && string(buf[:8]) == "\x89PNG\r\n\x1a\n"
}
