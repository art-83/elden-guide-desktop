package bundle

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/tree"
	"github.com/art-83/elden-guide-desktop/src/models"
)

// Build writes a folder of pages to a new database that can be shared on its own.
func Build(ctx context.Context, folder, out string) (models.WikiPackage, error) {
	var none models.WikiPackage
	if _, err := os.Lstat(out); !errors.Is(err, os.ErrNotExist) {
		return none, fmt.Errorf("%s already exists", out)
	}
	folder, err := filepath.Abs(folder)
	if err != nil {
		return none, err
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return none, err
	}
	defer root.Close()
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return none, err
	}
	stage, err := os.MkdirTemp(filepath.Dir(out), ".wiki-build-")
	if err != nil {
		return none, err
	}
	defer os.RemoveAll(stage)
	database := filepath.Join(stage, "wiki.sqlite")
	if err := tree.Build(ctx, root.FS(), filepath.Base(folder), database, func(int, int) {}); err != nil {
		return none, err
	}
	info, err := inspect(ctx, database, nil)
	if err != nil {
		return none, err
	}
	return info, os.Rename(database, out)
}

// rules find rows that import but leave something missing or unreachable. Each query
// returns one example per broken row.
var rules = []struct{ problem, query string }{
	{"category tree has no root '.'", "SELECT '.' WHERE NOT EXISTS(SELECT 1 FROM categories WHERE path='.' AND parent_path IS NULL)"},
	{"category path has characters other than a-z, 0-9 and hyphens", "SELECT path FROM categories WHERE path!='.' AND (path GLOB '*[^a-z0-9/-]*' OR path LIKE '/%' OR path LIKE '%/' OR path LIKE '%//%')"},
	{"category parent does not match its path", "SELECT path FROM categories WHERE path!='.' AND coalesce(parent_path,'')!=CASE WHEN instr(path,'/')=0 THEN '.' ELSE rtrim(rtrim(path,replace(path,'/','')),'/') END"},
	{"page lacks the en or pt translation", "SELECT page_id FROM pages p WHERE (SELECT count(*) FROM page_translations t WHERE t.page_id=p.page_id)!=2"},
	{"page has no category, so no menu reaches it", "SELECT page_id FROM pages WHERE page_id NOT IN (SELECT page_id FROM page_categories)"},
	{"page has no sections", "SELECT page_id||' '||language FROM page_translations t WHERE NOT EXISTS(SELECT 1 FROM sections s WHERE s.page_id=t.page_id AND s.language=t.language)"},
	{"page path is outside its categories, so filters miss it", "SELECT t.path FROM page_translations t WHERE NOT EXISTS(SELECT 1 FROM page_categories c WHERE c.page_id=t.page_id AND (c.category_path='.' OR substr(t.path,1,length(c.category_path)+1)=c.category_path||'/'))"},
	{"section ID is not p<page_id>-s<number>", "SELECT section_id FROM sections WHERE section_id NOT GLOB 'p'||page_id||'-s[1-9]*' OR substr(section_id,length('p'||page_id||'-s')+1) GLOB '*[^0-9]*'"},
	{"section has no HTML", "SELECT s.section_id||' '||s.language FROM sections s LEFT JOIN section_html h USING(page_id,language,section_id) WHERE h.html IS NULL"},
	{"section HTML lacks its own id, so links cannot reach it", "SELECT section_id||' '||language FROM section_html WHERE instr(html,'id=\"'||section_id||'\"')=0"},
	{"section has no search passage", "SELECT s.section_id||' '||s.language FROM sections s WHERE NOT EXISTS(SELECT 1 FROM chunks c WHERE c.page_id=s.page_id AND c.language=s.language AND c.section_id=s.section_id)"},
	{"text index does not match the passages: rebuild chunks_fts", "SELECT 'chunks_fts' WHERE (SELECT count(*) FROM chunks)!=(SELECT count(*) FROM chunks_fts_docsize)"},
	{"vector count does not match wiki_metadata", "SELECT vector_count FROM wiki_metadata WHERE embedding_status='ready' AND vector_count!=(SELECT count(*) FROM embeddings)"},
}

var references = regexp.MustCompile(`(href|data-image)="([^"]*)"`)

type report struct {
	order    []string
	counts   map[string]int
	examples map[string]string
}

func (r *report) add(problem, example string) {
	if r.counts[problem] == 0 {
		r.order = append(r.order, problem)
		r.examples[problem] = example
	}
	r.counts[problem]++
}

// Check compares a database with the contract in the README. Problems do not prevent an
// import. An error does.
func Check(ctx context.Context, file string) (models.WikiPackage, []string, error) {
	info, err := inspect(ctx, file, nil)
	db, openErr := wiki.OpenReadOnly(file)
	if openErr != nil {
		return info, nil, openErr
	}
	defer db.Close()
	r := &report{counts: map[string]int{}, examples: map[string]string{}}
	if audit := r.audit(ctx, db); err == nil {
		err = audit
	}
	var problems []string
	for _, problem := range r.order {
		problems = append(problems, fmt.Sprintf("%s (%d, for example %s)", problem, r.counts[problem], r.examples[problem]))
	}
	return info, problems, err
}

func (r *report) audit(ctx context.Context, db *sql.DB) error {
	for _, rule := range rules {
		if err := r.collect(ctx, db, rule.problem, rule.query); err != nil {
			return fmt.Errorf("%s: %w", rule.problem, err)
		}
	}
	if err := r.collect(ctx, db, "row refers to a missing parent", `SELECT "table"||' -> '||parent FROM pragma_foreign_key_check`); err != nil {
		return err
	}
	images, err := r.images(ctx, db)
	if err != nil {
		return err
	}
	return r.references(ctx, db, images)
}

func (r *report) collect(ctx context.Context, db *sql.DB, problem, query string) error {
	return each(ctx, db, query, func(values ...string) { r.add(problem, values[0]) })
}

// each passes the text columns of every row to use.
func each(ctx context.Context, db *sql.DB, query string, use func(...string)) error {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	values, targets := make([]string, len(columns)), make([]any, len(columns))
	for n := range values {
		targets[n] = &values[n]
	}
	for rows.Next() {
		if err := rows.Scan(targets...); err != nil {
			return err
		}
		use(values...)
	}
	return rows.Err()
}

// images returns every image the application can show without a network.
func (r *report) images(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	known := map[string]bool{}
	var tables int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE name IN ('wiki_images','wiki_image_data')").Scan(&tables); err != nil || tables != 2 {
		return known, err
	}
	if err := each(ctx, db, "SELECT name,substr(data,1,512) FROM wiki_image_data", func(values ...string) {
		known[values[0]] = true
		if !imageFile.MatchString(values[0]) {
			r.add("image name is not <sha256>.<png|jpg|jpeg|webp|gif>", values[0])
		}
		switch http.DetectContentType([]byte(values[1])) {
		case "image/png", "image/jpeg", "image/gif", "image/webp":
		default:
			r.add("image is not PNG, JPEG, GIF or WebP", values[0])
		}
	}); err != nil {
		return known, err
	}
	return known, each(ctx, db, "SELECT name,url FROM wiki_images", func(values ...string) {
		if known[values[0]] {
			known[values[1]] = true
		}
	})
}

func (r *report) references(ctx context.Context, db *sql.DB, images map[string]bool) error {
	sections := map[string]bool{}
	if err := each(ctx, db, "SELECT language,section_id FROM sections", func(values ...string) {
		sections[values[0]+"#"+values[1]] = true
	}); err != nil {
		return err
	}
	return each(ctx, db, "SELECT language,section_id,html FROM section_html", func(values ...string) {
		for _, match := range references.FindAllStringSubmatch(values[2], -1) {
			switch {
			case match[1] == "href" && !sections[values[0]+match[2]]:
				r.add("link points to a missing section", values[1]+" "+values[0]+" -> "+match[2])
			case match[1] == "data-image" && !images[match[2]]:
				r.add("image is not stored in the database", values[1]+" "+values[0]+" -> "+match[2])
			}
		}
	})
}
