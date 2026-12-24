package images

import (
	"context"
	"errors"
	"path/filepath"
)

// Index describes the images in a wiki database.
type Index interface {
	Addresses
	ImageData(ctx context.Context, name string) ([]byte, error)
	ImageIndex(ctx context.Context, pageID int) ([]byte, error)
}

// Library joins the database index with the downloader.
type Library struct {
	Index
	downloader *Downloader
}

// NewLibrary keeps the application offline when downloads are disabled.
func NewLibrary(ctx context.Context, root string, index Index, downloads bool) *Library {
	library := &Library{Index: index}
	if downloads {
		library.downloader = New(ctx, filepath.Join(root, "static", "wiki", "assets"), index, nil)
	}
	return library
}

func (l *Library) Fetch(ctx context.Context, name string) error {
	if l.downloader == nil {
		return errors.New("image downloads are disabled")
	}
	return l.downloader.Fetch(ctx, name)
}
