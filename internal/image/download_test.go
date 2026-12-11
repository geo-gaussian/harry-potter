package image

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testDownloader(client *http.Client, progress io.Writer) *Downloader {
	d := NewDownloader(client, progress)
	d.attempts = 3
	d.backoff = time.Millisecond
	return d
}

func TestNewDownloaderDefaults(t *testing.T) {
	d := NewDownloader(nil, nil)
	if d.attempts != defaultAttempts {
		t.Errorf("attempts = %d, want %d", d.attempts, defaultAttempts)
	}
	if d.backoff != defaultBackoff {
		t.Errorf("backoff = %v, want %v", d.backoff, defaultBackoff)
	}
	if d.openFile == nil {
		t.Error("openFile is nil")
	}
}

func TestDownloadWritesTheFileAndProgress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, "hello")
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "base.txz")
	var progress bytes.Buffer
	if err := testDownloader(server.Client(), &progress).Download(context.Background(), server.URL, dest); err != nil {
		t.Fatalf("Download error: %v", err)
	}

	contents, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(contents) != "hello" {
		t.Errorf("contents = %q, want %q", contents, "hello")
	}
	if !strings.Contains(progress.String(), "download: ") || !strings.Contains(progress.String(), "downloaded: ") {
		t.Errorf("progress = %q", progress.String())
	}
}

func TestDownloadRetriesAServerError(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = fmt.Fprint(w, "ok")
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "base.txz")
	if err := testDownloader(server.Client(), nil).Download(context.Background(), server.URL, dest); err != nil {
		t.Fatalf("Download error: %v", err)
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("requests = %d, want 2", got)
	}
}

func TestDownloadRetriesTooManyRequests(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = fmt.Fprint(w, "ok")
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "base.txz")
	if err := testDownloader(server.Client(), nil).Download(context.Background(), server.URL, dest); err != nil {
		t.Fatalf("Download error: %v", err)
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("requests = %d, want 2", got)
	}
}

func TestDownloadDoesNotRetryAClientError(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "base.txz")
	if err := testDownloader(server.Client(), nil).Download(context.Background(), server.URL, dest); err == nil {
		t.Fatal("Download returned no error")
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

func TestDownloadStopsAfterTheAttempts(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	d := testDownloader(server.Client(), nil)
	d.attempts = 2
	dest := filepath.Join(t.TempDir(), "base.txz")
	if err := d.Download(context.Background(), server.URL, dest); err == nil {
		t.Fatal("Download returned no error")
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("requests = %d, want 2", got)
	}
}

func TestDownloadResumesAPartialFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "bytes=2-" {
			t.Errorf("Range = %q, want bytes=2-", r.Header.Get("Range"))
		}
		w.WriteHeader(http.StatusPartialContent)
		_, _ = fmt.Fprint(w, "llo")
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "base.txz")
	if err := os.WriteFile(dest, []byte("he"), 0o600); err != nil {
		t.Fatalf("write partial file: %v", err)
	}
	if err := testDownloader(server.Client(), nil).Download(context.Background(), server.URL, dest); err != nil {
		t.Fatalf("Download error: %v", err)
	}
	contents, _ := os.ReadFile(dest)
	if string(contents) != "hello" {
		t.Errorf("contents = %q, want hello", contents)
	}
}

func TestDownloadRestartsWhenTheServerIgnoresRange(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, "hello")
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "base.txz")
	if err := os.WriteFile(dest, []byte("he"), 0o600); err != nil {
		t.Fatalf("write partial file: %v", err)
	}
	if err := testDownloader(server.Client(), nil).Download(context.Background(), server.URL, dest); err != nil {
		t.Fatalf("Download error: %v", err)
	}
	contents, _ := os.ReadFile(dest)
	if string(contents) != "hello" {
		t.Errorf("contents = %q, want hello", contents)
	}
}

func TestDownloadRestartsAfterRangeNotSatisfiable(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			if r.Header.Get("Range") == "" {
				t.Error("first request had no Range header")
			}
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		_, _ = fmt.Fprint(w, "hello")
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "base.txz")
	if err := os.WriteFile(dest, []byte("he"), 0o600); err != nil {
		t.Fatalf("write partial file: %v", err)
	}
	if err := testDownloader(server.Client(), nil).Download(context.Background(), server.URL, dest); err != nil {
		t.Fatalf("Download error: %v", err)
	}
	contents, _ := os.ReadFile(dest)
	if string(contents) != "hello" {
		t.Errorf("contents = %q, want hello", contents)
	}
}

func TestDownloadReturnsOnCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dest := filepath.Join(t.TempDir(), "base.txz")
	if err := testDownloader(server.Client(), nil).Download(ctx, server.URL, dest); !errors.Is(err, context.Canceled) {
		t.Fatalf("Download error = %v, want context.Canceled", err)
	}
}

func TestDownloadUsesTheDefaultClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, "ok")
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "base.txz")
	d := NewDownloader(nil, nil)
	d.backoff = time.Millisecond
	if err := d.Download(context.Background(), server.URL, dest); err != nil {
		t.Fatalf("Download error: %v", err)
	}
}

func TestDownloadReportsAnInvalidURL(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "base.txz")
	if err := testDownloader(http.DefaultClient, nil).Download(context.Background(), "://bad", dest); err == nil {
		t.Fatal("Download returned no error")
	}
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

type fakeFile struct {
	size        int64
	statErr     error
	truncateErr error
	seekErr     error
	writeErr    error
	syncErr     error
	closeErr    error
}

func (f *fakeFile) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return len(p), nil
}
func (f *fakeFile) Close() error { return f.closeErr }
func (f *fakeFile) Sync() error  { return f.syncErr }
func (f *fakeFile) Truncate(size int64) error {
	if f.truncateErr != nil {
		return f.truncateErr
	}
	f.size = size
	return nil
}
func (f *fakeFile) Seek(int64, int) (int64, error) { return 0, f.seekErr }
func (f *fakeFile) Stat() (os.FileInfo, error) {
	if f.statErr != nil {
		return nil, f.statErr
	}
	return fakeInfo{size: f.size}, nil
}

type errorTransport struct {
	err error
}

func (t errorTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, t.err
}

type errorBody struct{}

func (errorBody) Read([]byte) (int, error) { return 0, errors.New("read failed") }
func (errorBody) Close() error             { return nil }

func TestDownloadReportsFileFailures(t *testing.T) {
	cases := []struct {
		name     string
		file     *fakeFile
		status   int
		attempts int
	}{
		{name: "stat", file: &fakeFile{statErr: errors.New("stat")}, status: http.StatusOK},
		{name: "truncate", file: &fakeFile{size: 2, truncateErr: errors.New("truncate")}, status: http.StatusOK},
		{name: "seek after truncate", file: &fakeFile{size: 2, seekErr: errors.New("seek")}, status: http.StatusOK},
		{name: "seek on 206", file: &fakeFile{size: 2, seekErr: errors.New("seek")}, status: http.StatusPartialContent},
		{name: "write", file: &fakeFile{writeErr: errors.New("write")}, status: http.StatusOK, attempts: 1},
		{name: "sync", file: &fakeFile{syncErr: errors.New("sync")}, status: http.StatusOK},
		{name: "close", file: &fakeFile{closeErr: errors.New("close")}, status: http.StatusOK},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(testCase.status)
				_, _ = fmt.Fprint(w, "ok")
			})
			server := httptest.NewServer(handler)
			defer server.Close()

			d := testDownloader(server.Client(), nil)
			if testCase.attempts > 0 {
				d.attempts = testCase.attempts
			}
			d.openFile = func(string, int, os.FileMode) (downloadFile, error) {
				return testCase.file, nil
			}

			if err := d.Download(context.Background(), server.URL, "ignored"); err == nil {
				t.Fatal("Download returned no error")
			}
		})
	}
}

func TestDownloadReportsAnOpenFailure(t *testing.T) {
	d := testDownloader(http.DefaultClient, nil)
	d.openFile = func(string, int, os.FileMode) (downloadFile, error) {
		return nil, errors.New("open failed")
	}

	if err := d.Download(context.Background(), "https://example.com/base.txz", "ignored"); err == nil {
		t.Fatal("Download returned no error")
	}
}

func TestDownloadReportsATransportFailure(t *testing.T) {
	boom := errors.New("network down")
	d := testDownloader(&http.Client{Transport: errorTransport{err: boom}}, nil)
	d.attempts = 1
	dest := filepath.Join(t.TempDir(), "base.txz")

	if err := d.Download(context.Background(), "https://example.com/base.txz", dest); !errors.Is(err, boom) {
		t.Fatalf("Download error = %v, want %v", err, boom)
	}
}

func TestDownloadReportsABodyReadFailure(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: errorBody{}}, nil
	})}
	d := testDownloader(client, nil)
	d.attempts = 1
	d.openFile = func(string, int, os.FileMode) (downloadFile, error) {
		return &fakeFile{}, nil
	}

	if err := d.Download(context.Background(), "https://example.com/base.txz", "ignored"); err == nil {
		t.Fatal("Download returned no error")
	}
}

func TestDownloadReportsARangeTruncateFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
	}))
	defer server.Close()

	d := testDownloader(server.Client(), nil)
	d.openFile = func(string, int, os.FileMode) (downloadFile, error) {
		return &fakeFile{size: 2, truncateErr: errors.New("truncate")}, nil
	}

	if err := d.Download(context.Background(), server.URL, "ignored"); err == nil {
		t.Fatal("Download returned no error")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
