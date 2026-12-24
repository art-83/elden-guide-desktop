// Package images downloads wiki images the first time they are shown.
package images

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	maxImage = 32 << 20
	parallel = 6
	timeout  = 30 * time.Second
	pause    = 15 * time.Second
)

var errOffline = errors.New("image server unavailable")

// Addresses finds where an image came from.
type Addresses interface {
	ImageURL(ctx context.Context, name string) (string, error)
}

type Downloader struct {
	ctx       context.Context
	directory string
	addresses Addresses
	client    *http.Client
	slots     chan struct{}
	mu        sync.Mutex
	active    map[string]*download
	missing   map[string]bool
	resume    time.Time
}

type download struct {
	done chan struct{}
	err  error
}

// New stores images in directory. A nil transport uses the system network settings.
func New(ctx context.Context, directory string, addresses Addresses, transport http.RoundTripper) *Downloader {
	return &Downloader{
		ctx: ctx, directory: directory, addresses: addresses,
		slots: make(chan struct{}, parallel), active: map[string]*download{}, missing: map[string]bool{},
		client: &http.Client{
			Transport: transport, Timeout: timeout,
			CheckRedirect: func(r *http.Request, via []*http.Request) error {
				if len(via) > 3 || !allowed(r.URL) {
					return errors.New("unexpected image redirect")
				}
				return nil
			},
		},
	}
}

// allowed limits requests to wiki images, because imported databases are untrusted.
func allowed(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil {
		return false
	}
	switch u.Host {
	case "static0.fextralifeimages.com":
		return strings.HasPrefix(u.Path, "/file/") || strings.HasPrefix(u.Path, "/wordpress/wp-content/uploads/")
	case "eldenring.wiki.fextralife.com":
		return strings.HasPrefix(u.Path, "/file/")
	}
	return false
}

// Fetch saves an image that is missing on disk. Callers asking for the same
// image share one download, which continues if a caller gives up.
func (d *Downloader) Fetch(ctx context.Context, name string) error {
	d.mu.Lock()
	if d.missing[name] {
		d.mu.Unlock()
		return os.ErrNotExist
	}
	if time.Now().Before(d.resume) {
		d.mu.Unlock()
		return errOffline
	}
	job := d.active[name]
	if job == nil {
		job = &download{done: make(chan struct{})}
		d.active[name] = job
		go d.run(name, job)
	}
	d.mu.Unlock()
	select {
	case <-job.done:
		return job.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (d *Downloader) run(name string, job *download) {
	select {
	case d.slots <- struct{}{}:
		job.err = d.save(name)
		<-d.slots
	case <-d.ctx.Done():
		job.err = d.ctx.Err()
	}
	d.mu.Lock()
	delete(d.active, name)
	if errors.Is(job.err, os.ErrNotExist) {
		d.missing[name] = true
	}
	if errors.Is(job.err, errOffline) {
		d.resume = time.Now().Add(pause)
	}
	d.mu.Unlock()
	close(job.done)
}

func (d *Downloader) save(name string) error {
	d.mu.Lock()
	waiting := time.Now().Before(d.resume)
	d.mu.Unlock()
	if waiting {
		return errOffline
	}
	raw, err := d.addresses.ImageURL(d.ctx, name)
	if err != nil {
		return fmt.Errorf("find image address: %w", err)
	}
	u, err := url.Parse(raw)
	sum := sha256.Sum256([]byte(raw))
	if err != nil || !allowed(u) || !strings.HasPrefix(name, hex.EncodeToString(sum[:])+".") {
		return errors.New("unexpected image address")
	}
	request, err := http.NewRequestWithContext(d.ctx, http.MethodGet, raw, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "EldenGuide/1.0 (offline wiki)")
	response, err := d.client.Do(request)
	if err != nil {
		return fmt.Errorf("%w: %w", errOffline, err)
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone:
		return os.ErrNotExist
	case response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500:
		return fmt.Errorf("%w: HTTP %d", errOffline, response.StatusCode)
	case response.StatusCode != http.StatusOK:
		return fmt.Errorf("image request: HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxImage+1))
	if err != nil {
		return fmt.Errorf("%w: %w", errOffline, err)
	}
	if len(data) > maxImage || !slices.Contains([]string{"image/png", "image/jpeg", "image/gif", "image/webp"}, http.DetectContentType(data)) {
		return errors.New("unexpected image content")
	}
	return d.write(name, data)
}

func (d *Downloader) write(name string, data []byte) error {
	if err := os.MkdirAll(d.directory, 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(d.directory, ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(data)
	if err = errors.Join(err, temp.Chmod(0o644), temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), filepath.Join(d.directory, name))
}
