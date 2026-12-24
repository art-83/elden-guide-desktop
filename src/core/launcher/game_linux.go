package launcher

import (
	"context"
	"golang.org/x/sys/unix"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const me3Name = "me3"

type system struct{}

func System() Game { return system{} }

func processes() []string {
	var found []string
	names, _ := filepath.Glob("/proc/[0-9]*/comm")
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err == nil && strings.EqualFold(strings.TrimSpace(string(data)), "eldenring.exe") {
			found = append(found, filepath.Dir(name))
		}
	}
	return found
}

func (system) Running() bool { return len(processes()) > 0 }

func (system) Loaded(library string) bool {
	for _, process := range processes() {
		if loaded(process, library) {
			return true
		}
	}
	return false
}

func me3Arguments(bin string) []string {
	return []string{"--windows-binaries-dir", filepath.Join(bin, "win64")}
}

func hide(*exec.Cmd) {}

// The game must outlive the desktop app.
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func loaded(process, library string) bool {
	data, err := os.ReadFile(filepath.Join(process, "maps"))
	if err != nil {
		return false
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if path := strings.IndexByte(line, '/'); path >= 0 && line[path:] == library {
			return true
		}
	}
	return false
}

func (system) Terminate(ctx context.Context, library string) error {
	for _, process := range processes() {
		if !loaded(process, library) {
			continue
		}
		pid, err := strconv.Atoi(filepath.Base(process))
		if err != nil {
			return err
		}
		fd, err := unix.PidfdOpen(pid, 0)
		if err != nil {
			return err
		}
		defer unix.Close(fd)
		if !loaded(process, library) {
			return ErrGameClosed
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0)
	}
	return ErrGameClosed
}
