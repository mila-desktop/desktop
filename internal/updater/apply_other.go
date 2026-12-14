//go:build !windows && !linux

package updater

import "errors"

// CanReplaceExecutable always returns false on unsupported platforms in this desktop updater.
func CanReplaceExecutable(_ string) bool {
	return false
}

// ApplyAndRelaunch is only supported on Windows and Linux desktop builds.
func ApplyAndRelaunch(_, _ string, _ int, _ bool) error {
	return errors.New("automatic in-app replacement is not supported on this platform")
}
