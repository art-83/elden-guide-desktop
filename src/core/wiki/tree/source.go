// Package tree publishes any folder of HTML, Markdown and text files as a wiki.
package tree

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html/charset"
	"golang.org/x/text/unicode/norm"
)

const (
	maxFiles = 100_000
	maxPage  = 16 << 20
	maxImage = 64 << 20
	maxTotal = 8 << 30
	firstID  = 1_000_000_000
)

var (
	pageTypes  = []string{".html", ".htm", ".md", ".markdown", ".txt"}
	imageTypes = []string{".png", ".jpg", ".jpeg", ".webp", ".gif"}
	leading    = regexp.MustCompile(`^\d+[\s._-]+`)
	sectionOne = regexp.MustCompile(`id="p([1-9][0-9]{0,8})-s1"`)
)

type folder struct {
	path, slug string
	titles     map[string]string
}

// page is one article. Both languages share a file when only one exists.
type page struct {
	id       int
	folder   *folder
	files    map[string]string
	revision int
}

type source struct {
	files   fs.FS
	folders []*folder
	pages   []*page
	byFile  map[string]*page
	read    int64
	digest  [sha256.Size]byte
}

func kind(name string, types []string) bool {
	return slices.Contains(types, strings.ToLower(path.Ext(name)))
}

func scan(ctx context.Context, files fs.FS, title string) (*source, error) {
	s := &source{files: files, byFile: map[string]*page{}}
	var names, labels []string
	count := 0
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		hidden := name != "." && strings.HasPrefix(entry.Name(), ".")
		if entry.IsDir() {
			if hidden || entry.Name() == "node_modules" || entry.Name() == "__MACOSX" {
				return fs.SkipDir
			}
			return nil
		}
		if count++; count > maxFiles {
			return errors.New("the folder has too many files")
		}
		if hidden || !entry.Type().IsRegular() || !kind(name, pageTypes) {
			return nil
		}
		if strings.EqualFold(entry.Name(), "index.txt") {
			labels = append(labels, name)
			return nil
		}
		names = append(names, name)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, errors.New("no HTML, Markdown or text pages found")
	}
	slices.Sort(names)
	languages := split(names)
	titles, longer, err := s.labels(labels)
	if err != nil {
		return nil, err
	}
	names = append(names, longer...)
	if titles["."] == "" {
		titles["."] = readable(title)
	}
	return s, s.arrange(names, languages, titles)
}

// split finds a bilingual tree, where every page is under en or pt.
func split(names []string) map[string]string {
	found := map[string]string{}
	for _, name := range names {
		top, _, nested := strings.Cut(name, "/")
		language := map[string]string{"en": "en", "pt": "pt", "pt-br": "pt"}[strings.ToLower(top)]
		if !nested || language == "" || found[language] != "" && found[language] != top {
			return nil
		}
		found[language] = top
	}
	if len(found) != 2 {
		return nil
	}
	return found
}

// labels reads index.txt as a folder title. Longer files are ordinary pages.
func (s *source) labels(names []string) (map[string]string, []string, error) {
	titles := map[string]string{}
	var pages []string
	for _, name := range names {
		text, err := s.text(name)
		if err != nil {
			return nil, nil, err
		}
		title := strings.TrimSpace(text)
		if title == "" {
			continue
		}
		if strings.Contains(title, "\n") || len(title) > 120 {
			pages = append(pages, name)
			continue
		}
		titles[path.Dir(name)] = title
	}
	return titles, pages, nil
}

func (s *source) arrange(names []string, languages, labels map[string]string) error {
	folders := map[string]*folder{}
	slugs := map[string]bool{}
	var place func(dir string) *folder
	place = func(dir string) *folder {
		if f := folders[dir]; f != nil {
			return f
		}
		f := &folder{path: dir, slug: ".", titles: map[string]string{}}
		if dir != "." {
			parent := place(path.Dir(dir))
			base := slug(path.Base(dir))
			if parent.slug != "." {
				base = parent.slug + "/" + base
			}
			f.slug = base
			for n := 2; slugs[f.slug]; n++ {
				f.slug = base + "-" + strconv.Itoa(n)
			}
			slugs[f.slug] = true
		}
		for _, language := range []string{"en", "pt"} {
			f.titles[language] = readable(path.Base(dir))
			for _, at := range []string{path.Join(languages[other(language)], dir), path.Join(languages[language], dir)} {
				if label := labels[at]; label != "" {
					f.titles[language] = label
				}
			}
		}
		folders[dir] = f
		s.folders = append(s.folders, f)
		return f
	}
	place(".")
	pages := map[string]*page{}
	used := map[int]bool{}
	hash := sha256.New()
	fmt.Fprintln(hash, "tree 1", labelDigest(labels))
	for _, name := range names {
		text, err := s.text(name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256([]byte(text))
		fmt.Fprintf(hash, "%q %x\n", name, sum)
		location, language := name, ""
		if languages != nil {
			var top string
			top, location, _ = strings.Cut(name, "/")
			language = "en"
			if top == languages["pt"] {
				language = "pt"
			}
		}
		key := strings.TrimSuffix(location, path.Ext(location))
		p := pages[key]
		if p == nil || language == "" || p.files[language] != "" {
			p = &page{folder: place(path.Dir(location)), files: map[string]string{}, id: identify(location, text, used)}
			used[p.id] = true
			pages[key] = p
			s.pages = append(s.pages, p)
		}
		if language == "" {
			p.files["en"], p.files["pt"] = name, name
		} else {
			p.files[language] = name
		}
		p.revision ^= int(sum[0])<<16 | int(sum[1])<<8 | int(sum[2])
		s.byFile[name] = p
	}
	for _, p := range s.pages {
		p.revision++
		for _, language := range []string{"en", "pt"} {
			if p.files[language] == "" {
				p.files[language] = p.files[other(language)]
			}
		}
	}
	hash.Sum(s.digest[:0])
	return nil
}

func labelDigest(labels map[string]string) string {
	var lines []string
	for dir, title := range labels {
		lines = append(lines, fmt.Sprintf("%q=%q", dir, title))
	}
	slices.Sort(lines)
	return strings.Join(lines, " ")
}

func other(language string) string {
	if language == "en" {
		return "pt"
	}
	return "en"
}

// identify keeps the page ID of a published edition. Other pages get an ID from
// their path, so favorites survive a new import.
func identify(name, text string, used map[int]bool) int {
	base := strings.TrimSuffix(path.Base(name), path.Ext(name))
	if match := sectionOne.FindStringSubmatch(text); match != nil && match[1] == base {
		if id, err := strconv.Atoi(base); err == nil && !used[id] {
			return id
		}
	}
	hash := fnv.New32a()
	_, _ = io.WriteString(hash, strings.ToLower(name))
	id := firstID + int(hash.Sum32()%firstID)
	for used[id] {
		id++
	}
	return id
}

// slug builds a category path the search filter accepts.
func slug(name string) string {
	var out strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(name)) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			out.WriteRune(r)
		case unicode.Is(unicode.Mn, r):
		default:
			out.WriteByte(' ')
		}
	}
	result := strings.Join(strings.Fields(out.String()), "-")
	if result == "" {
		hash := fnv.New32a()
		_, _ = io.WriteString(hash, name)
		return fmt.Sprintf("folder-%08x", hash.Sum32())
	}
	if len(result) == 1 && result[0] <= '9' || len(result) > 1 && result[0] <= '9' && result[1] == '-' {
		return "0" + result
	}
	return result
}

// readable turns a file or folder name into a title.
func readable(name string) string {
	title := leading.ReplaceAllString(name, "")
	title = strings.Join(strings.FieldsFunc(title, func(r rune) bool { return r == '_' || r == '-' || unicode.IsSpace(r) }), " ")
	if title == "" {
		return name
	}
	first, size := utf8.DecodeRuneInString(title)
	return string(unicode.ToUpper(first)) + title[size:]
}

func (s *source) bytes(name string, limit int64) ([]byte, error) {
	file, err := s.files.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s is too large", name)
	}
	if s.read += int64(len(data)); s.read > maxTotal {
		return nil, errors.New("the folder is too large")
	}
	return data, nil
}

func (s *source) text(name string) (string, error) {
	data, err := s.bytes(name, maxPage)
	if err != nil {
		return "", err
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(data) {
		encoding, _, _ := charset.DetermineEncoding(data, "")
		if data, err = encoding.NewDecoder().Bytes(data); err != nil {
			return "", fmt.Errorf("decode %s: %w", name, err)
		}
	}
	return strings.ReplaceAll(string(data), "\x00", ""), nil
}
