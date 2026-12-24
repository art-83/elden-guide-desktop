package desktop

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var wikiAssetName = regexp.MustCompile(`^(?:[0-9a-f]{64}\.(?:png|jpe?g|webp|gif)|[1-9][0-9]*\.json)$`)

// ImageLibrary supplies what is missing from the asset folder.
type ImageLibrary interface {
	ImageIndex(ctx context.Context, pageID int) ([]byte, error)
	ImageData(ctx context.Context, name string) ([]byte, error)
	Fetch(ctx context.Context, name string) error
}

// WikiAssets looks for images on disk, then in the wiki database, then online.
func WikiAssets(root string, library ImageLibrary) http.Handler {
	directory := filepath.Join(root, "static", "wiki", "assets")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, ok := strings.CutPrefix(r.URL.Path, "/wiki-assets/")
		if !ok || !wikiAssetName.MatchString(name) || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if page, ok := strings.CutSuffix(name, ".json"); ok {
			id, err := strconv.Atoi(page)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-cache")
			if data, err := library.ImageIndex(r.Context(), id); err == nil {
				http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
			} else if !serveFile(w, r, directory, name) {
				http.NotFound(w, r)
			}
			return
		}
		if serveFile(w, r, directory, name) {
			return
		}
		if data, err := library.ImageData(r.Context(), name); err == nil && serveImage(w, r, name, time.Time{}, bytes.NewReader(data)) {
			return
		}
		if library.Fetch(r.Context(), name) != nil || !serveFile(w, r, directory, name) {
			http.NotFound(w, r)
		}
	})
}

func serveFile(w http.ResponseWriter, r *http.Request, directory, name string) bool {
	file, err := os.OpenInRoot(directory, name)
	if err != nil {
		return false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	if strings.HasSuffix(name, ".json") {
		http.ServeContent(w, r, name, info.ModTime(), file)
		return true
	}
	return serveImage(w, r, name, info.ModTime(), file)
}

// serveImage trusts the content rather than the extension.
func serveImage(w http.ResponseWriter, r *http.Request, name string, modified time.Time, content io.ReadSeeker) bool {
	var buf [512]byte
	n, _ := io.ReadFull(content, buf[:])
	if _, err := content.Seek(0, io.SeekStart); err != nil {
		return false
	}
	media := http.DetectContentType(buf[:n])
	switch media {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
	default:
		return false
	}
	w.Header().Set("Content-Type", media)
	http.ServeContent(w, r, name, modified, content)
	return true
}
