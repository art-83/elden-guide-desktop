package beacon_mod_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	source  = "../../../../src/native/beacon_mod"
	headers = "/usr/include/wine"
	libs    = "/usr/lib/wine/x86_64-windows"
	magic   = 0x31424745
)

func requireTools(t *testing.T, tools ...string) {
	t.Helper()
	for _, tool := range tools {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool, "is not installed")
		}
	}
}

func run(t *testing.T, dir string, env []string, name string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir, cmd.Env = dir, env
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", name, err, output)
	}
	return string(output)
}

func buildLibrary(t *testing.T) string {
	t.Helper()
	requireTools(t, "clang", "lld-link")
	if _, err := os.Stat(headers + "/windows"); err != nil {
		t.Skip("Wine headers are not installed")
	}
	dir := t.TempDir()
	run(t, source, nil, "./build.sh", dir)
	return dir
}

func TestCore(t *testing.T) {
	requireTools(t, "clang")
	program := filepath.Join(t.TempDir(), "core.exe")
	recovery := "-fno-sanitize-recover"
	if runtime.GOOS == "windows" {
		// The MSVC linker does not add the libraries that the sanitizer runtime needs.
		recovery = "-fsanitize-trap=undefined"
	}
	run(t, "", nil, "clang", "-std=c11", "-g", "-Wall", "-Wextra", "-Werror", "-fsanitize=undefined",
		recovery, "-I", source, "testdata/core_test.c", source+"/core.c", "-o", program)
	if got := run(t, "", nil, program); strings.TrimSpace(got) != "PASS" {
		t.Fatal(got)
	}
}

func TestLibraryBuilds(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(buildLibrary(t), "elden_guide_beacon.dll"))
	if err != nil || !bytes.HasPrefix(data, []byte("MZ")) || !bytes.Contains(data, []byte("beacon_mod_check\x00")) {
		t.Fatal("invalid library", err)
	}
}

func TestLibraryRefusesOtherProcesses(t *testing.T) {
	t.Parallel()
	requireTools(t, "wine", "wineserver")
	dir := buildLibrary(t)
	object := filepath.Join(dir, "host.obj")
	run(t, "", nil, "clang", "--target=x86_64-pc-windows-msvc", "-O1", "-ffreestanding", "-fno-stack-protector",
		"-isystem", headers+"/msvcrt", "-isystem", headers+"/windows", "-c", "testdata/host.c", "-o", object)
	link := func(args ...string) {
		run(t, dir, nil, "lld-link", append(args, "/nologo", "/nodefaultlib", object, libs+"/libkernel32.a", libs+"/libuser32.a")...)
	}
	link("/entry:start", "/subsystem:console", "/out:host.exe")
	env := []string{"WINEPREFIX=" + filepath.Join(dir, "prefix"), "WINEDEBUG=-all", "WINEDLLOVERRIDES=mscoree,mshtml="}
	for _, value := range os.Environ() {
		if !strings.HasPrefix(value, "DISPLAY=") && !strings.HasPrefix(value, "WAYLAND_DISPLAY=") && !strings.HasPrefix(value, "WINE") {
			env = append(env, value)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "prefix"), 0o700); err != nil {
		t.Fatal(err)
	}
	// The server stays in the background, so its output must not be piped.
	server := exec.Command("wineserver", "-p")
	server.Env = env
	if err := server.Run(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cmd := exec.Command("wineserver", "-k", "-w")
		cmd.Env = env
		_ = cmd.Run()
	})
	// A result of 0 stands for a request that got no response.
	ask := func(token, operation uint32, lifetime time.Duration, want int32) {
		t.Helper()
		var data bytes.Buffer
		_ = binary.Write(&data, binary.LittleEndian, struct {
			Magic, Token        uint32
			Deadline            uint64
			Operation, Argument uint32
			X, Y                float32
		}{magic, token, uint64(time.Now().Add(lifetime).Unix()), operation, 0, 10, 20})
		if err := os.WriteFile(filepath.Join(dir, "request"), data.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("wine", "host.exe")
		cmd.Dir, cmd.Env = dir, env
		if _ = cmd.Run(); cmd.ProcessState.ExitCode() != 42 {
			t.Fatal("host failed:", cmd.ProcessState)
		}
		reply, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("response-%08x", token)))
		if want == 0 {
			if err == nil {
				t.Fatal("invalid request answered")
			}
			return
		}
		if err != nil || len(reply) != 224 || binary.LittleEndian.Uint32(reply[4:]) != token || int32(binary.LittleEndian.Uint32(reply[8:])) != want {
			t.Fatal(reply, err)
		}
	}
	ask(0xabc, 2, 30*time.Second, -1)
	link("/dll", "/noentry", "/out:me3_mod_host.dll")
	for operation := range uint32(3) {
		ask(operation+1, operation+1, 30*time.Second, 1)
	}
	ask(4, 2, -5*time.Second, 0)
	ask(5, 9, 30*time.Second, 0)
	log, err := os.ReadFile(filepath.Join(dir, "elden_guide_beacon.log"))
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Not started by me3", "Unsupported game version. Nothing was called", "Invalid or expired request"} {
		if !strings.Contains(string(log), text) {
			t.Fatal(string(log))
		}
	}
}
