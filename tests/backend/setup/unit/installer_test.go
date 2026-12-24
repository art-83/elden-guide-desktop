package setup_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/setup"
)

type transport func(*http.Request) (*http.Response, error)

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) { return t(r) }

func serve(data []byte) transport {
	return func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data)), Header: http.Header{}, Request: r}, nil
	}
}

type entry struct{ name, text string }

var content = []entry{{"./bin/tool", "program"}, {"./LICENSE", "terms"}, {"./extra.sh", "unused"}, {"../escape", "unsafe"}}

func tarball(t *testing.T, entries []entry) []byte {
	var out bytes.Buffer
	compressed := gzip.NewWriter(&out)
	w := tar.NewWriter(compressed)
	for _, e := range entries {
		if err := w.WriteHeader(&tar.Header{Name: e.name, Size: int64(len(e.text)), Mode: 0o644, Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(e.text))
	}
	_ = w.Close()
	_ = compressed.Close()
	return out.Bytes()
}

func zipped(t *testing.T, entries []entry) []byte {
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for _, e := range entries {
		file, err := w.Create(filepath.ToSlash(filepath.Clean(e.name)))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = file.Write([]byte(e.text))
	}
	_ = w.Close()
	return out.Bytes()
}

func release(name string, data []byte) setup.Release {
	digest := sha256.Sum256(data)
	return setup.Release{
		URL: "https://github.com/owner/tool/" + name, Size: int64(len(data)),
		SHA256: hex.EncodeToString(digest[:]), Files: []string{"LICENSE", "bin/tool"},
	}
}

func onlyChild(t *testing.T, parent, name string) {
	t.Helper()
	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != name {
			t.Errorf("left %s behind", e.Name())
		}
	}
}

func TestInstallerUnpacksOnlyExpectedFiles(t *testing.T) {
	for name, data := range map[string][]byte{"tool.tar.gz": tarball(t, content), "tool.zip": zipped(t, content)} {
		parent := t.TempDir()
		dir := filepath.Join(parent, "tool")
		// A file kept by the user in the same folder must survive.
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "mine.txt"), []byte("mine"), 0o600); err != nil {
			t.Fatal(err)
		}
		i := setup.NewInstaller(dir, release(name, data), serve(data))
		if err := i.Install(t.Context()); err != nil {
			t.Fatal(name, err)
		}
		for file, want := range map[string]string{"bin/tool": "program", "LICENSE": "terms", "mine.txt": "mine"} {
			if got, err := os.ReadFile(filepath.Join(dir, file)); err != nil || string(got) != want {
				t.Errorf("%s %s: %q %v", name, file, got, err)
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "extra.sh")); err == nil {
			t.Error("installed an unexpected file")
		}
		onlyChild(t, parent, "tool")
		if i.Progress().Running {
			t.Error("progress still running")
		}
		if err := i.Install(t.Context()); err == nil {
			t.Error("replaced an installed tool")
		}
	}
}

func TestInstallerRejectsBadDownloads(t *testing.T) {
	good := tarball(t, content)
	incomplete := tarball(t, content[1:])
	tampered := bytes.Clone(good)
	tampered[len(tampered)/2] ^= 1
	status := func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 404, Body: http.NoBody, Request: r}, nil
	}
	redirect := func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "github.com" {
			t.Error("followed a redirect to", r.URL.Host)
		}
		return &http.Response{StatusCode: 302, Body: http.NoBody, Request: r, Header: http.Header{"Location": {"https://example.org/tool"}}}, nil
	}
	other := release("tool.tar.gz", good)
	other.URL = "http://github.com/owner/tool.tar.gz"
	for name, c := range map[string]struct {
		release setup.Release
		network transport
	}{
		"tampered":  {release("tool.tar.gz", good), serve(tampered)},
		"truncated": {release("tool.tar.gz", good), serve(good[:20])},
		"longer":    {release("tool.tar.gz", good), serve(append(bytes.Clone(good), 0))},
		"missing":   {release("tool.tar.gz", incomplete), serve(incomplete)},
		"status":    {release("tool.tar.gz", good), status},
		"redirect":  {release("tool.tar.gz", good), redirect},
		"offline":   {release("tool.tar.gz", good), func(*http.Request) (*http.Response, error) { return nil, errors.New("offline") }},
		"insecure":  {other, serve(good)},
		"none":      {setup.Release{}, serve(good)},
	} {
		parent := t.TempDir()
		if err := setup.NewInstaller(filepath.Join(parent, "tool"), c.release, c.network).Install(t.Context()); err == nil {
			t.Errorf("%s accepted", name)
		}
		onlyChild(t, parent, "")
	}
}

type blocked struct{ ctx context.Context }

func (b blocked) Read([]byte) (int, error) { <-b.ctx.Done(); return 0, b.ctx.Err() }
func (blocked) Close() error               { return nil }

func TestInstallerCancel(t *testing.T) {
	parent := t.TempDir()
	started := make(chan struct{})
	i := setup.NewInstaller(filepath.Join(parent, "tool"), release("tool.tar.gz", []byte("data")), transport(func(r *http.Request) (*http.Response, error) {
		close(started)
		return &http.Response{StatusCode: 200, Body: blocked{r.Context()}, Request: r}, nil
	}))
	i.Cancel()
	done := make(chan error)
	go func() { done <- i.Install(t.Context()) }()
	<-started
	if p := i.Progress(); !p.Running || p.Total != 4 {
		t.Error(p)
	}
	if err := i.Install(t.Context()); err == nil {
		t.Error("started twice")
	}
	i.Cancel()
	if err := <-done; err == nil || err.Error() != "installation cancelled" {
		t.Error(err)
	}
	i.Wait()
	onlyChild(t, parent, "")
}
