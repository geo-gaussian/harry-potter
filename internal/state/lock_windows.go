//go:build windows

package state

import (
	"golang.org/x/sys/windows"
)

// lockFile takes a non-blocking exclusive lock on file.
func lockFile(file stateFile) error {
	err := windows.LockFileEx(
		windows.Handle(file.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0,
		1,
		0,
		new(windows.Overlapped),
	)
	if err == windows.ERROR_LOCK_VIOLATION {
		return ErrLocked
	}
	return err
}

// unlockFile releases the lock held by file.
func unlockFile(file stateFile) error {
	return windows.UnlockFileEx(
		windows.Handle(file.Fd()),
		0,
		1,
		0,
		new(windows.Overlapped),
	)
}
