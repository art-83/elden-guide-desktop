package wiki_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/ai/codex"
)

func TestCodexCommand(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "fake codex")
	client := codex.Client{Binary: binary}
	run := func(ctx context.Context, body string) error {
		t.Helper()
		if err := os.WriteFile(binary, []byte("#!/bin/sh\nset -eu\n"+body), 0700); err != nil {
			t.Fatal(err)
		}
		claims, err := client.Answer(ctx, "Where is 'Blade' $(exit 1)?", "en", []string{"1. Blade | Location | Found in a cave."})
		if err == nil && (len(claims) != 1 || claims[0].Answer != "In a cave" || claims[0].Source != 1) {
			t.Fatal(claims)
		}
		return err
	}
	const valid = `test "$1" = exec
test "$2" = --json
test -s response.json
test "$*" = "exec --json -m gpt-6.3-astra -c model_reasoning_effort=\"medium\" --ephemeral --skip-git-repo-check --ignore-user-config --no-subagents --disable apps -s read-only --output-schema response.json -"
grep -Fq '$(exit 1)' 
echo '{"type":"item.completed","item":{"type":"agent_message","phase":"commentary","text":"ignored"}}'
cat <<'JSON'
{"type":"item.completed","item":{"type":"agent_message","phase":"final_answer","text":"{\"claims\":[{\"answer\":\"In a cave\",\"source\":1,\"quote\":\"Found in a cave.\"}]}"}}
{"type":"turn.completed"}
JSON
`
	if err := run(t.Context(), valid); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"exit 1", "echo invalid", `echo '{"type":"turn.failed"}'`, `echo '{"type":"turn.completed"}'`, valid + "exit 1"} {
		if err := run(t.Context(), body); err == nil {
			t.Fatal("accepted invalid output")
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if err := run(ctx, "exec sleep 10"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestPersistentServer(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "codex")
	script := `#!/bin/sh
echo started >> "$0.count"
while read -r line;do
 id=$(echo "$line" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')
 case "$line" in
 *'"method":"initialized"'*) continue;;
 *'"method":"thread/start"'*)
 case "$line" in *'"apps":false'*) ;; *) echo invalid; exit;; esac
 thread=$id;echo "{\"id\":$id,\"result\":{\"thread\":{\"id\":\"$id\"}}}";;
 *'"method":"turn/start"'*)
 case "$line" in
 *stall*) exec sleep 10;;
 *broken*) echo invalid; exit;;
 esac
 echo "{\"id\":$id,\"result\":{}}"
 printf '{"method":"item/completed","params":{"threadId":"%s","item":{"type":"agentMessage","text":"{\\"claims\\":[]}"}}}\n' "$thread"
 printf '{"method":"turn/completed","params":{"threadId":"%s","turn":{"status":"completed"}}}\n' "$thread";;
 *) echo "{\"id\":$id,\"result\":{}}";;
 esac
done
`
	if err := os.WriteFile(binary, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	server := codex.NewServer(binary)
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	for _, q := range []string{"first", "second", "broken", "recovered"} {
		_, err := server.Answer(ctx, q, "pt", nil)
		if (q == "broken") != (err != nil) {
			t.Fatal(q, err)
		}
	}
	b, err := os.ReadFile(binary + ".count")
	if err != nil || string(b) != "started\nstarted\n" {
		t.Fatal(string(b), err)
	}
	timeout, stop := context.WithTimeout(ctx, 150*time.Millisecond)
	defer stop()
	if _, err := server.Answer(timeout, "stall", "pt", nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	server.Close()
	if _, err := server.Answer(ctx, "after close", "pt", nil); err == nil {
		t.Fatal("closed server accepted work")
	}
}
