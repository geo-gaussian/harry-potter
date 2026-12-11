// Command hp-extract is a throwaway probe for R-9. It measures in-process
// archive/tar extraction against tar -xpf and proves that path traversal is
// rejected before anything is written. It is preserved in the spike/HP-059 tag
// and is not product code.
package main

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "extract":
		if len(os.Args) != 4 {
			usage()
			os.Exit(2)
		}
		if err := extract(os.Args[2], os.Args[3]); err != nil {
			fmt.Fprintf(os.Stderr, "extract: %v\n", err)
			os.Exit(1)
		}
	case "evil":
		if len(os.Args) != 3 {
			usage()
			os.Exit(2)
		}
		if err := writeEvil(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "evil: %v\n", err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: hp-extract extract ARCHIVE DEST | hp-extract evil ARCHIVE")
}

func extract(archive, dest string) error {
	if err := validateArchive(archive); err != nil {
		return err
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}

	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := tar.NewReader(file)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := extractEntry(dest, header, reader); err != nil {
			return err
		}
	}
}

func validateArchive(archive string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := tar.NewReader(file)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := safeName(header.Name); err != nil {
			return err
		}
		if header.Typeflag == tar.TypeLink {
			if err := safeName(header.Linkname); err != nil {
				return err
			}
		}
	}
}

func extractEntry(dest string, header *tar.Header, reader io.Reader) error {
	if err := safeName(header.Name); err != nil {
		return err
	}

	target := filepath.Join(dest, filepath.Clean(header.Name))
	if !within(dest, target) {
		return fmt.Errorf("entry %q escapes the target", header.Name)
	}

	mode := os.FileMode(header.Mode) & os.ModePerm
	switch header.Typeflag {
	case tar.TypeDir:
		if err := os.MkdirAll(target, 0o755); err != nil {
			return err
		}
		if err := os.Chmod(target, mode); err != nil {
			return err
		}
		return os.Lchown(target, header.Uid, header.Gid)
	case tar.TypeReg:
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
		if err != nil {
			return err
		}
		if _, err := io.Copy(file, reader); err != nil {
			_ = file.Close()
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
		if err := os.Chmod(target, mode); err != nil {
			return err
		}
		return os.Chown(target, header.Uid, header.Gid)
	case tar.TypeSymlink:
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.Symlink(header.Linkname, target); err != nil {
			return err
		}
		return os.Lchown(target, header.Uid, header.Gid)
	case tar.TypeLink:
		if err := safeName(header.Linkname); err != nil {
			return err
		}
		source := filepath.Join(dest, filepath.Clean(header.Linkname))
		if !within(dest, source) {
			return fmt.Errorf("hard link %q escapes the target", header.Linkname)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.Link(source, target)
	case tar.TypeChar, tar.TypeBlock, tar.TypeFifo:
		// Device and fifo entries are deliberately skipped for a jail base.
		return nil
	default:
		return nil
	}
}

func safeName(name string) error {
	if name == "" {
		return errors.New("empty entry name")
	}
	if strings.HasPrefix(name, "/") {
		return fmt.Errorf("absolute entry %q", name)
	}
	clean := filepath.Clean(name)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("traversal entry %q", name)
	}
	return nil
}

func within(dest, target string) bool {
	cleanDest := filepath.Clean(dest)
	return target == cleanDest || strings.HasPrefix(target, cleanDest+string(os.PathSeparator))
}

func writeEvil(archive string) error {
	file, err := os.Create(archive)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := tar.NewWriter(file)
	defer writer.Close()

	body := []byte("owned\n")
	if err := writer.WriteHeader(&tar.Header{
		Name:     "../../tmp/hp-evil-escaped",
		Mode:     0o644,
		Size:     int64(len(body)),
		Typeflag: tar.TypeReg,
	}); err != nil {
		return err
	}
	_, err = writer.Write(body)
	return err
}
