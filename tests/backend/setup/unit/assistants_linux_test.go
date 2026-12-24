package setup_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/setup"
	"github.com/art-83/elden-guide-desktop/src/models"
)

func command(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestAssistantChecks(t *testing.T) {
	home := t.TempDir()
	bin := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin)
	check := func(name string) models.AssistantCheck {
		t.Helper()
		got, err := setup.Probe{}.Check(t.Context(), name)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := check("codex"); got.Status != models.AssistantMissing {
		t.Fatal(got)
	}
	command(t, bin, "codex", `[ "$*" = --version ] && echo "codex-cli 1.2.3" && exit; [ "$*" = "login status" ]`)
	if got := check("codex"); got.Status != models.AssistantReady || got.Version != "1.2.3" {
		t.Fatal(got)
	}
	command(t, bin, "codex", `[ "$*" = --version ] && echo "codex-cli 1.2.3" && exit; exit 1`)
	if got := check("codex"); got.Status != models.AssistantSignedOut {
		t.Fatal(got)
	}
	command(t, bin, "codex", `exit 3`)
	if got := check("codex"); got.Status != models.AssistantFailed {
		t.Fatal(got)
	}
	local := filepath.Join(home, ".local", "bin")
	command(t, local, "agy", `[ "$*" = --version ] && echo 1.6.1 && exit; [ "$*" = "login --status" ]`)
	if got := check("antigravity"); got.Status != models.AssistantReady || got.Version != "1.6.1" {
		t.Fatal(got)
	}
	if os.Getenv("PATH") != bin+":"+local {
		t.Fatal("new program not available to calls:", os.Getenv("PATH"))
	}
	if _, err := (setup.Probe{}).Check(t.Context(), "sh"); err == nil {
		t.Fatal("ran an unknown program")
	}
	if (setup.Probe{}).Audio() {
		t.Fatal("audio tools reported without files")
	}
	command(t, bin, "parec", "")
	command(t, bin, "pacat", "")
	if !(setup.Probe{}).Audio() {
		t.Fatal("audio tools not found")
	}
}
