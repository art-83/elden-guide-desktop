package wiki

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
)

const maxStoredPage = 64 << 20

// ImageURL returns the source address of a wiki image. Older editions have none.
func (s *Store) ImageURL(ctx context.Context, name string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return "", err
	}
	var url string
	err := s.db.QueryRowContext(ctx, "SELECT url FROM wiki_images WHERE name=?", name).Scan(&url)
	return url, err
}

// ImageData returns an image stored in the database itself.
func (s *Store) ImageData(ctx context.Context, name string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return nil, err
	}
	var data []byte
	err := s.db.QueryRowContext(ctx, "SELECT data FROM wiki_image_data WHERE name=?", name).Scan(&data)
	return data, err
}

// ImageIndex returns the JSON that relates a page to its images.
func (s *Store) ImageIndex(ctx context.Context, pageID int) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return nil, err
	}
	return s.stored(ctx, "SELECT data FROM wiki_image_indexes WHERE page_id=?", pageID)
}

func (s *Store) stored(ctx context.Context, query string, pageID int) ([]byte, error) {
	var data []byte
	if err := s.db.QueryRowContext(ctx, query, pageID).Scan(&data); err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(data, []byte{0x1f, 0x8b}) {
		return data, nil
	}
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(reader, maxStoredPage))
}
