package bundle

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/models"
)

// Export writes the edition under root to a new package. Map images are always
// included. allImages adds the article images, which take several gigabytes.
func Export(ctx context.Context, root, out string, allImages bool) (info models.WikiPackage, err error) {
	if _, err := os.Lstat(out); !errors.Is(err, os.ErrNotExist) {
		return info, fmt.Errorf("%s already exists", out)
	}
	database := filepath.Join(root, filepath.FromSlash(databaseName))
	if info, err = inspect(ctx, database, nil); err != nil {
		return info, err
	}
	files, err := contents(ctx, root, database, allImages)
	if err != nil {
		return info, err
	}
	if err = os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return info, err
	}
	temp, err := os.CreateTemp(filepath.Dir(out), ".wiki-package-*")
	if err != nil {
		return info, err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	archive := zip.NewWriter(temp)
	hash := sha256.New()
	if err = add(ctx, archive, root, databaseName, hash); err != nil {
		return info, err
	}
	info.SHA256 = hex.EncodeToString(hash.Sum(nil))
	for _, name := range files {
		if err = add(ctx, archive, root, name, io.Discard); err != nil {
			return info, err
		}
	}
	w, err := archive.Create(manifestName)
	if err != nil {
		return info, err
	}
	if err = json.NewEncoder(w).Encode(info); err != nil {
		return info, err
	}
	if err = errors.Join(archive.Close(), temp.Close()); err != nil {
		return info, err
	}
	return info, os.Rename(temp.Name(), out)
}

func contents(ctx context.Context, root, database string, allImages bool) ([]string, error) {
	stored, err := storedFiles(ctx, database)
	if err != nil {
		return nil, err
	}
	var files []string
	list := func(dir string, keep func(string) bool) error {
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		for _, entry := range entries {
			if entry.Type().IsRegular() && keep(entry.Name()) && !stored[path.Join(dir, entry.Name())] {
				files = append(files, path.Join(dir, entry.Name()))
			}
		}
		return err
	}
	if err := list(snapshots, snapshotFile.MatchString); err != nil {
		return nil, err
	}
	if allImages {
		err := list(assets, func(name string) bool { return imageFile.MatchString(name) || snapshotFile.MatchString(name) })
		return files, err
	}
	images, err := mapImages(ctx, database)
	if err != nil {
		return nil, err
	}
	err = list(assets, func(name string) bool { return slices.Contains(images, name) })
	return files, err
}

// storedFiles lists the files that the database already carries.
func storedFiles(ctx context.Context, database string) (map[string]bool, error) {
	db, err := wiki.OpenReadOnly(database)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	files := map[string]bool{}
	for table, query := range map[string]string{
		"wiki_image_data":    "SELECT '" + assets + "/'||name FROM wiki_image_data",
		"wiki_image_indexes": "SELECT '" + assets + "/'||page_id||'.json' FROM wiki_image_indexes",
		"wiki_snapshots":     "SELECT '" + snapshots + "/'||page_id||'.json' FROM wiki_snapshots",
	} {
		var exists bool
		if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE name=?)", table).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			continue
		}
		rows, err := db.QueryContext(ctx, query)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				rows.Close()
				return nil, err
			}
			files[name] = true
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// mapImages returns nothing for an edition without maps.
func mapImages(ctx context.Context, database string) ([]string, error) {
	db, err := wiki.OpenReadOnly(database)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var images []string
	for _, source := range []struct{ table, column string }{
		{"map_layers", "image"}, {"map_levels", "image"}, {"map_markers", "icon"}, {"map_markers", "photo"},
	} {
		var exists bool
		if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE name=?)", source.table).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			continue
		}
		rows, err := db.QueryContext(ctx, "SELECT DISTINCT "+source.column+" FROM "+source.table+" WHERE "+source.column+" IS NOT NULL")
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				rows.Close()
				return nil, err
			}
			images = append(images, name)
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return nil, err
		}
	}
	return images, nil
}

func add(ctx context.Context, archive *zip.Writer, root, name string, hash io.Writer) error {
	file, err := os.Open(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		return err
	}
	defer file.Close()
	header := &zip.FileHeader{Name: name, Method: zip.Deflate}
	if imageFile.MatchString(path.Base(name)) {
		header.Method = zip.Store
	}
	w, err := archive.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(io.MultiWriter(w, hash), contextReader{ctx, file.Read})
	return err
}
