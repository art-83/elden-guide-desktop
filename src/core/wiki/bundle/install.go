package bundle

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/art-83/elden-guide-desktop/src/core/wiki/tree"
	"github.com/art-83/elden-guide-desktop/src/models"
)

// Previous holds replaced files by edition, under their original paths.
const Previous = "data/sqlite/.wiki-previous"

// Library lets an installation replace files that are in use.
type Library interface {
	Replace(change func() error) error
}

type Installer struct {
	root     string
	library  Library
	busy     sync.Mutex
	progress tracker
	mu       sync.Mutex
	pick     func(folder bool) (string, error)
}

func NewInstaller(root string, library Library) *Installer {
	return &Installer{root: root, library: library}
}

// UsePicker sets the file and folder dialogs once the desktop window is ready.
func (i *Installer) UsePicker(pick func(folder bool) (string, error)) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.pick = pick
}

func (i *Installer) Choose(ctx context.Context, folder bool) (models.WikiPackage, error) {
	i.mu.Lock()
	pick := i.pick
	i.mu.Unlock()
	if pick == nil {
		return models.WikiPackage{}, errors.New("file selection is unavailable")
	}
	file, err := pick(folder)
	if err != nil || file == "" {
		return models.WikiPackage{}, err
	}
	return i.Install(ctx, file)
}

// Wait returns once no installation is running.
func (i *Installer) Wait() {
	i.busy.Lock()
	defer i.busy.Unlock()
}

// Install accepts a wiki package, a wiki database, a folder of pages or a zip of that folder.
// It validates everything before it touches the current wiki.
func (i *Installer) Install(ctx context.Context, file string) (models.WikiPackage, error) {
	info, err := os.Stat(file)
	if err != nil {
		return models.WikiPackage{}, err
	}
	if info.IsDir() {
		if file, err = filepath.Abs(file); err != nil {
			return models.WikiPackage{}, err
		}
		root, err := os.OpenRoot(file)
		if err != nil {
			return models.WikiPackage{}, err
		}
		defer root.Close()
		return i.install(ctx, func(stage string) (*models.WikiPackage, error) {
			return nil, i.publish(ctx, root.FS(), filepath.Base(root.Name()), stage)
		})
	}
	if database, err := isDatabase(file); err != nil || database {
		if err != nil {
			return models.WikiPackage{}, err
		}
		return i.install(ctx, func(stage string) (*models.WikiPackage, error) {
			return nil, i.copyDatabase(ctx, file, stage)
		})
	}
	archive, err := zip.OpenReader(file)
	if err != nil {
		return models.WikiPackage{}, fmt.Errorf("open wiki package: %w", err)
	}
	defer archive.Close()
	return i.install(ctx, func(stage string) (*models.WikiPackage, error) {
		if !slices.ContainsFunc(archive.File, func(f *zip.File) bool { return f.Name == manifestName }) {
			files, name := unwrap(&archive.Reader)
			if name == "" {
				name = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
			}
			return nil, i.publish(ctx, files, name, stage)
		}
		return i.unpack(ctx, &archive.Reader, stage)
	})
}

// unwrap skips the single folder that most archivers put around the contents.
func unwrap(files fs.FS) (fs.FS, string) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil || len(entries) != 1 || !entries[0].IsDir() {
		return files, ""
	}
	inner, err := fs.Sub(files, entries[0].Name())
	if err != nil {
		return files, ""
	}
	return inner, entries[0].Name()
}

func isDatabase(name string) (bool, error) {
	file, err := os.Open(name)
	if err != nil {
		return false, err
	}
	defer file.Close()
	const magic = "SQLite format 3\x00"
	header := make([]byte, len(magic))
	if _, err := io.ReadFull(file, header); err != nil {
		return false, nil
	}
	return string(header) == magic, nil
}

// copyDatabase refuses a database with pending changes, because the file alone is incomplete.
func (i *Installer) copyDatabase(ctx context.Context, name, stage string) error {
	for _, suffix := range []string{"-wal", "-journal"} {
		if info, err := os.Stat(name + suffix); err == nil && info.Size() > 0 {
			return errors.New("the wiki database has pending changes: close the program using it")
		}
	}
	in, err := os.Open(name)
	if err != nil {
		return err
	}
	defer in.Close()
	dest := filepath.Join(stage, filepath.FromSlash(databaseName))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	info, err := in.Stat()
	if err != nil {
		return errors.Join(err, out.Close())
	}
	i.progress.start(stageCopying, info.Size())
	// Copying between files lets the system share blocks instead of duplicating gigabytes.
	for err == nil {
		if err = ctx.Err(); err == nil {
			var n int64
			n, err = io.CopyN(out, in, 64<<20)
			i.progress.add(n)
		}
	}
	if err == io.EOF {
		err = nil
	}
	return errors.Join(err, out.Close())
}

func (i *Installer) publish(ctx context.Context, files fs.FS, name, stage string) error {
	database := filepath.Join(stage, filepath.FromSlash(databaseName))
	if err := os.MkdirAll(filepath.Dir(database), 0o755); err != nil {
		return err
	}
	i.progress.start(stageBuilding, 0)
	return tree.Build(ctx, files, name, database, func(done, total int) {
		if done == 0 {
			i.progress.start(stageBuilding, int64(total))
			return
		}
		i.progress.add(1)
	})
}

func (i *Installer) unpack(ctx context.Context, archive *zip.Reader, stage string) (*models.WikiPackage, error) {
	manifest, files, err := list(archive)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, entry := range files {
		total += int64(entry.UncompressedSize64)
	}
	i.progress.start(stageCopying, total)
	for _, entry := range files {
		hash := sha256.New()
		if err := extract(ctx, entry, filepath.Join(stage, filepath.FromSlash(entry.Name)), hash, &i.progress); err != nil {
			return nil, fmt.Errorf("read %s: %w", entry.Name, err)
		}
		if entry.Name == databaseName && hex.EncodeToString(hash.Sum(nil)) != manifest.SHA256 {
			return nil, errors.New("wiki database does not match its package")
		}
	}
	return &manifest, nil
}

// install stages an edition with fill, checks it and swaps in the files that differ.
// fill returns the description the edition must match, if it came with one.
func (i *Installer) install(ctx context.Context, fill func(stage string) (*models.WikiPackage, error)) (models.WikiPackage, error) {
	var none models.WikiPackage
	if !i.busy.TryLock() {
		return none, errors.New("a wiki is already being installed")
	}
	defer i.busy.Unlock()
	defer i.progress.start("", 0)
	parent := filepath.Join(i.root, "data", "sqlite")
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return none, err
	}
	stage, err := os.MkdirTemp(parent, ".wiki-install-")
	if err != nil {
		return none, err
	}
	defer os.RemoveAll(stage)
	manifest, err := fill(stage)
	if err != nil {
		return none, err
	}
	info, err := inspect(ctx, filepath.Join(stage, filepath.FromSlash(databaseName)), &i.progress)
	if err != nil {
		return none, err
	}
	i.progress.start(stageInstalling, 0)
	if manifest != nil {
		info.SHA256 = manifest.SHA256
		if info != *manifest {
			return none, errors.New("wiki package description does not match its contents")
		}
	}
	changed, err := i.changes(ctx, stage)
	if err != nil || len(changed) == 0 {
		return info, err
	}
	previous := filepath.Join(i.root, filepath.FromSlash(Previous), i.edition(ctx))
	if err := i.library.Replace(func() error { return i.swap(stage, previous, changed) }); err != nil {
		return none, err
	}
	return info, nil
}

func (i *Installer) changes(ctx context.Context, stage string) ([]string, error) {
	var changed []string
	err := filepath.WalkDir(stage, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(stage, name)
		if err != nil {
			return err
		}
		same, err := matches(ctx, filepath.Join(i.root, relative), name)
		if err == nil && !same {
			changed = append(changed, relative)
		}
		return err
	})
	return changed, err
}

// edition names the folder that keeps the current files.
func (i *Installer) edition(ctx context.Context) string {
	info, err := describe(ctx, filepath.Join(i.root, filepath.FromSlash(databaseName)))
	if err != nil {
		return "unknown"
	}
	return info.ID
}

func list(archive *zip.Reader) (manifest models.WikiPackage, files []*zip.File, err error) {
	invalid := func(reason string) (models.WikiPackage, []*zip.File, error) {
		return models.WikiPackage{}, nil, errors.New("invalid wiki package: " + reason)
	}
	seen := map[string]bool{}
	for _, entry := range archive.File {
		if seen[entry.Name] || !entry.Mode().IsRegular() {
			return invalid("unexpected entry")
		}
		seen[entry.Name] = true
		limit := uint64(maxFile)
		switch {
		case entry.Name == manifestName:
			limit = maxManifest
		case entry.Name == databaseName:
			limit = maxDatabase
		case !contentFile.MatchString(entry.Name):
			return invalid("unexpected entry")
		}
		if entry.UncompressedSize64 > limit {
			return invalid("entry is too large")
		}
		if entry.Name != manifestName {
			files = append(files, entry)
		}
	}
	if !seen[manifestName] || !seen[databaseName] {
		return invalid("missing wiki")
	}
	reader, err := archive.Open(manifestName)
	if err != nil {
		return manifest, nil, err
	}
	defer reader.Close()
	if json.NewDecoder(io.LimitReader(reader, maxManifest)).Decode(&manifest) != nil {
		return invalid("unreadable description")
	}
	if manifest.Format != format {
		return manifest, nil, fmt.Errorf("unsupported wiki package format %d", manifest.Format)
	}
	return manifest, files, nil
}

func extract(ctx context.Context, entry *zip.File, dest string, hash io.Writer, progress *tracker) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	in, err := entry.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	// Reading past the declared size exposes entries that lie about it.
	limit := int64(entry.UncompressedSize64)
	n, err := io.Copy(io.MultiWriter(out, hash), io.LimitReader(contextReader{ctx, progress.reading(in.Read)}, limit+1))
	if err == nil && n != limit {
		err = errors.New("unexpected size")
	}
	if err == nil && entry.Name == databaseName {
		err = out.Sync()
	}
	return errors.Join(err, out.Close())
}

// matches compares an installed file with a staged one.
func matches(ctx context.Context, installed, staged string) (bool, error) {
	info, err := os.Lstat(installed)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s is not a regular file", installed)
	}
	if other, err := os.Stat(staged); err != nil || other.Size() != info.Size() {
		return false, err
	}
	var sums [2][]byte
	for n, name := range []string{installed, staged} {
		file, err := os.Open(name)
		if err != nil {
			return false, err
		}
		hash := sha256.New()
		_, err = io.Copy(hash, contextReader{ctx, file.Read})
		file.Close()
		if err != nil {
			return false, err
		}
		sums[n] = hash.Sum(nil)
	}
	return bytes.Equal(sums[0], sums[1]), nil
}

// unused fails while another program writes to the current database.
func (i *Installer) unused() error {
	database := filepath.Join(i.root, filepath.FromSlash(databaseName))
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(database + suffix); !errors.Is(err, os.ErrNotExist) {
			return errors.New("the wiki database is being changed by another program")
		}
	}
	return nil
}

// swap moves staged files into place and the current ones to previous.
// It returns every original if a move fails.
func (i *Installer) swap(stage, previous string, names []string) (err error) {
	if err := i.unused(); err != nil {
		return err
	}
	type move struct{ from, to string }
	var done []move
	rename := func(from, to string) error {
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.Rename(from, to); err != nil {
			return err
		}
		done = append(done, move{from, to})
		return nil
	}
	defer func() {
		if err == nil {
			return
		}
		for n := len(done) - 1; n >= 0; n-- {
			err = errors.Join(err, os.Rename(done[n].to, done[n].from))
		}
	}()
	for _, name := range names {
		current := filepath.Join(i.root, name)
		if _, e := os.Lstat(current); e == nil {
			if err = rename(current, filepath.Join(previous, name)); err != nil {
				return err
			}
		}
		if err = rename(filepath.Join(stage, name), current); err != nil {
			return err
		}
	}
	return nil
}
