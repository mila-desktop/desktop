//go:build windows

package discordrpc

import (
	"fmt"
	"io"
	"os"
	"syscall"
	"time"
)

type pipeConn struct {
	f *os.File
}

func (p *pipeConn) Read(b []byte) (int, error)  { return p.f.Read(b) }
func (p *pipeConn) Write(b []byte) (int, error) { return p.f.Write(b) }
func (p *pipeConn) Close() error                { return p.f.Close() }

func dialIPC(_ time.Duration) (io.ReadWriteCloser, error) {
	for i := 0; i < 10; i++ {
		name := fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, i)
		ptr, err := syscall.UTF16PtrFromString(name)
		if err != nil {
			continue
		}
		handle, err := syscall.CreateFile(
			ptr,
			syscall.GENERIC_READ|syscall.GENERIC_WRITE,
			0,
			nil,
			syscall.OPEN_EXISTING,
			0,
			0,
		)
		if err != nil {
			continue
		}
		return &pipeConn{f: os.NewFile(uintptr(handle), name)}, nil
	}
	return nil, fmt.Errorf("discord ipc pipe not found")
}
