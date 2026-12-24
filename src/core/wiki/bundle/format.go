// Package bundle moves a complete wiki edition between installations.
package bundle

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/sanitizer"
	"github.com/art-83/elden-guide-desktop/src/models"
)

const (
	format       = 1
	manifestName = "wiki.json"
	databaseName = "data/sqlite/wiki.sqlite"
	snapshots    = "static/wiki/html"
	assets       = "static/wiki/assets"

	maxDatabase = 16 << 30
	maxFile     = 256 << 20
	maxManifest = 64 << 10
)

var (
	buildID      = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
	editionID    = regexp.MustCompile(`^[0-9a-fA-F]{16}$`)
	snapshotFile = regexp.MustCompile(`^[1-9][0-9]*\.json$`)
	imageFile    = regexp.MustCompile(`^[0-9a-f]{64}\.(?:png|jpe?g|webp|gif)$`)
	contentFile  = regexp.MustCompile(`^static/wiki/(?:html/[1-9][0-9]*\.json|assets/(?:[1-9][0-9]*\.json|[0-9a-f]{64}\.(?:png|jpe?g|webp|gif)))$`)
)

// inspect checks that the application can use a database and that its HTML is safe to display.
func inspect(ctx context.Context, file string, progress *tracker) (models.WikiPackage, error) {
	info := models.WikiPackage{Format: format}
	store := wiki.New(file, nil)
	defer store.Close()
	for _, language := range []string{"en", "pt"} {
		catalog, err := store.Catalog(ctx, language)
		if err != nil {
			return info, err
		}
		if len(catalog.Pages) == 0 {
			return info, fmt.Errorf("wiki has no %s pages", language)
		}
		info.Build, info.Pages = catalog.Build, len(catalog.Pages)
	}
	db, err := wiki.OpenReadOnly(file)
	if err != nil {
		return info, err
	}
	defer db.Close()
	if err := sound(ctx, db, file, progress); err != nil {
		return info, err
	}
	var triggers int
	if err := db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM sqlite_master WHERE type='trigger'),
 (SELECT embedding_status='ready' FROM wiki_metadata WHERE id=1)`).Scan(&triggers, &info.Vectors); err != nil {
		return info, err
	}
	if triggers != 0 {
		return info, errors.New("wiki database contains triggers")
	}
	var sections int64
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM section_html").Scan(&sections); err != nil {
		return info, err
	}
	rows, err := db.QueryContext(ctx, "SELECT section_id,html FROM section_html")
	if err != nil {
		return info, err
	}
	defer rows.Close()
	share := progress.share(sections)
	for rows.Next() {
		var section, markup string
		if err := rows.Scan(&section, &markup); err != nil {
			return info, err
		}
		if err := sanitizer.Verify(markup); err != nil {
			return info, fmt.Errorf("unsafe wiki section %s: %w", section, err)
		}
		share()
	}
	return info, rows.Err()
}

// sound checks the pages of every table. Checking the whole file in one statement is
// equivalent for readers but cannot report progress. Reading the file first is a third
// of the reported work and leaves it cached for the other two.
func sound(ctx context.Context, db *sql.DB, name string, progress *tracker) error {
	file, err := os.Open(name)
	if err != nil {
		return err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return err
	}
	progress.start(stageChecking, 3*stat.Size())
	if _, err := io.Copy(io.Discard, contextReader{ctx, progress.reading(file.Read)}); err != nil {
		return err
	}
	var tables []string
	if err := each(ctx, db, "SELECT name FROM sqlite_master WHERE type='table' AND rootpage>0", func(values ...string) {
		tables = append(tables, values[0])
	}); err != nil {
		return err
	}
	share := progress.share(int64(len(tables)))
	for _, table := range tables {
		var status string
		if err := db.QueryRowContext(ctx, `PRAGMA quick_check("`+strings.ReplaceAll(table, `"`, `""`)+`")`).Scan(&status); err != nil {
			return err
		}
		if status != "ok" {
			return fmt.Errorf("damaged wiki database: %s", status)
		}
		share()
	}
	return nil
}

type contextReader struct {
	context.Context
	read func([]byte) (int, error)
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.Err(); err != nil {
		return 0, err
	}
	return r.read(p)
}
