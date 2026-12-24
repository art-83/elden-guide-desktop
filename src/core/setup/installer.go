// Package setup prepares and checks the optional programs the app works with.
package setup

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/art-83/elden-guide-desktop/src/models"
)

const maxFile = 64 << 20

// Release describes one archive. The last file is the one that marks the tool as
// installed, so it is moved into place after the others.
type Release struct {
	URL    string
	Size   int64
	SHA256 string
	Files  []string
}

// Installer keeps one download at a time and never replaces an installed tool.
type Installer struct {
	directory string
	release   Release
	client    *http.Client
	work      sync.Mutex
	mu        sync.Mutex
	cancel    context.CancelFunc
	progress  models.SetupProgress
}

// NewInstaller installs into directory. A nil transport uses the system network settings.
func NewInstaller(directory string, release Release, transport http.RoundTripper) *Installer {
	if transport == nil {
		system := http.DefaultTransport.(*http.Transport).Clone()
		system.ResponseHeaderTimeout = 30 * time.Second
		transport = system
	}
	return &Installer{directory: directory, release: release, client: &http.Client{
		Transport: transport,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) > 3 || !allowed(r.URL) {
				return errors.New("unexpected download redirect")
			}
			return nil
		},
	}}
}

func allowed(u *url.URL) bool {
	return u.Scheme == "https" && u.User == nil &&
		(u.Host == "github.com" || strings.HasSuffix(u.Host, ".githubusercontent.com"))
}

func (i *Installer) Size() int64 { return i.release.Size }

func (i *Installer) Progress() models.SetupProgress {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.progress
}

func (i *Installer) Cancel() {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.cancel != nil {
		i.cancel()
	}
}

// Wait returns after a running installation has removed its temporary files.
func (i *Installer) Wait() {
	i.work.Lock()
	defer i.work.Unlock()
}

func (i *Installer) Install(ctx context.Context) error {
	if !i.work.TryLock() {
		return errors.New("installation already running")
	}
	defer i.work.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	i.mu.Lock()
	i.cancel = cancel
	i.progress = models.SetupProgress{Running: true, Total: i.release.Size}
	i.mu.Unlock()
	defer func() {
		i.mu.Lock()
		i.cancel = nil
		i.progress = models.SetupProgress{}
		i.mu.Unlock()
	}()
	err := i.install(ctx)
	if ctx.Err() != nil {
		return errors.New("installation cancelled")
	}
	return err
}

func (i *Installer) install(ctx context.Context) error {
	files := i.release.Files
	if len(files) == 0 {
		return errors.New("no release for this system")
	}
	if _, err := os.Stat(i.target(files[len(files)-1])); err == nil {
		return errors.New("already installed")
	}
	parent := filepath.Dir(i.directory)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("prepare installation: %w", err)
	}
	stage, err := os.MkdirTemp(parent, ".install-*")
	if err != nil {
		return fmt.Errorf("prepare installation: %w", err)
	}
	defer os.RemoveAll(stage)
	archive := filepath.Join(stage, "archive")
	if err := i.download(ctx, archive); err != nil {
		return err
	}
	unpacked := filepath.Join(stage, "files")
	if err := unpack(archive, strings.HasSuffix(i.release.URL, ".zip"), unpacked, files); err != nil {
		return fmt.Errorf("unpack release: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, name := range files {
		target := i.target(name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("install files: %w", err)
		}
		if err := os.Rename(filepath.Join(unpacked, filepath.FromSlash(name)), target); err != nil {
			return fmt.Errorf("install files: %w", err)
		}
	}
	return nil
}

func (i *Installer) target(name string) string {
	return filepath.Join(i.directory, filepath.FromSlash(name))
}

func (i *Installer) download(ctx context.Context, file string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, i.release.URL, nil)
	if err != nil {
		return err
	}
	if !allowed(request.URL) {
		return errors.New("unexpected download address")
	}
	response, err := i.client.Do(request)
	if err != nil {
		return errors.New("download failed, check the connection")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status %d", response.StatusCode)
	}
	out, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()
	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(out, digest, counter{i}), io.LimitReader(response.Body, i.release.Size+1))
	if err != nil {
		return errors.New("download interrupted")
	}
	if size != i.release.Size || hex.EncodeToString(digest.Sum(nil)) != i.release.SHA256 {
		return errors.New("downloaded file does not match the expected release")
	}
	return out.Close()
}

type counter struct{ *Installer }

func (c counter) Write(data []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.progress.Done += int64(len(data))
	return len(data), nil
}

func unpack(archive string, zipped bool, directory string, files []string) error {
	wanted := map[string]bool{}
	for _, name := range files {
		wanted[name] = true
	}
	save := func(name string, content io.Reader) error {
		name = path.Clean(name)
		if !wanted[name] {
			return nil
		}
		delete(wanted, name)
		target := filepath.Join(directory, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
		if err != nil {
			return err
		}
		size, err := io.Copy(out, io.LimitReader(content, maxFile+1))
		if err == nil && size > maxFile {
			err = errors.New("file too large")
		}
		return errors.Join(err, out.Close())
	}
	read := untar
	if zipped {
		read = unzip
	}
	if err := read(archive, save); err != nil {
		return err
	}
	if len(wanted) > 0 {
		return errors.New("release is missing files")
	}
	return nil
}

func untar(archive string, save func(string, io.Reader) error) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	reader := tar.NewReader(compressed)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if header.Typeflag == tar.TypeReg {
			if err := save(header.Name, reader); err != nil {
				return err
			}
		}
	}
}

func unzip(archive string, save func(string, io.Reader) error) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, entry := range reader.File {
		if !entry.Mode().IsRegular() {
			continue
		}
		content, err := entry.Open()
		if err != nil {
			return err
		}
		err = save(entry.Name, content)
		content.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
