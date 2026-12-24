package wiki_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/wiki/images"
)

const picture = "\x89PNG\r\n\x1a\ncontent"

type addresses map[string]string

func (a addresses) ImageURL(_ context.Context, name string) (string, error) {
	if url, ok := a[name]; ok {
		return url, nil
	}
	return "", errors.New("unknown image")
}

func (a addresses) add(url string) string {
	sum := sha256.Sum256([]byte(url))
	name := hex.EncodeToString(sum[:]) + ".png"
	a[name] = url
	return name
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func reply(status int, body, location string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Location": {location}}, Body: io.NopCloser(strings.NewReader(body))}
}

func TestDownloaderSharesOneRequest(t *testing.T) {
	known := addresses{}
	name := known.add("https://static0.fextralifeimages.com/file/eldenring/a.png")
	var calls atomic.Int32
	release := make(chan struct{})
	dir := filepath.Join(t.TempDir(), "assets")
	d := images.New(t.Context(), dir, known, transport(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		<-release
		return reply(200, picture, ""), nil
	}))
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	if err := d.Fetch(gone, name); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			if err := d.Fetch(t.Context(), name); err != nil {
				t.Error(err)
			}
		})
	}
	close(release)
	group.Wait()
	if data, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(data) != picture {
		t.Fatal(string(data), err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Fatal(left)
	}
}

func TestDownloaderRejectsUnexpectedSources(t *testing.T) {
	known := addresses{}
	var requested []string
	d := images.New(t.Context(), t.TempDir(), known, transport(func(r *http.Request) (*http.Response, error) {
		requested = append(requested, r.URL.String())
		switch r.URL.Path {
		case "/file/redirect.png":
			return reply(302, "", "http://127.0.0.1/secret"), nil
		case "/file/page.png":
			return reply(200, "<html>", ""), nil
		}
		return reply(200, picture, ""), nil
	}))
	for _, url := range []string{
		"http://static0.fextralifeimages.com/file/a.png",
		"https://example.org/file/a.png",
		"https://static0.fextralifeimages.com@example.org/file/a.png",
		"https://static0.fextralifeimages.com:8443/file/a.png",
		"https://eldenring.wiki.fextralife.com/api.php",
		"file:///etc/passwd",
	} {
		if err := d.Fetch(t.Context(), known.add(url)); err == nil {
			t.Error("downloaded", url)
		}
	}
	mismatch := strings.Repeat("a", 64) + ".png"
	known[mismatch] = "https://static0.fextralifeimages.com/file/a.png"
	if err := d.Fetch(t.Context(), mismatch); err == nil {
		t.Error("accepted a name that does not match its address")
	}
	if len(requested) != 0 {
		t.Fatal("contacted", requested)
	}
	for _, name := range []string{"redirect", "page"} {
		if err := d.Fetch(t.Context(), known.add("https://static0.fextralifeimages.com/file/"+name+".png")); err == nil {
			t.Error("accepted", name)
		}
	}
	for _, url := range requested {
		if strings.Contains(url, "127.0.0.1") {
			t.Fatal("followed the redirect")
		}
	}
}

func TestDownloaderBacksOff(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		err    error
		calls  int32
	}{
		"missing image": {status: 404, calls: 2},
		"busy server":   {status: 503, calls: 1},
		"offline":       {err: errors.New("no network"), calls: 1},
	} {
		known := addresses{}
		var calls atomic.Int32
		d := images.New(t.Context(), t.TempDir(), known, transport(func(*http.Request) (*http.Response, error) {
			calls.Add(1)
			if tc.err != nil {
				return nil, tc.err
			}
			return reply(tc.status, "", ""), nil
		}))
		for range 2 {
			for _, file := range []string{"a", "b"} {
				if d.Fetch(t.Context(), known.add("https://static0.fextralifeimages.com/file/"+file+".png")) == nil {
					t.Fatal(name, "succeeded")
				}
			}
		}
		if calls.Load() != tc.calls {
			t.Error(name, calls.Load())
		}
	}
}

func TestDownloadsCanBeDisabled(t *testing.T) {
	root := t.TempDir()
	if err := images.NewLibrary(t.Context(), root, nil, false).Fetch(t.Context(), "x"); err == nil {
		t.Fatal("downloaded while disabled")
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 {
		t.Fatal(entries)
	}
}
