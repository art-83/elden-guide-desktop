package integration_test

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Run with MELINA_WAYLAND_BINARY pointing at a built desktop in an isolated Wayland session.
func TestMelinaSubmitsFirstFrame(t *testing.T) {
	binary := os.Getenv("MELINA_WAYLAND_BINARY")
	if binary == "" {
		t.Skip("requires a desktop build and a Wayland compositor with layer shell")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "--melina")
	cmd.Env = append(os.Environ(), "WAYLAND_DEBUG=client", "GDK_BACKEND=wayland")
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	log, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { input.Close(); cancel(); _ = cmd.Wait() }()
	layer := regexp.MustCompile(`get_layer_surface\(.*(wl_surface[#@][0-9]+), .*"elden-guide-melina"`)
	var surface string
	// Opt into this check on compositors with a working EGL renderer.
	requireEGL := os.Getenv("MELINA_TEST_EGL") == "1"
	var buffer, commit, entered, egl bool
	scanner := bufio.NewScanner(log)
	for scanner.Scan() {
		line := scanner.Text()
		if surface == "" {
			if match := layer.FindStringSubmatch(line); match != nil {
				surface = match[1]
			}
			continue
		}
		if !strings.Contains(line, surface+".") {
			continue
		}
		egl = egl || (strings.Contains(line, "EGLSurface(") && strings.Contains(line, ".attach(wl_buffer"))
		buffer = buffer || strings.Contains(line, ".attach(wl_buffer")
		commit = commit || buffer && strings.Contains(line, ".commit()")
		entered = entered || strings.Contains(line, ".enter(wl_output")
		if commit && entered && (!requireEGL || egl) {
			return
		}
	}
	t.Fatalf("overlay failed to display: surface=%q buffer=%v commit=%v entered=%v EGL=%v error=%v", surface, buffer, commit, entered, egl, scanner.Err())
}
