package backend_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/environment"
)

func TestEnvManager(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(`# comment

TARGET_SAVE_DIRECTORY = "C:\Games\Elden Ring\#1" # path
TOKEN=a=b#c # comment
EMPTY=
NAME=old
NAME='new value'`)
	manager, err := environment.NewEnvManager(path)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"TARGET_SAVE_DIRECTORY": `C:\Games\Elden Ring\#1`,
		"TOKEN":                 "a=b#c",
		"EMPTY":                 "",
		"NAME":                  "new value",
	} {
		if got, ok := manager.Lookup(key); !ok || got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	if _, ok := manager.Lookup("MISSING"); ok {
		t.Error("Lookup returned true for a missing key")
	}

	for _, bad := range []string{"missing separator", "=value", "KEY='secret"} {
		write("NAME=changed\n" + bad)
		if err := manager.Load(); err == nil || !strings.Contains(err.Error(), ":2:") || strings.Contains(err.Error(), "secret") {
			t.Errorf("unexpected configuration error: %v", err)
		}
		if manager.Get("NAME") != "new value" {
			t.Error("failed reload changed the previous value")
		}
	}
	write("NAME=final")
	if err := manager.Load(); err != nil {
		t.Fatal(err)
	}
	if manager.Get("NAME") != "final" || manager.Get("TOKEN") != "" {
		t.Error("reload did not replace the previous values")
	}
}

func TestMissingEnvFile(t *testing.T) {
	_, err := environment.NewEnvManager(filepath.Join(t.TempDir(), ".env"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected a file not found error, got: %v", err)
	}
}

func TestLoadFrom(t *testing.T) {
	var env environment.EnvManager
	if err := env.LoadFrom(strings.NewReader("A=first\r\nB='x=y'\r\nC=foo#bar\t# ignore")); err != nil {
		t.Fatal(err)
	}
	if env.Get("B") != "x=y" || env.Get("C") != "foo#bar" {
		t.Fatal("invalid value parsing")
	}
	for _, input := range []string{"A=other\nBAD KEY=x", "A=other\nKEY='ok' trailing", "A=other\nB=" + strings.Repeat("x", 70000)} {
		if env.LoadFrom(strings.NewReader(input)) == nil || env.Get("A") != "first" {
			t.Fatal("invalid input changed the current configuration")
		}
	}
}

func TestOptionalEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	manager, err := environment.LoadOptional("")
	if err != nil || manager.Get("A") != "" {
		t.Fatal("missing optional configuration must be empty")
	}
	if err := os.WriteFile(".env", []byte("malformed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := environment.LoadOptional(""); err == nil {
		t.Fatal("malformed optional file was ignored")
	}
}
