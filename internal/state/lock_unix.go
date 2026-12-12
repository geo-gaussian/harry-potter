//go:build freebsd || linux || darwin

package state

import (
	"errors"
	"syscall"
)

// lockFile takes a non-blocking exclusive flock on file.
func lockFile(file stateFile) error {
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return ErrLocked
		}
		return err
	}
	return nil
}

// unlockFile releases the flock held by file.
func unlockFile(file stateFile) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
}
