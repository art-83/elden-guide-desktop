package bundle

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/models"
)

// Editions lists the current wiki first, then the stored ones by name.
func (i *Installer) Editions(ctx context.Context) ([]models.WikiEdition, error) {
	editions := []models.WikiEdition{}
	if current, err := describe(ctx, filepath.Join(i.root, filepath.FromSlash(databaseName))); err == nil {
		current.Current = true
		editions = append(editions, current)
	}
	entries, err := os.ReadDir(filepath.Join(i.root, filepath.FromSlash(Previous)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var stored []models.WikiEdition
	for _, entry := range entries {
		info, err := describe(ctx, filepath.Join(i.stored(entry.Name()), filepath.FromSlash(databaseName)))
		if err != nil || info.ID != entry.Name() || len(editions) > 0 && editions[0].ID == info.ID {
			continue
		}
		stored = append(stored, info)
	}
	slices.SortFunc(stored, func(a, b models.WikiEdition) int {
		return strings.Compare(a.Title+a.ID, b.Title+b.ID)
	})
	return append(editions, stored...), ctx.Err()
}

// Activate swaps the current wiki with a stored one. Neither is discarded.
func (i *Installer) Activate(ctx context.Context, id string) error {
	if !editionID.MatchString(id) {
		return errors.New("invalid wiki edition")
	}
	if !i.busy.TryLock() {
		return errors.New("a wiki is already being installed")
	}
	defer i.busy.Unlock()
	current := i.edition(ctx)
	if current == id {
		return errors.New("this wiki is already active")
	}
	source := i.stored(id)
	if info, err := describe(ctx, filepath.Join(source, filepath.FromSlash(databaseName))); err != nil || info.ID != id {
		return errors.New("stored wiki not found")
	}
	var names []string
	if err := filepath.WalkDir(source, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(source, name)
		names = append(names, relative)
		return err
	}); err != nil {
		return err
	}
	if err := i.library.Replace(func() error { return i.swap(source, i.stored(current), names) }); err != nil {
		return err
	}
	// Every file moved out, so only empty folders remain.
	return os.RemoveAll(source)
}

// Remove deletes a wiki for good. Removing the current one leaves the application without a
// wiki. Its files under static/wiki stay, because they can be sources or belong to other wikis.
func (i *Installer) Remove(ctx context.Context, id string) error {
	if !editionID.MatchString(id) {
		return errors.New("invalid wiki edition")
	}
	if !i.busy.TryLock() {
		return errors.New("a wiki is already being installed")
	}
	defer i.busy.Unlock()
	if i.edition(ctx) == id {
		return i.library.Replace(func() error {
			if err := i.unused(); err != nil {
				return err
			}
			return os.Remove(filepath.Join(i.root, filepath.FromSlash(databaseName)))
		})
	}
	folder := i.stored(id)
	if info, err := os.Lstat(folder); err != nil || !info.IsDir() {
		return errors.New("stored wiki not found")
	}
	return os.RemoveAll(folder)
}

func (i *Installer) stored(id string) string {
	return filepath.Join(i.root, filepath.FromSlash(Previous), id)
}

// describe reads the summary of a database without checking its contents.
func describe(ctx context.Context, file string) (models.WikiEdition, error) {
	var info models.WikiEdition
	stat, err := os.Stat(file)
	if err != nil {
		return info, err
	}
	info.Size = stat.Size()
	db, err := wiki.OpenReadOnly(file)
	if err != nil {
		return info, err
	}
	defer db.Close()
	var build string
	if err := db.QueryRowContext(ctx, `SELECT build_id,embedding_status='ready',(SELECT count(*) FROM page_translations WHERE language='en' AND path NOT LIKE '%wiki-drafts/%'),
 coalesce((SELECT title_en FROM categories WHERE path='.'),'') FROM wiki_metadata WHERE id=1`).
		Scan(&build, &info.Vectors, &info.Pages, &info.Title); err != nil {
		return info, err
	}
	if !buildID.MatchString(build) {
		return info, errors.New("invalid wiki metadata")
	}
	// Databases of one build differ in what they carry, such as images.
	sum := sha256.Sum256(fmt.Appendf(nil, "%s %d", build, info.Size))
	info.ID = hex.EncodeToString(sum[:8])
	return info, nil
}
