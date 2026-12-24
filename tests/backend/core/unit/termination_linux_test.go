package backend_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/launcher"
)

func TestTerminateOnlyMappedGame(t *testing.T) {
	if file := os.Getenv("ELDEN_TEST_MAPPED_LIBRARY"); file != "" {
		f, err := os.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		data, err := syscall.Mmap(int(f.Fd()), 0, 4096, syscall.PROT_READ, syscall.MAP_PRIVATE)
		if err != nil {
			t.Fatal(err)
		}
		defer syscall.Munmap(data)
		if err := os.WriteFile("/proc/self/comm", []byte("eldenring.exe"), 0600); err != nil {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Second)
		return
	}
	library := filepath.Join(t.TempDir(), "elden_guide_beacon.dll")
	if err := os.WriteFile(library, make([]byte, 4096), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestTerminateOnlyMappedGame$")
	cmd.Env = append(os.Environ(), "ELDEN_TEST_MAPPED_LIBRARY="+library)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	game := launcher.System()
	for deadline := time.Now().Add(3 * time.Second); !game.Loaded(library); {
		if time.Now().After(deadline) {
			t.Fatal("test process not found")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := game.Terminate(t.Context(), library[:len(library)-1]); !errors.Is(err, launcher.ErrGameClosed) {
		t.Fatal("partial path accepted", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if !errors.Is(game.Terminate(ctx, library), context.Canceled) {
		t.Fatal("ignored cancellation")
	}
	if err := game.Terminate(t.Context(), library); err != nil {
		t.Fatal(err)
	}
	if cmd.Wait() == nil || cmd.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatal("expected process termination")
	}
}
