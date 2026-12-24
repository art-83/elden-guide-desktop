package tree

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/core/wiki/edition"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/sanitizer"
	"golang.org/x/net/html"
	_ "modernc.org/sqlite"
)

type heading struct{ title, id string }

type outline struct {
	title    string
	headings []heading
	aliases  []string
}

type image struct {
	Src string `json:"src"`
	Alt string `json:"alt,omitempty"`
}

type imageIndex struct {
	Revision int                 `json:"revision"`
	Images   map[string]image    `json:"images"`
	Sections map[string][]string `json:"sections"`
}

type builder struct {
	*source
	tx       *sql.Tx
	outlines map[string]outline
	images   map[string]string
	indexes  map[int]*imageIndex
	step     func()
}

// Build writes the wiki found in files, with its images, to a new database. Name labels the edition. The folder layout becomes the category tree, whatever its shape.
// Progress is called with zero and the number of steps, then after each step.
func Build(ctx context.Context, files fs.FS, name, database string, progress func(done, total int)) (err error) {
	found, err := scan(ctx, files, name)
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", database)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, edition.Schema); err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	b := &builder{source: found, tx: tx, outlines: map[string]outline{}, images: map[string]string{}, indexes: map[int]*imageIndex{}}
	done, total := 0, 2*len(b.pages)
	progress(done, total)
	b.step = func() { done++; progress(done, total) }
	if err := b.write(ctx); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE wiki_metadata SET build_id=? WHERE id=1;
 CREATE INDEX source_links ON page_references(source_page_id,language,source_section_id);
 INSERT INTO chunks_fts(chunks_fts) VALUES('rebuild');`, hex.EncodeToString(b.digest[:])); err != nil {
		return err
	}
	return tx.Commit()
}

func (b *builder) write(ctx context.Context) error {
	for _, f := range b.folders {
		var parent any
		if f.slug != "." {
			parent = path.Dir(f.slug)
		}
		if _, err := b.tx.ExecContext(ctx, "INSERT INTO categories VALUES(?,?,?,?)", f.slug, parent, f.titles["en"], f.titles["pt"]); err != nil {
			return err
		}
	}
	catalogs := map[string]*sanitizer.Catalog{"en": sanitizer.NewCatalog(), "pt": sanitizer.NewCatalog()}
	for _, p := range b.pages {
		if _, err := b.tx.ExecContext(ctx, "INSERT INTO pages VALUES(?,?,?)", p.id, p.revision, "wiki:"+(&url.URL{Path: p.files["en"]}).EscapedPath()+fmt.Sprintf("#%d", p.id)); err != nil {
			return err
		}
		if _, err := b.tx.ExecContext(ctx, "INSERT INTO page_categories VALUES(?,?)", p.id, p.folder.slug); err != nil {
			return err
		}
		for language, catalog := range catalogs {
			o, err := b.outline(p.files[language])
			if err != nil {
				return err
			}
			titles := make([]string, len(o.headings))
			for i, h := range o.headings {
				titles[i] = h.title
			}
			catalog.Add(p.id, o.title, titles, o.aliases...)
		}
		b.step()
	}
	for _, p := range b.pages {
		for _, language := range []string{"en", "pt"} {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := b.article(ctx, catalogs[language], p, language); err != nil {
				return fmt.Errorf("%s: %w", p.files[language], err)
			}
		}
		b.step()
	}
	return b.writeIndexes()
}

func (b *builder) outline(name string) (outline, error) {
	if o, ok := b.outlines[name]; ok {
		return o, nil
	}
	text, err := b.text(name)
	if err != nil {
		return outline{}, err
	}
	found, err := parse(name, text)
	if err != nil {
		return outline{}, err
	}
	sections := sanitizer.NewCatalog().Page(0, found.nodes)
	o := outline{title: found.metaTitle, aliases: found.aliases}
	if o.title == "" {
		o.title = sections[0].Title
	}
	for _, s := range sections {
		if o.title == "" && s.Level == 1 {
			o.title = s.Title
		}
		o.headings = append(o.headings, heading{s.Title, s.ID})
	}
	if o.title == "" {
		o.title = found.title
	}
	if o.title == "" {
		o.title = readable(strings.TrimSuffix(path.Base(name), path.Ext(name)))
	}
	if o.headings[0].title == "" {
		o.headings[0].title = o.title
	}
	b.outlines[name] = o
	return o, nil
}

func (b *builder) article(ctx context.Context, catalog *sanitizer.Catalog, p *page, language string) error {
	name := p.files[language]
	text, err := b.text(name)
	if err != nil {
		return err
	}
	found, err := parse(name, text)
	if err != nil {
		return err
	}
	for _, root := range found.nodes {
		if err := b.localize(root, name); err != nil {
			return err
		}
		for n := range root.Descendants() {
			if err := b.localize(n, name); err != nil {
				return err
			}
		}
	}
	o := b.outlines[name]
	location := fmt.Sprintf("%d.html", p.id)
	if p.folder.slug != "." {
		location = p.folder.slug + "/" + location
	}
	if _, err := b.tx.ExecContext(ctx, "INSERT INTO page_translations VALUES(?,?,?,?)", p.id, language, o.title, location); err != nil {
		return err
	}
	for _, alias := range o.aliases {
		if _, err := b.tx.ExecContext(ctx, "INSERT OR IGNORE INTO aliases VALUES(?,?,?)", p.id, language, alias); err != nil {
			return err
		}
	}
	for i, s := range catalog.Page(p.id, found.nodes) {
		id, title := fmt.Sprintf("p%d-s%d", p.id, i+1), o.headings[i].title
		if _, err := b.tx.ExecContext(ctx, "INSERT INTO sections VALUES(?,?,?,?,?,?)", p.id, language, id, i+1, s.Level, title); err != nil {
			return err
		}
		links := b.collect(p, id, s.Root)
		content, plain, err := sanitizer.Render(s.Root, id, title, s.Level)
		if err != nil {
			return err
		}
		if _, err := b.tx.ExecContext(ctx, "INSERT INTO section_html VALUES(?,?,?,'source',?,?)", p.id, language, id, content, plain); err != nil {
			return err
		}
		parts := edition.Chunks(plain)
		if len(parts) == 0 {
			parts = []string{o.title + " " + title}
		}
		for n, part := range parts {
			if _, err := b.tx.ExecContext(ctx, "INSERT INTO chunks(page_id,language,section_id,position,content) VALUES(?,?,?,?,?)", p.id, language, id, n+1, part); err != nil {
				return err
			}
		}
		for _, link := range links {
			var target int
			if _, err := fmt.Sscanf(link, "#p%d-s", &target); err != nil || target == p.id {
				continue
			}
			if _, err := b.tx.ExecContext(ctx, "INSERT INTO page_references VALUES(?,?,?,?,?)", p.id, language, id, target, link[1:]); err != nil {
				return err
			}
		}
	}
	return nil
}

// localize points links at sections and images at copied files. Others lose their target.
func (b *builder) localize(n *html.Node, from string) error {
	if n.Type != html.ElementNode || n.Data != "a" && n.Data != "img" {
		return nil
	}
	kept := n.Attr[:0]
	for _, a := range n.Attr {
		switch {
		case a.Key == sanitizer.LocalImage:
			continue
		case n.Data == "a" && a.Key == "href":
			if a.Val = b.link(from, a.Val); a.Val == "" {
				continue
			}
		case n.Data == "img" && a.Key == "src":
			name, err := b.image(from, a.Val)
			if err != nil {
				return err
			}
			if name != "" {
				a.Key, a.Val = sanitizer.LocalImage, name
			}
		}
		kept = append(kept, a)
	}
	n.Attr = kept
	return nil
}

// resolve returns a path inside the tree for a relative or root address.
func resolve(from, raw string) (name, fragment string, ok bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Opaque != "" {
		return "", "", false
	}
	switch {
	case u.Path == "":
		name = from
	case strings.HasPrefix(u.Path, "/"):
		name = path.Clean(strings.TrimLeft(u.Path, "/"))
	default:
		name = path.Join(path.Dir(from), u.Path)
	}
	return name, u.Fragment, fs.ValidPath(name)
}

func (b *builder) link(from, raw string) string {
	var id, index int
	if _, err := fmt.Sscanf(raw, "#p%d-s%d", &id, &index); err == nil && raw == fmt.Sprintf("#p%d-s%d", id, index) {
		return raw
	}
	name, fragment, ok := resolve(from, raw)
	if !ok {
		return ""
	}
	candidates := []string{name}
	for _, extension := range pageTypes {
		candidates = append(candidates, name+extension, path.Join(name, "index"+extension), path.Join(name, "README"+extension))
	}
	for _, candidate := range candidates {
		p := b.byFile[candidate]
		if p == nil {
			continue
		}
		for i, h := range b.outlines[candidate].headings {
			if fragment != "" && (h.id == fragment || strings.EqualFold(h.title, fragment) || slug(h.title) == slug(fragment)) {
				return fmt.Sprintf("#p%d-s%d", p.id, i+1)
			}
		}
		return fmt.Sprintf("#p%d-s1", p.id)
	}
	return ""
}

// image stores a picture once and names it after its content.
func (b *builder) image(from, raw string) (string, error) {
	name, _, ok := resolve(from, raw)
	if !ok || !kind(name, imageTypes) {
		return "", nil
	}
	if stored, ok := b.images[name]; ok {
		return stored, nil
	}
	b.images[name] = ""
	if info, err := fs.Stat(b.files, name); err != nil || !info.Mode().IsRegular() {
		return "", nil
	}
	data, err := b.bytes(name, maxImage)
	if err != nil {
		return "", err
	}
	if !slices.Contains([]string{"image/png", "image/jpeg", "image/gif", "image/webp"}, http.DetectContentType(data)) {
		return "", nil
	}
	sum := sha256.Sum256(data)
	stored := hex.EncodeToString(sum[:]) + strings.ToLower(path.Ext(name))
	b.images[name] = stored
	_, err = b.tx.Exec("INSERT OR IGNORE INTO wiki_image_data VALUES(?,?)", stored, data)
	return stored, err
}

// collect records the images of a section and returns its links.
func (b *builder) collect(p *page, section string, root *html.Node) []string {
	var links []string
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		var name, alt string
		for _, a := range n.Attr {
			switch a.Key {
			case "href":
				if !slices.Contains(links, a.Val) {
					links = append(links, a.Val)
				}
			case "data-image":
				name = a.Val
			case "alt":
				alt = a.Val
			}
		}
		if name == "" || strings.Contains(name, "/") {
			continue
		}
		index := b.indexes[p.id]
		if index == nil {
			index = &imageIndex{Revision: p.revision, Images: map[string]image{}, Sections: map[string][]string{}}
			b.indexes[p.id] = index
		}
		index.Images[name] = image{Src: name, Alt: alt}
		if !slices.Contains(index.Sections[section], name) {
			index.Sections[section] = append(index.Sections[section], name)
		}
	}
	return links
}

func (b *builder) writeIndexes() error {
	for id, index := range b.indexes {
		data, err := json.Marshal(index)
		if err != nil {
			return err
		}
		if _, err := b.tx.Exec("INSERT INTO wiki_image_indexes VALUES(?,?)", id, data); err != nil {
			return err
		}
	}
	return nil
}
