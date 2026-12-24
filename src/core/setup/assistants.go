package setup

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/art-83/elden-guide-desktop/src/models"
)

const checkTimeout = 20 * time.Second

type tool struct {
	binary string
	login  []string
}

// Both login commands only report the account status and use no quota.
var assistants = map[string]tool{
	"codex":       {"codex", []string{"login", "status"}},
	"antigravity": {"agy", []string{"login", "--status"}},
}

type Probe struct{}

// Check starts the tool to confirm that it runs and has a signed-in account.
func (Probe) Check(ctx context.Context, name string) (models.AssistantCheck, error) {
	tool, ok := assistants[name]
	if !ok {
		return models.AssistantCheck{}, errors.New("unknown assistant")
	}
	binary, err := locate(tool.binary)
	if err != nil {
		return models.AssistantCheck{Status: models.AssistantMissing}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	version, err := run(ctx, binary, "--version")
	if err != nil {
		return models.AssistantCheck{Status: models.AssistantFailed}, nil
	}
	result := models.AssistantCheck{Status: models.AssistantReady, Version: firstVersion(version)}
	if _, err := run(ctx, binary, tool.login...); err != nil {
		result.Status = models.AssistantFailed
		var exit *exec.ExitError
		if ctx.Err() == nil && errors.As(err, &exit) {
			result.Status = models.AssistantSignedOut
		}
	}
	return result, nil
}

// locate also looks where the official installers write. A program installed while
// the app is open is not on its PATH yet, so the folder is added for this process.
func locate(name string) (string, error) {
	file, err := exec.LookPath(name)
	if err == nil {
		return file, nil
	}
	for _, directory := range installDirectories() {
		if !filepath.IsAbs(directory) {
			continue
		}
		file, e := exec.LookPath(filepath.Join(directory, name))
		if e != nil {
			continue
		}
		if !slices.Contains(filepath.SplitList(os.Getenv("PATH")), directory) {
			_ = os.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+directory)
		}
		return file, nil
	}
	return "", err
}

func run(ctx context.Context, binary string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = os.TempDir()
	cmd.WaitDelay = time.Second
	hide(cmd)
	out, err := cmd.Output()
	return string(out), err
}

// firstVersion ignores labels such as "codex-cli" around the number.
func firstVersion(text string) string {
	for _, word := range strings.Fields(text) {
		word = strings.TrimPrefix(word, "v")
		if len(word) < 32 && word[:min(1, len(word))] >= "0" && word[:min(1, len(word))] <= "9" {
			return word
		}
	}
	return ""
}
