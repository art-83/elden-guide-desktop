package voice

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/ai/codex"
	"github.com/art-83/elden-guide-desktop/src/core/ai/melina"
	"github.com/pion/webrtc/v4"
)

type object = map[string]any
type event struct {
	ID     any             `json:"id"`
	Method string          `json:"method"`
	Error  json.RawMessage `json:"error"`
	Result struct{ Thread struct{ ID string } }
	Params struct {
		Tool      string
		Arguments json.RawMessage
		ThreadID  string
		SDP       string
		Role      string
		Text      string
	}
}

func (m *Manager) run(parent context.Context, lang string) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	dir, err := os.MkdirTemp("", "elden-voice-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	tools, err := connectTools(ctx, m.tools, m.index != nil)
	if err != nil {
		return err
	}
	defer tools.close()
	// Tools and lookups run beside the event loop. Only the loop writes to Codex.
	results := make(chan func() error)
	var pending sync.WaitGroup
	defer func() { cancel(); pending.Wait() }()
	background := func(work func() func() error) {
		pending.Go(func() {
			if reply := work(); reply != nil {
				select {
				case results <- reply:
				case <-ctx.Done():
				}
			}
		})
	}
	prompts := melina.Compose(lang, m.style, tools.names())
	pc, err := m.newPeer(ctx)
	if err != nil {
		return err
	}
	defer func() { cancel(); pc.Close(); pc.workers.Wait() }()
	cmd := exec.CommandContext(ctx, "codex", "app-server", "--listen", "stdio://")
	cmd.Dir = dir
	hideWindow(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return errors.New("could not start Codex CLI. Check PATH and codex login")
	}
	defer func() { cancel(); in.Close(); _ = cmd.Wait() }()
	stream := make(chan event, 128)
	go func() {
		defer close(stream)
		scanner := bufio.NewScanner(out)
		scanner.Buffer(make([]byte, 4096), 4<<20)
		for scanner.Scan() {
			var x event
			if json.Unmarshal(scanner.Bytes(), &x) != nil {
				continue
			}
			select {
			case stream <- x:
			case <-ctx.Done():
				return
			}
		}
	}()
	enc := json.NewEncoder(in)
	next := 0
	send := func(method string, params object) error {
		msg := object{"method": method, "params": params}
		if method != "initialized" {
			next++
			msg["id"] = next
		}
		return enc.Encode(msg)
	}
	err = send("initialize", object{"clientInfo": object{"name": "elden_guide", "version": "1.0.0"}, "capabilities": object{"experimentalApi": true}})
	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()
	watch := time.NewTicker(5 * time.Second)
	defer watch.Stop()
	var thread string
	connected := false
	for err == nil {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			return errors.New("voice connection timed out")
		case <-watch.C:
			m.mu.Lock()
			lost := time.Since(m.lastPoll) > 20*time.Second
			m.mu.Unlock()
			if lost {
				return errors.New("voice interface disconnected")
			}
		case err := <-pc.failures:
			if err == nil {
				return errors.New("audio device stopped")
			}
			return err
		case <-pc.connected:
			if connected {
				continue
			}
			connected = true
			timer.Stop()
			pc.audio(ctx, m.audio, m.prepareInput)
			m.mu.Lock()
			m.state.Status = "connected"
			m.mu.Unlock()
		case reply := <-results:
			err = reply()
		case text := <-m.input:
			m.message("user", text)
			m.clearSources()
			if evidence := m.lookup(ctx, lang, text); evidence != "" {
				text += "\n" + evidence
			}
			err = send("thread/realtime/appendText", object{"threadId": thread, "role": "user", "text": text})
		case x, ok := <-stream:
			if !ok {
				return errors.New("the Codex voice server disconnected")
			}
			if x.Method == "item/tool/call" && x.ID != nil && thread != "" && x.Params.ThreadID == thread {
				background(func() func() error {
					result := m.tool(ctx, tools, lang, x.Params.Tool, x.Params.Arguments)
					return func() error { return enc.Encode(object{"id": x.ID, "result": result}) }
				})
				continue
			}
			if x.Method != "" && x.ID != nil {
				return errors.New("unexpected Codex tool request")
			}
			if x.Error != nil {
				return errors.New("voice request rejected by Codex. Check the CLI version and login")
			}
			switch x.ID {
			case float64(1):
				if err = send("initialized", object{}); err != nil {
					return err
				}
				err = send("thread/start", object{
					"sandbox":                 "read-only",
					"approvalPolicy":          "never",
					"ephemeral":               true,
					"model":                   codex.DefaultModel,
					"serviceTier":             "priority",
					"developerInstructions":   melina.Developer,
					"environments":            []string{},
					"selectedCapabilityRoots": []string{},
					"dynamicTools":            tools.definitions,
					"baseInstructions":        prompts.Base,
					"config": object{
						"model_reasoning_effort": codex.ReasoningEffort,
						"features":               object{"shell_tool": false, "multi_agent": false, "apps": false},
						"mcp_servers":            object{},
						"web_search":             "disabled"},
				})
			case float64(2):
				thread = x.Result.Thread.ID
				if thread == "" {
					return errors.New("invalid Codex thread")
				}
				err = send("thread/realtime/start", object{
					"threadId":              thread,
					"outputModality":        "audio",
					"clientManagedHandoffs": false,
					"includeStartupContext": false,
					"version":               "v3",
					"transport": object{"type": "webrtc",
						"sdp": pc.LocalDescription().SDP},
					"prompt": prompts.Realtime,
				})
			}
			v := x.Params
			if v.ThreadID != thread || thread == "" {
				continue
			}
			switch x.Method {
			case "thread/realtime/sdp":
				err = pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: v.SDP})
			case "thread/realtime/error":
				return errors.New("voice session failed. Check your connection, account access and codex login")
			case "thread/realtime/closed":
				return nil
			case "thread/realtime/transcript/done":
				m.message(v.Role, v.Text)
				if v.Role == "user" {
					question := melina.SpokenLookup(v.Text)
					if question == "" {
						continue
					}
					m.clearSources()
					background(func() func() error {
						evidence := m.lookup(ctx, lang, question)
						if evidence == "" {
							return nil
						}
						return func() error {
							return send("thread/realtime/appendText", object{"threadId": thread, "role": "developer", "text": evidence})
						}
					})
				}
			}
		}
	}
	return err
}
