//go:build freebsd || linux || darwin

package host

import "syscall"

// writable reports whether the process may create entries in dir.
func writable(dir string) error {
	return syscall.Access(dir, 0x2)
}
