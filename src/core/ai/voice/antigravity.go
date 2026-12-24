package voice

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/ai/melina"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/aymanbagabas/go-pty"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type AntigravityProvider struct {
	History contracts.Conversations
	Audio   contracts.VoiceAudio
	Tools   *mcp.Server
}

type gravityCall struct {
	*Manager
	live    atomic.Bool
	confirm chan string
}

func (p AntigravityProvider) Open(ctx context.Context, options models.CallOptions) (contracts.VoiceCall, error) {
	path, err := exec.LookPath("agy")
	if err != nil {
		return nil, errors.New("install Antigravity CLI and sign in with agy login")
	}
	if p.Audio == nil {
		return nil, errors.New("missing voice audio device")
	}
	c := &gravityCall{Manager: NewWithTools(ctx, p.Audio, nil, p.Tools), confirm: make(chan string, 1)}
	c.style = options.Style
	c.recording = newRecording(p.History, "antigravity")
	err = c.start(options.Language, func(ctx context.Context, lang string) error { return c.runCLI(ctx, path, lang) })
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (c *gravityCall) Send(string) error {
	return errors.New("typed follow-ups are unavailable in Antigravity voice")
}
func (c *gravityCall) ConfirmWorkspace(request string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if request == "" || request != c.state.TrustRequest {
		return errors.New("workspace request expired")
	}
	c.state.TrustRequest = ""
	c.confirm <- request
	return nil
}

func (c *gravityCall) runCLI(parent context.Context, path, lang string) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	dir, err := os.MkdirTemp("", "melina-agy-")
	if err != nil {
		return errors.New("cannot prepare Antigravity workspace")
	}
	defer os.RemoveAll(dir)
	cleanup, err := c.workspace(ctx, dir, lang)
	if err != nil {
		return errors.New("cannot configure Antigravity tools")
	}
	defer cleanup()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return errors.New("cannot open local voice bridge")
	}
	defer listener.Close()
	term, err := pty.New()
	if err != nil {
		return errors.New("cannot open Antigravity terminal")
	}
	defer term.Close()
	if term.Resize(140, 44) != nil {
		return errors.New("cannot size Antigravity terminal")
	}
	cmd := term.Command(path, "--no-server", "--model", "gemini-4-neon-xhigh", "--mode", "plan", "--settings", "session.json")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "ANTIGRAVITY_MIC="+listener.Addr().String())
	started := time.Now()
	if cmd.Start() != nil {
		return errors.New("cannot start Antigravity CLI")
	}
	if unix, ok := term.(pty.UnixPty); ok {
		_ = unix.Slave().Close()
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	ready := make(chan struct{})
	if c.recording != nil {
		defer func() {
			select {
			case <-ready:
				c.collect(dir, started)
			default:
			}
		}()
	}
	var workers sync.WaitGroup
	defer func() {
		cancel()
		_ = listener.Close()
		workers.Wait()
		select {
		case <-exited:
			return
		default:
		}
		_, _ = term.Write([]byte("\x1b[18~"))
		select {
		case <-exited:
			return
		case <-time.After(300 * time.Millisecond):
		}
		_ = cmd.Process.Kill()
		<-exited
	}()
	reads := make(chan string, 16)
	go func() {
		defer close(reads)
		b := make([]byte, 8192)
		for {
			n, err := term.Read(b)
			if n > 0 {
				select {
				case reads <- string(b[:n]):
				case <-ctx.Done():
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	failed := make(chan error, 1)
	workers.Go(func() { failed <- c.bridge(ctx, listener, cmd.Process.Pid, ready) })
	return c.drive(ctx, term, dir, lang, reads, exited, ready, failed)
}

var agyEscape = regexp.MustCompile("\x1b(?:\\[[0-?]*[ -/]*[@-~]|\\][^\x07]*?(?:\x07|\x1b\\\\)|.)")

func (c *gravityCall) drive(ctx context.Context, term pty.Pty, dir, lang string, reads <-chan string, exited, ready <-chan struct{}, failed <-chan error) error {
	timer := time.NewTimer(40 * time.Second)
	defer timer.Stop()
	poll := time.NewTicker(3 * time.Second)
	defer poll.Stop()
	var raw string
	var launch, submit <-chan time.Time
	var waiting, requested, modelReady bool
	var seeding, seeded bool
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			return errors.New("voice startup timed out. Check agy login and voice availability")
		case <-exited:
			return errors.New("the Antigravity CLI exited")
		case <-poll.C:
			c.mu.Lock()
			lost := time.Since(c.lastPoll) > 20*time.Second
			c.mu.Unlock()
			if lost {
				return errors.New("voice interface disconnected")
			}
		case err := <-failed:
			return err
		case <-ready:
			c.live.Store(true)
			ready = nil
			timer.Stop()
			c.mu.Lock()
			c.state.Status = "connected"
			c.mu.Unlock()
		case request := <-c.confirm:
			if !waiting || request != dir {
				return errors.New("workspace confirmation expired")
			}
			if _, err := term.Write([]byte("\r")); err != nil {
				return errors.New("cannot confirm workspace")
			}
			raw = ""
			waiting = false
			timer.Reset(30 * time.Second)
		case <-launch:
			if ctx.Err() != nil {
				return nil
			}
			launch = nil
			if waiting {
				continue
			}
			raw = ""
			command := "/voice live"
			if !seeded {
				seeding = true
				command = melina.VoiceStart(lang)
			}
			if _, err := term.Write([]byte(command)); err != nil {
				return errors.New("cannot start live voice")
			}
			requested = true
			submit = time.After(300 * time.Millisecond)
		case <-submit:
			if ctx.Err() != nil {
				return nil
			}
			submit = nil
			if _, err := term.Write([]byte("\r")); err != nil {
				return errors.New("cannot submit live voice command")
			}
			raw = ""
		case chunk, ok := <-reads:
			if !ok {
				return errors.New("the Antigravity terminal closed")
			}
			raw += chunk
			if strings.Contains(raw, "\x1b[6n") {
				_, _ = term.Write([]byte("\x1b[1;1R"))
				raw = strings.ReplaceAll(raw, "\x1b[6n", "")
			}
			if len(raw) > 16384 {
				raw = raw[len(raw)-16384:]
			}
			if seeding && submit != nil {
				continue
			}
			text := strings.ToLower(strings.Join(strings.Fields(agyEscape.ReplaceAllString(raw, "")), " "))
			switch {
			case seeding && submit == nil && strings.Contains(text, "? for shortcuts"):
				seeding = false
				seeded = true
				launch = time.After(350 * time.Millisecond)
			case strings.Contains(text, "stopped voice chat"):
				return nil
			case strings.Contains(text, "usage limit reached"), strings.Contains(text, "live mode isn"), strings.Contains(text, "couldn't open the speaker"), strings.Contains(text, "couldn't connect"):
				return errors.New("live voice unavailable. Check Antigravity login, quota and CLI version")
			case !requested && strings.Contains(text, "do you trust the contents of this project?"):
				if !waiting && strings.Contains(text, "> yes, i trust this folder") && strings.Contains(text, strings.ToLower(dir)) {
					c.mu.Lock()
					c.state.TrustRequest = dir
					c.mu.Unlock()
					waiting = true
					timer.Reset(2 * time.Minute)
				}
			case !waiting && !requested && strings.Contains(text, "? for shortcuts") && strings.Contains(text, "plan"):
				if strings.Contains(text, "gemini ") && strings.Contains(text, " · ") {
					if !modelReady {
						// The CLI renders its model before Live has finished initializing.
						launch = time.After(2500 * time.Millisecond)
						modelReady = true
					}
				} else if launch == nil {
					launch = time.After(4 * time.Second)
				}
			}
		}
	}
}
