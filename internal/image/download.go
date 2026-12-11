package image

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	defaultAttempts = 3
	defaultBackoff  = 100 * time.Millisecond
)

// downloadFile is the subset of *os.File the downloader needs. The seam keeps
// write, stat and seek failures testable.
type downloadFile interface {
	io.Writer
	io.Closer
	Stat() (os.FileInfo, error)
	Sync() error
	Truncate(size int64) error
	Seek(offset int64, whence int) (int64, error)
}

// Downloader fetches an archive with bounded retries and resume.
type Downloader struct {
	Client   *http.Client
	Progress io.Writer

	attempts int
	backoff  time.Duration
	openFile func(string, int, os.FileMode) (downloadFile, error)
}

// NewDownloader returns a downloader with three attempts, a 100 ms base
// backoff and progress written to progress (standard error is expected).
func NewDownloader(client *http.Client, progress io.Writer) *Downloader {
	return &Downloader{
		Client:   client,
		Progress: progress,
		attempts: defaultAttempts,
		backoff:  defaultBackoff,
		openFile: func(name string, flag int, perm os.FileMode) (downloadFile, error) {
			return os.OpenFile(name, flag, perm)
		},
	}
}

// Download fetches url into dest, resuming a partial file where the server
// supports it. A failure leaves the partial file for the next attempt; the
// caller removes it if the pull is abandoned.
func (d *Downloader) Download(ctx context.Context, url, dest string) error {
	progress := d.Progress
	if progress == nil {
		progress = io.Discard
	}
	fmt.Fprintf(progress, "download: %s\n", url)

	for attempt := 1; ; attempt++ {
		retry, err := d.attempt(ctx, url, dest)
		if err == nil {
			fmt.Fprintf(progress, "downloaded: %s\n", dest)
			return nil
		}
		if !retry || attempt >= d.attempts {
			return err
		}

		wait := d.backoff << (attempt - 1)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (d *Downloader) attempt(ctx context.Context, url, dest string) (bool, error) {
	file, err := d.openFile(dest, os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return false, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return false, err
	}
	offset := info.Size()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		_ = file.Close()
		return false, err
	}
	if offset > 0 {
		request.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}

	response, err := d.client().Do(request)
	if err != nil {
		_ = file.Close()
		return true, err
	}
	defer response.Body.Close()

	switch {
	case response.StatusCode == http.StatusPartialContent:
		if _, err := file.Seek(offset, io.SeekStart); err != nil {
			_ = file.Close()
			return false, err
		}
	case response.StatusCode == http.StatusOK:
		if offset > 0 {
			if err := file.Truncate(0); err != nil {
				_ = file.Close()
				return false, err
			}
			if _, err := file.Seek(0, io.SeekStart); err != nil {
				_ = file.Close()
				return false, err
			}
		}
	case response.StatusCode == http.StatusRequestedRangeNotSatisfiable:
		if err := file.Truncate(0); err != nil {
			_ = file.Close()
			return false, err
		}
		_ = file.Close()
		return true, fmt.Errorf("download %s: server rejected the range, restarting", url)
	case response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500:
		_ = file.Close()
		return true, fmt.Errorf("download %s: status %d", url, response.StatusCode)
	default:
		_ = file.Close()
		return false, fmt.Errorf("download %s: status %d", url, response.StatusCode)
	}

	if _, err := io.Copy(file, response.Body); err != nil {
		_ = file.Close()
		return true, err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return false, err
	}
	if err := file.Close(); err != nil {
		return false, err
	}
	return false, nil
}

func (d *Downloader) client() *http.Client {
	if d.Client != nil {
		return d.Client
	}
	return http.DefaultClient
}
