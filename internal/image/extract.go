package image

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/geo-gaussian/harry-potter/internal/runner"
)

// ErrUnsafeArchive reports an archive entry that cannot be extracted safely.
var ErrUnsafeArchive = errors.New("unsafe archive entry")

const (
	// DefaultXZ is the fixed path to the base-system xz(1).
	DefaultXZ = "/usr/bin/xz"
	// DefaultChflags is the fixed path to the base-system chflags(1).
	DefaultChflags = "/bin/chflags"

	// zfsControlDirectory is the hidden dataset root that holds snapshots.
	zfsControlDirectory = ".zfs"
)

// extractFile is the subset of *os.File the extractor needs.
type extractFile interface {
	io.Writer
	Close() error
}

// extractOps is the filesystem seam. Tests replace individual operations to
// exercise failure paths; production uses the os package.
type extractOps struct {
	readDir   func(string) ([]os.DirEntry, error)
	mkdirAll  func(string, os.FileMode) error
	chmod     func(string, os.FileMode) error
	chown     func(string, int, int) error
	lchown    func(string, int, int) error
	symlink   func(string, string) error
	link      func(string, string) error
	remove    func(string) error
	removeAll func(string) error
	openFile  func(string, int, os.FileMode) (extractFile, error)
	lstat     func(string) (os.FileInfo, error)
}

func defaultExtractOps() extractOps {
	return extractOps{
		readDir:   os.ReadDir,
		mkdirAll:  os.MkdirAll,
		chmod:     os.Chmod,
		chown:     os.Chown,
		lchown:    os.Lchown,
		symlink:   os.Symlink,
		link:      os.Link,
		remove:    os.Remove,
		removeAll: os.RemoveAll,
		openFile: func(name string, flag int, perm os.FileMode) (extractFile, error) {
			return os.OpenFile(name, flag, perm)
		},
		lstat: os.Lstat,
	}
}

// Extractor decompresses a base archive with xz(1) and extracts it into an
// empty directory that is the mounted image dataset.
type Extractor struct {
	runner  runner.CommandRunner
	xz      string
	chflags string
	ops     extractOps
}

// NewExtractor returns an extractor that runs the host tools through r.
func NewExtractor(r runner.CommandRunner) *Extractor {
	return &Extractor{
		runner:  r,
		xz:      DefaultXZ,
		chflags: DefaultChflags,
		ops:     defaultExtractOps(),
	}
}

type pendingFlag struct {
	path  string
	flags string
}

// Extract decompresses archive and extracts it into dest. Ownership,
// permissions, hard links, symbolic links and file flags are preserved; the
// archive's dev directory is created empty and everything below it is skipped
// because the jail mounts devfs there. dest must be an empty directory, though
// a dataset's hidden .zfs control directory is ignored. On failure every
// extracted entry is removed again.
func (e *Extractor) Extract(ctx context.Context, archive, dest string) error {
	if err := e.prepare(dest); err != nil {
		return err
	}

	flagsStarted, err := e.extract(ctx, archive, dest)
	if err == nil {
		return nil
	}
	if cleanupErr := e.removeContents(ctx, dest, flagsStarted); cleanupErr != nil {
		return errors.Join(err, cleanupErr)
	}
	return err
}

func (e *Extractor) prepare(dest string) error {
	entries, err := e.ops.readDir(dest)
	if err != nil {
		return fmt.Errorf("extract: %w", err)
	}
	for _, entry := range entries {
		if entry.Name() == zfsControlDirectory {
			continue
		}
		return fmt.Errorf("extract: %s is not empty", dest)
	}
	return nil
}

func (e *Extractor) extract(ctx context.Context, archive, dest string) (bool, error) {
	reader, writer := io.Pipe()
	streamed := make(chan error, 1)
	go func() {
		result, err := e.runner.Stream(ctx, writer, e.xz, "-dc", "--", archive)
		if err == nil && result.ExitCode != 0 {
			err = fmt.Errorf("extract: xz -dc %s: exit %d: %s", archive, result.ExitCode, strings.TrimSpace(string(result.Stderr)))
		}
		_ = writer.CloseWithError(err)
		streamed <- err
	}()

	flags, err := e.readEntries(tar.NewReader(reader), dest)
	if err != nil {
		_ = reader.CloseWithError(err)
	} else {
		// The archive reader stops at the end-of-archive marker; drain any
		// trailing padding so xz can finish without a broken pipe.
		_, _ = io.Copy(io.Discard, reader)
	}
	_ = reader.Close()
	streamErr := <-streamed

	if err == nil {
		err = streamErr
	}
	if err != nil {
		return false, err
	}
	if len(flags) == 0 {
		return false, nil
	}
	if err := e.applyFlags(ctx, flags); err != nil {
		return true, err
	}
	return true, nil
}

func (e *Extractor) readEntries(archive *tar.Reader, dest string) ([]pendingFlag, error) {
	var flags []pendingFlag
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return flags, nil
		}
		if err != nil {
			return nil, fmt.Errorf("extract: reading archive: %w", err)
		}

		rel, err := archivePath(header.Name)
		if err != nil {
			return nil, err
		}
		if rel == "." {
			if header.Typeflag != tar.TypeDir {
				return nil, fmt.Errorf("%w: %q is not a directory", ErrUnsafeArchive, header.Name)
			}
			if err := e.setAttributes(dest, header); err != nil {
				return nil, err
			}
			continue
		}
		if isDevfs(rel) {
			if rel != "dev" {
				continue
			}
			if header.Typeflag != tar.TypeDir {
				return nil, fmt.Errorf("%w: %q is not a directory", ErrUnsafeArchive, header.Name)
			}
		}

		target := filepath.Join(dest, filepath.FromSlash(rel))
		if err := e.writeEntry(archive, header, dest, rel, target); err != nil {
			return nil, err
		}
		if fileFlags := header.PAXRecords["SCHILY.fflags"]; fileFlags != "" {
			flags = append(flags, pendingFlag{path: target, flags: fileFlags})
		}
	}
}

func (e *Extractor) writeEntry(archive *tar.Reader, header *tar.Header, dest, rel, target string) error {
	if err := e.checkParents(dest, rel); err != nil {
		return err
	}
	if err := e.ops.mkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("extract: creating parent of %s: %w", rel, err)
	}

	switch header.Typeflag {
	case tar.TypeDir:
		return e.writeDir(header, target)
	case tar.TypeReg, tar.TypeRegA:
		return e.writeFile(archive, header, target)
	case tar.TypeSymlink:
		return e.writeSymlink(header, target)
	case tar.TypeLink:
		return e.writeLink(header, dest, target)
	default:
		return fmt.Errorf("%w: %s has unsupported type %q", ErrUnsafeArchive, header.Name, header.Typeflag)
	}
}

func (e *Extractor) checkParents(dest, rel string) error {
	parts := strings.Split(rel, "/")
	current := dest
	for _, part := range parts[:len(parts)-1] {
		current = filepath.Join(current, part)
		info, err := e.ops.lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("extract: checking %s: %w", rel, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %s traverses symlink %s", ErrUnsafeArchive, rel, current)
		}
		if !info.IsDir() {
			return fmt.Errorf("extract: %s has non-directory parent %s", rel, current)
		}
	}
	return nil
}

func (e *Extractor) writeDir(header *tar.Header, target string) error {
	info, err := e.ops.lstat(target)
	switch {
	case err == nil:
		if !info.IsDir() {
			return fmt.Errorf("extract: %s exists and is not a directory", target)
		}
	case errors.Is(err, os.ErrNotExist):
		if err := e.ops.mkdirAll(target, 0o755); err != nil {
			return fmt.Errorf("extract: creating %s: %w", target, err)
		}
	default:
		return fmt.Errorf("extract: checking %s: %w", target, err)
	}

	return e.setAttributes(target, header)
}

func (e *Extractor) setAttributes(target string, header *tar.Header) error {
	if err := e.ops.chown(target, header.Uid, header.Gid); err != nil {
		return fmt.Errorf("extract: chown %s: %w", target, err)
	}
	if err := e.ops.chmod(target, header.FileInfo().Mode()); err != nil {
		return fmt.Errorf("extract: chmod %s: %w", target, err)
	}
	return nil
}

func (e *Extractor) writeFile(archive *tar.Reader, header *tar.Header, target string) error {
	if err := e.removeExisting(target); err != nil {
		return err
	}

	file, err := e.ops.openFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("extract: creating %s: %w", target, err)
	}

	_, copyErr := io.Copy(file, archive)
	closeErr := file.Close()

	switch {
	case copyErr != nil:
		return fmt.Errorf("extract: writing %s: %w", target, copyErr)
	case closeErr != nil:
		return fmt.Errorf("extract: closing %s: %w", target, closeErr)
	default:
		return e.setAttributes(target, header)
	}
}

func (e *Extractor) writeSymlink(header *tar.Header, target string) error {
	if err := e.removeExisting(target); err != nil {
		return err
	}
	if err := e.ops.symlink(header.Linkname, target); err != nil {
		return fmt.Errorf("extract: symlink %s: %w", target, err)
	}
	if err := e.ops.lchown(target, header.Uid, header.Gid); err != nil {
		return fmt.Errorf("extract: lchown %s: %w", target, err)
	}
	return nil
}

func (e *Extractor) writeLink(header *tar.Header, dest, target string) error {
	rel, err := archivePath(header.Linkname)
	if err != nil {
		return fmt.Errorf("extract: hard link %s: %w", header.Name, err)
	}
	if rel == "." || isDevfs(rel) {
		return fmt.Errorf("%w: %s links to %s", ErrUnsafeArchive, header.Name, header.Linkname)
	}
	if err := e.checkParents(dest, rel); err != nil {
		return err
	}

	linkTarget := filepath.Join(dest, filepath.FromSlash(rel))
	info, err := e.ops.lstat(linkTarget)
	if err != nil {
		return fmt.Errorf("extract: hard link %s: %w", header.Name, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: %s links to symlink %s", ErrUnsafeArchive, header.Name, header.Linkname)
	}
	if err := e.removeExisting(target); err != nil {
		return err
	}
	if err := e.ops.link(linkTarget, target); err != nil {
		return fmt.Errorf("extract: linking %s: %w", target, err)
	}
	return nil
}

func (e *Extractor) removeExisting(target string) error {
	err := e.ops.remove(target)
	if err == nil || errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return fmt.Errorf("extract: removing %s: %w", target, err)
}

func (e *Extractor) applyFlags(ctx context.Context, flags []pendingFlag) error {
	for _, item := range flags {
		result, err := e.runner.Run(ctx, e.chflags, "-h", item.flags, item.path)
		if err == nil && result.ExitCode != 0 {
			err = fmt.Errorf("exit %d: %s", result.ExitCode, strings.TrimSpace(string(result.Stderr)))
		}
		if err != nil {
			return fmt.Errorf("extract: chflags %s: %w", item.path, err)
		}
	}
	return nil
}

func (e *Extractor) removeContents(ctx context.Context, dest string, flagsStarted bool) error {
	if flagsStarted {
		_, _ = e.runner.Run(ctx, e.chflags, "-R", "-h", "0", dest)
	}

	entries, err := e.ops.readDir(dest)
	if err != nil {
		return fmt.Errorf("extract: cleaning %s: %w", dest, err)
	}
	for _, entry := range entries {
		if entry.Name() == zfsControlDirectory {
			continue
		}
		if err := e.ops.removeAll(filepath.Join(dest, entry.Name())); err != nil {
			return fmt.Errorf("extract: cleaning %s: %w", dest, err)
		}
	}
	return nil
}

func archivePath(name string) (string, error) {
	if name == "" || strings.ContainsRune(name, 0) || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("%w: %q is not a relative path", ErrUnsafeArchive, name)
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return "", fmt.Errorf("%w: %q contains ..", ErrUnsafeArchive, name)
		}
	}
	cleaned := path.Clean(name)
	return cleaned, nil
}

func isDevfs(rel string) bool {
	return rel == "dev" || strings.HasPrefix(rel, "dev/")
}
