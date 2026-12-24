package wiki_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/bundle"
	"github.com/art-83/elden-guide-desktop/src/models"
)

// watchedLibrary records the progress that is visible while files are replaced.
type watchedLibrary struct {
	*wiki.Store
	installer *bundle.Installer
	seen      models.WikiProgress
}

func (l *watchedLibrary) Replace(change func() error) error {
	l.seen = l.installer.Progress()
	return l.Store.Replace(change)
}

func TestInstallationReportsProgress(t *testing.T) {
	source := seedEdition(t, "")
	folder := folderOf(t, map[string]string{"x/one.md": "# One", "x/two.md": "# Two"})
	for name, tc := range map[string]struct{ file, first string }{
		"database": {filepath.Join(source, "data", "sqlite", "wiki.sqlite"), "copying"},
		"package":  {pack(t, source, true), "copying"},
		"folder":   {folder, "building"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			library := &watchedLibrary{Store: newStore(t, root)}
			library.installer = bundle.NewInstaller(root, library)
			stop, stages := make(chan struct{}), make(chan []string)
			go func() {
				var seen []string
				for {
					state := library.installer.Progress()
					if state.Done > state.Total || state.Done < 0 {
						t.Error(state)
					}
					if state.Stage != "" && !slices.Contains(seen, state.Stage) {
						seen = append(seen, state.Stage)
					}
					select {
					case <-stop:
						stages <- seen
						return
					default:
					}
				}
			}()
			_, err := library.installer.Install(t.Context(), tc.file)
			close(stop)
			seen := <-stages
			if err != nil {
				t.Fatal(err)
			}
			// Sampling can miss a short stage but never sees them out of order.
			order := []string{tc.first, "checking", "installing"}
			if !slices.IsSortedFunc(seen, func(a, b string) int { return slices.Index(order, a) - slices.Index(order, b) }) || slices.ContainsFunc(seen, func(s string) bool { return !slices.Contains(order, s) }) {
				t.Error(seen)
			}
			if library.seen.Stage != "installing" || library.installer.Progress() != (models.WikiProgress{}) {
				t.Error(library.seen, library.installer.Progress())
			}
			if _, err := library.installer.Install(t.Context(), filepath.Join(root, "missing")); err == nil || library.installer.Progress().Stage != "" {
				t.Error("failure left progress behind", err)
			}
		})
	}
}
