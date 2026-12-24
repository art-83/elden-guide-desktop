package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/sanitizer"
	"github.com/art-83/elden-guide-desktop/src/models"
	_ "modernc.org/sqlite"
)

func Root() string {
	if dir := os.Getenv("ELDEN_GUIDE_ROOT"); dir != "" {
		return dir
	}
	exe, _ := os.Executable()
	return RootFrom(filepath.Dir(exe))
}

// RootFrom prefers a directory with a wiki, then one laid out to receive it.
func RootFrom(dir string) string {
	candidates := []string{dir, filepath.Dir(dir)}
	for _, path := range []string{"data/sqlite/wiki.sqlite", "data/sqlite"} {
		for _, candidate := range candidates {
			if _, err := os.Stat(filepath.Join(candidate, filepath.FromSlash(path))); err == nil {
				return candidate
			}
		}
	}
	return dir
}

type Store struct {
	titleMu    sync.Mutex
	titles     map[titleKey]string
	graceMu    sync.Mutex
	graces     []models.Grace
	atlasMu    sync.Mutex
	layers     map[string]models.WikiMap
	frames     map[string]*models.MapFrame
	pointNames func() ([]mapName, error)
	catalog    func() (*sanitizer.Catalog, error)
	file       string
	info       os.FileInfo
	vector     contracts.VectorSearch
	open       func() error
	db         *sql.DB
	build      string
	unindexed  bool
	names      map[string][]int
	weapons    map[int]bool
	mu         sync.RWMutex
	closed     bool
}

func New(file string, vector contracts.VectorSearch) *Store {
	s := &Store{file: file, vector: vector}
	s.reset()
	return s
}

// reset forgets everything read from the database. Callers must have exclusive access.
func (s *Store) reset() {
	s.db, s.info, s.build, s.unindexed = nil, nil, "", false
	s.names, s.weapons, s.graces = nil, nil, nil
	s.titles = make(map[titleKey]string)
	s.layers = make(map[string]models.WikiMap)
	s.frames = make(map[string]*models.MapFrame)
	s.pointNames = sync.OnceValues(s.mapNames)
	s.catalog = sync.OnceValues(s.sourceCatalog)
	s.open = sync.OnceValue(s.initialize)
}

// Replace releases the database while change runs, then opens whatever is in place.
// Readers wait. A failed change must leave the previous files where they were.
func (s *Store) Replace(change func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("wiki closed")
	}
	if s.db != nil {
		if err := s.db.Close(); err != nil {
			return err
		}
	}
	if worker, ok := s.vector.(interface{ Release() }); ok {
		worker.Release()
	}
	defer s.reset()
	return change()
}

// OpenReadOnly opens a wiki database without creating or changing it.
func OpenReadOnly(file string) (*sql.DB, error) {
	path, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	path = filepath.ToSlash(path)
	if runtime.GOOS == "windows" {
		path = "/" + path
	}
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro&_pragma=query_only(1)"}
	return sql.Open("sqlite", u.String())
}

func (s *Store) initialize() error {
	var err error
	s.info, err = os.Stat(s.file)
	if err != nil {
		return errors.New("wiki unavailable: import a wiki package")
	}
	db, err := OpenReadOnly(s.file)
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(4)
	s.db = db
	var version int
	if err = db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 3 {
		return errors.New("incompatible wiki: import a current wiki package")
	}
	if err = db.QueryRow("SELECT build_id FROM wiki_metadata WHERE id=1").Scan(&s.build); err != nil || len(s.build) != 64 {
		return errors.New("invalid wiki metadata: import a current wiki package")
	}
	var status string
	if db.QueryRow("SELECT embedding_status FROM wiki_metadata WHERE id=1").Scan(&status) == nil {
		s.unindexed = status != "ready"
	}
	if _, err = db.Exec("SELECT rowid FROM chunks_fts WHERE chunks_fts MATCH 'test' LIMIT 0"); err != nil {
		return fmt.Errorf("FTS5 unavailable: %w", err)
	}
	rows, err := db.Query("SELECT title,page_id,path FROM page_translations UNION SELECT alias,page_id,'' FROM aliases")
	if err != nil {
		return err
	}
	defer rows.Close()
	s.names = map[string][]int{}
	s.weapons = map[int]bool{}
	shortBossNames := map[string]int{}
	for rows.Next() {
		var name, path string
		var id int
		if err := rows.Scan(&name, &id, &path); err != nil {
			return err
		}
		if within(path, "weapons", "armas") {
			s.weapons[id] = true
		}
		if prefix, _, ok := strings.Cut(name, ","); ok && within(path, "bosses", "chefes") {
			parts := words(prefix)
			if len(parts) == 1 && len(parts[0]) >= 4 {
				key := parts[0]
				if other, exists := shortBossNames[key]; exists && other != id {
					shortBossNames[key] = 0
				} else {
					shortBossNames[key] = id
				}
			}
		}
		key := strings.Join(words(name), " ")
		if key != "" {
			if !slices.Contains(s.names[key], id) {
				s.names[key] = append(s.names[key], id)
			}
		}
	}
	s.addGlossary()
	for name, id := range shortBossNames {
		if id != 0 && len(s.names[name]) == 0 {
			s.names[name] = []int{id}
		}
	}
	return rows.Err()
}

// within reports whether a page is under a folder with one of these names, at any depth.
func within(path string, names ...string) bool {
	folders := strings.Split(path, "/")
	return slices.ContainsFunc(folders[:len(folders)-1], func(folder string) bool {
		return slices.Contains(names, strings.TrimLeft(folder, "0123456789-"))
	})
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.layers = nil
	s.frames = nil
	s.titles = nil
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}
func (s *Store) ready() error {
	if s.closed {
		return errors.New("wiki closed")
	}
	if err := s.open(); err != nil {
		return err
	}
	info, err := os.Stat(s.file)
	if err != nil || !os.SameFile(s.info, info) || info.Size() != s.info.Size() || !info.ModTime().Equal(s.info.ModTime()) {
		return errors.New("wiki changed: restart the application")
	}
	return nil
}

func validLang(lang string) bool { return lang == "pt" || lang == "en" }

func (s *Store) Read(ctx context.Context, q models.WikiSection) (models.WikiArticle, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := models.WikiArticle{WikiSection: q, Links: []models.WikiLink{}}
	if err := s.ready(); err != nil {
		return a, err
	}
	if q.Build != s.build || !validLang(q.Language) || q.PageID < 1 {
		return a, errors.New("invalid or stale wiki citation")
	}
	err := s.db.QueryRowContext(ctx, `SELECT t.title,s.title,h.plain_text,p.revision_id,p.source_url,h.html
 FROM sections s JOIN section_html h USING(page_id,language,section_id) JOIN page_translations t USING(page_id,language) JOIN pages p USING(page_id)
 WHERE s.page_id=? AND s.language=? AND s.section_id=? AND t.path NOT LIKE '%wiki-drafts/%'`, q.PageID, q.Language, q.Section).Scan(&a.Title, &a.Heading, &a.PlainText, &a.Revision, &a.Source, &a.HTML)
	if err != nil {
		return a, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT page_id,section_id,title FROM sections WHERE page_id=? AND language=? ORDER BY position`, q.PageID, q.Language)
	if err != nil {
		return a, err
	}
	a.Sections, err = readLinks(rows)
	if err != nil {
		return a, err
	}
	rows, err = s.db.QueryContext(ctx, `SELECT DISTINCT r.target_page_id,coalesce(r.target_section_id,'p'||r.target_page_id||'-s1'),t.title
 FROM page_references r JOIN page_translations t ON t.page_id=r.target_page_id AND t.language=r.language
 WHERE r.source_page_id=? AND r.language=? AND r.source_section_id=? AND t.path NOT LIKE '%wiki-drafts/%' ORDER BY t.title`, q.PageID, q.Language, q.Section)
	if err != nil {
		return a, err
	}
	a.Links, err = readLinks(rows)
	if err != nil {
		return a, err
	}
	rows, err = s.db.QueryContext(ctx, "SELECT content FROM chunks WHERE page_id=? AND language=? AND section_id=? ORDER BY position", q.PageID, q.Language, q.Section)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	for rows.Next() {
		var part string
		if err = rows.Scan(&part); err != nil {
			return a, err
		}
		a.Parts = append(a.Parts, part)
	}
	return a, rows.Err()
}

func readLinks(rows *sql.Rows) ([]models.WikiLink, error) {
	defer rows.Close()
	links := []models.WikiLink{}
	for rows.Next() {
		var l models.WikiLink
		if err := rows.Scan(&l.PageID, &l.Section, &l.Title); err != nil {
			return nil, err
		}
		links = append(links, l)
	}
	return links, rows.Err()
}
