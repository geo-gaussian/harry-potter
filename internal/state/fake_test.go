package state

import (
	"bytes"
	"os"
	"time"
)

type fakeFile struct {
	data     []byte
	writeErr error
	syncErr  error
	closeErr error
	statErr  error
	readErr  error
	statSize int64
	hasSize  bool
	fd       uintptr
}

func (f *fakeFile) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	f.data = append(f.data, p...)
	return len(p), nil
}

func (f *fakeFile) Close() error {
	return f.closeErr
}

func (f *fakeFile) ReadAt(p []byte, off int64) (int, error) {
	if f.readErr != nil {
		return 0, f.readErr
	}
	return bytes.NewReader(f.data).ReadAt(p, off)
}

func (f *fakeFile) Stat() (os.FileInfo, error) {
	if f.statErr != nil {
		return nil, f.statErr
	}
	size := int64(len(f.data))
	if f.hasSize {
		size = f.statSize
	}
	return fakeInfo{size: size}, nil
}

func (f *fakeFile) Sync() error {
	return f.syncErr
}

func (f *fakeFile) Fd() uintptr {
	return f.fd
}

type fakeInfo struct {
	size int64
}

func (i fakeInfo) Name() string       { return "fake" }
func (i fakeInfo) Size() int64        { return i.size }
func (i fakeInfo) Mode() os.FileMode  { return 0o600 }
func (i fakeInfo) ModTime() time.Time { return time.Time{} }
func (i fakeInfo) IsDir() bool        { return false }
func (i fakeInfo) Sys() any           { return nil }

type fakeFileSystem struct {
	openFn   func(name string) (stateFile, error)
	renameFn func(oldpath, newpath string) error
	opened   []string
}

func (f *fakeFileSystem) openFile(name string, _ int, _ os.FileMode) (stateFile, error) {
	f.opened = append(f.opened, name)
	return f.openFn(name)
}

func (f *fakeFileSystem) rename(oldpath, newpath string) error {
	if f.renameFn != nil {
		return f.renameFn(oldpath, newpath)
	}
	return nil
}

func newFakeStore(openFn func(string) (stateFile, error)) (*FileStore, *fakeFileSystem) {
	fs := &fakeFileSystem{openFn: openFn}
	return &FileStore{dir: "/state", fs: fs}, fs
}
