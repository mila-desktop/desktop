//go:build !windows && !linux

package protocol

// Register is a no-op on unsupported platforms.
func Register(string) error { return nil }