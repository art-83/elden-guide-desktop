package integration_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/savereader"
)

func TestRejectInvalidSaveWithoutWriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ER0000.sl2")
	initial := []byte("invalid save")
	if err := os.WriteFile(path, initial, 0600); err != nil {
		t.Fatal(err)
	}
	reader := &savereader.SaveForge{}
	if _, err := reader.Characters(path); err == nil {
		t.Fatal("expected an invalid save error")
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(initial, data) {
		t.Fatal("save changed during read")
	}
}
