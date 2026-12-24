package backend_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// fakeGame keeps its state in files so a supervising process can share it.
type fakeGame string

func newFakeGame(t *testing.T) fakeGame { return fakeGame(t.TempDir()) }

func (g fakeGame) is(name string) bool {
	_, err := os.Stat(filepath.Join(string(g), name))
	return err == nil
}

func (g fakeGame) set(t *testing.T, name string, on bool) {
	t.Helper()
	path := filepath.Join(string(g), name)
	if !on {
		_ = os.Remove(path)
	} else if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func (g fakeGame) Running() bool { return g.is("running") }
func (g fakeGame) Loaded(library string) bool {
	_, err := os.Stat(library)
	return err == nil && g.is("loaded")
}

func (g fakeGame) Terminate(ctx context.Context, library string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !g.Loaded(library) {
		return os.ErrNotExist
	}
	return os.Remove(filepath.Join(string(g), "running"))
}
