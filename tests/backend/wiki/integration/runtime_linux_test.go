package wiki_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/ai/embeddings"
	"github.com/art-83/elden-guide-desktop/src/models"
)

func TestEncoderCancellationAndRestart(t *testing.T) {
	root := t.TempDir()
	write := func(path, text string) {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write("data/sqlite/wiki.sqlite", "test")
	const worker = "bin/rag/env/bin/python"
	write(worker, "#!/bin/sh\nexec sleep 15\n")
	local := embeddings.NewVectorWorker(root)
	defer local.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := local.Nearest(ctx, models.WikiQuery{}, "test"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	stopped := time.Now()
	local.Release()
	if time.Since(stopped) > 2*time.Second {
		t.Fatal("release waited for a stuck encoder")
	}
	write(worker, `#!/bin/sh
test "$*" = "-B -m src.core.ai.embeddings.server" || exit 1
test -f data/sqlite/wiki.sqlite || exit 1
test ! -d scripts || exit 1
while read -r line; do echo '[{"id":4,"score":1}]'; done
`)
	for range 2 {
		hits, err := local.Nearest(t.Context(), models.WikiQuery{}, "test")
		if err != nil || len(hits) != 1 || hits[0].ID != 4 {
			t.Fatal(hits, err)
		}
	}
}

func TestSlowEncoderKeepsLoading(t *testing.T) {
	root := t.TempDir()
	starts := filepath.Join(root, "starts")
	for path, text := range map[string]string{
		"data/sqlite/wiki.sqlite": "test",
		"bin/rag/env/bin/python": `#!/bin/sh
echo started >> starts
sleep 0.5
n=0
while read -r line; do n=$((n+1)); echo "[{\"id\":$n,\"score\":1}]"; done
`,
	} {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0700); err != nil {
			t.Fatal(err)
		}
	}
	local := embeddings.NewVectorWorker(root)
	defer local.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := local.Nearest(ctx, models.WikiQuery{}, "test"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	// The second query must not receive the answer to the abandoned one.
	hits, err := local.Nearest(t.Context(), models.WikiQuery{}, "test")
	if err != nil || len(hits) != 1 || hits[0].ID != 2 {
		t.Fatal(hits, err)
	}
	if data, err := os.ReadFile(starts); err != nil || string(data) != "started\n" {
		t.Fatalf("encoder restarted: %q, %v", data, err)
	}
}
