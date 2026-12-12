//go:build windows

package host

import "os"

// writable reports whether the process may create entries in dir.
func writable(dir string) error {
	file, err := os.CreateTemp(dir, ".hp-write-*")
	if err != nil {
		return err
	}
	name := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	return os.Remove(name)
}
