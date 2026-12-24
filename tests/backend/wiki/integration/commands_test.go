package wiki_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWikiCommands(t *testing.T) {
	dir := t.TempDir()
	cli := filepath.Join(dir, "wiki.exe")
	build := exec.Command("go", "build", "-o", cli, "./src/cmd/wiki")
	build.Dir = filepath.FromSlash("../../../..")
	if log, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, log)
	}
	if err := os.MkdirAll(filepath.Join(dir, "pages", "Weapons"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pages", "Weapons", "Blade.md"), []byte("# Blade\n\nA sharp blade."), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) error {
		cmd := exec.Command(cli, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("%v: %s", args, out)
		}
		return err
	}
	for _, args := range [][]string{
		{"build", "-source", "pages", "-out", "wiki.sqlite"},
		{"check", "-file", "wiki.sqlite"},
		{"install", "-root", "app", "-file", "wiki.sqlite"},
		{"pack", "-root", "app", "-out", "wiki.zip"},
		{"install", "-root", "other", "-file", "wiki.zip"},
	} {
		if err := run(args...); err != nil {
			t.Fatal(args, err)
		}
	}
	for _, root := range []string{"app", "other"} {
		if _, err := os.Stat(filepath.Join(dir, root, "data", "sqlite", "wiki.sqlite")); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{nil, {"dump"}, {"build"}, {"check"}, {"pack"}, {"install"}, {"check", "extra"}, {"pack", "-out", "x.zip", "-images", "none"}} {
		if run(args...) == nil {
			t.Fatalf("accepted invalid arguments %v", args)
		}
	}
}
