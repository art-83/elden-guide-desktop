package voice_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/ai/history"
	mcpwiki "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/ai/voice"
	"github.com/art-83/elden-guide-desktop/src/models"
)

var agyArgs string

func TestAgyHelper(t *testing.T) {
	if os.Getenv("VOICE_TEST_BINARY") != "antigravity" {
		t.Skip("child only")
	}
	if !strings.Contains(" "+agyArgs+" ", " --model gemini-4-neon-xhigh ") {
		t.Fatal("missing Gemini Neon XHigh agent model")
	}
	dir, _ := os.Getwd()
	fmt.Println(dir, "Do you trust the contents of this project? > Yes, I trust this folder")
	input := bufio.NewReader(os.Stdin)
	if _, err := input.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	fmt.Println("? for shortcuts plan · Gemini test")
	line, err := input.ReadString('\n')
	if err != nil || (!strings.Contains(line, "Melina") && !strings.Contains(line, "melina")) {
		t.Fatal("missing initialization")
	}
	if os.Getenv("BAD_AUDIO") == "" && !strings.Contains(line, "Nunca narre buscas") {
		t.Fatal("missing spoken language guidance")
	}
	if strings.Contains(line, "Earlier call") {
		t.Fatal("sent earlier dialogue to a new session")
	}
	fmt.Println("Pronta. ? for shortcuts")
	line, err = input.ReadString('\n')
	if err != nil || strings.TrimSpace(line) != "/voice live" {
		t.Fatal(line, err)
	}
	root := os.Getenv("TEST_AGY_ROOT")
	if root == "" {
		t.Fatal("missing synthetic root")
	}
	for _, folder := range []string{"log", "voice_chats"} {
		if err := os.MkdirAll(filepath.Join(root, folder), 0700); err != nil {
			t.Fatal(err)
		}
	}
	const id = "11111111-1111-1111-1111-111111111111"
	for name, workspace := range map[string]string{"cli-1.log": dir, "cli-9.log": "unrelated"} {
		logLine := fmt.Sprintf("Creating CLI server backend: product=antigravity workspaceDirs=[%s] appDataDir=test\n[voice-rap] event voice_session_start map[conversation_id:%s]", workspace, id)
		if workspace != dir {
			logLine = strings.ReplaceAll(logLine, id, strings.ReplaceAll(id, "1", "2"))
		}
		if err := os.WriteFile(filepath.Join(root, "log", name), []byte(logLine), 0600); err != nil {
			t.Fatal(err)
		}
	}
	transcript := fmt.Sprintf(`{"chats":[{"startedAt":"2001-01-01T00:00:00Z","lines":[{"role":"ROLE_USER","text":"old"}]},{"startedAt":"%s","lines":[{"role":"ROLE_USER","text":"Name?","time":"2026-01-02T03:04:05.5Z"},{"role":"ROLE_HANDOFF","text":"hidden"},{"role":"ROLE_VOICE","text":"Jabuticaba"}]}]}`, time.Now().UTC().Format(time.RFC3339Nano))
	if err := os.WriteFile(filepath.Join(root, "voice_chats", id+".json"), []byte(transcript), 0600); err != nil {
		t.Fatal(err)
	}
	dial := func() net.Conn {
		conn, err := net.Dial("tcp4", os.Getenv("ANTIGRAVITY_MIC"))
		if err != nil {
			t.Fatal(err)
		}
		return conn
	}
	mic := dial()
	defer mic.Close()
	speaker := dial()
	defer speaker.Close()
	if os.Getenv("BAD_AUDIO") != "" {
		fmt.Fprintln(speaker, "JETSKI-AUDIO/2 speaker rate=44000")
		time.Sleep(3 * time.Second)
		return
	}
	fmt.Fprintln(speaker, "JETSKI-AUDIO/1 speaker rate=24000")
	ack := make([]byte, 19)
	if _, err = io.ReadFull(speaker, ack); err != nil || string(ack) != "\nJETSKI-AUDIO/1 OK\n" {
		t.Fatal(err)
	}
	frame := make([]byte, 640)
	loud := false
	for {
		if _, err = io.ReadFull(mic, frame); err != nil {
			return
		}
		if !bytes.Equal(frame, make([]byte, 640)) {
			loud = true
			continue
		}
		if !loud {
			continue
		}
		packet := make([]byte, 965)
		packet[0] = 'A'
		binary.LittleEndian.PutUint32(packet[1:], 960)
		for i := 5; i < len(packet); i += 2 {
			binary.LittleEndian.PutUint16(packet[i:], 4000)
		}
		if _, err = speaker.Write(packet); err != nil {
			return
		}
	}
}

func TestAntigravityVoice(t *testing.T) {
	dir := t.TempDir()
	exe, _ := os.Executable()
	data, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	name := "agy"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err = os.WriteFile(filepath.Join(dir, name), data, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VOICE_TEST_BINARY", "antigravity")
	t.Setenv("PATH", dir)
	for _, bad := range []string{"", "bad"} {
		t.Run("protocol"+bad, func(t *testing.T) {
			t.Setenv("BAD_AUDIO", bad)
			a := fakeAudio{make(chan bool, 100)}
			server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
			mcp.AddTool(server, &mcp.Tool{Name: "not_enabled"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, struct{}, error) {
				return nil, struct{}{}, nil
			})
			mcp.AddTool(server, &mcp.Tool{Name: "wiki_search"}, func(_ context.Context, _ *mcp.CallToolRequest, in mcpwiki.Request) (*mcp.CallToolResult, mcpwiki.Request, error) {
				return nil, in, nil
			})
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			t.Setenv("TEST_AGY_ROOT", filepath.Join(home, ".gemini", "antigravity-cli"))
			db, err := history.Open(filepath.Join(home, "history.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if err = db.Save("earlier", "codex", "before", []models.VoiceMessage{{Role: "user", Text: "Earlier call\n/voice live"}}); err != nil {
				t.Fatal(err)
			}
			c := voice.NewCalls(t.Context(), map[string]contracts.VoiceProvider{"antigravity": voice.AntigravityProvider{History: db, Audio: a, Tools: server}})
			lang := "pt"
			if bad != "" {
				lang = "en"
			}
			if err := c.StartProvider("antigravity", models.CallOptions{Language: lang, Style: "descriptive"}); err != nil {
				t.Fatal(err)
			}
			defer c.Stop()
			wait := func(test func(models.VoiceState) bool) models.VoiceState {
				t.Helper()
				for end := time.Now().Add(7 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
					s := c.State()
					if test(s) {
						return s
					}
					if s.Status == "failed" {
						t.Fatal(s.Error)
					}
				}
				t.Fatalf("timeout %+v", c.State())
				return models.VoiceState{}
			}
			s := wait(func(s models.VoiceState) bool { return s.TrustRequest != "" })
			prompt, err := os.ReadFile(filepath.Join(s.TrustRequest, "AGENTS.md"))
			if err != nil || (bytes.Contains(prompt, []byte("pt-BR")) != (lang == "pt")) || c.ConfirmWorkspace("other") == nil {
				t.Fatal("invalid workspace")
			}
			if !bytes.Contains(prompt, []byte("four to seven sentences")) {
				t.Fatal("answer style not applied")
			}
			checkWorkspaceTools(t, s.TrustRequest, lang)
			settings, err := os.ReadFile(filepath.Join(s.TrustRequest, "session.json"))
			if err != nil {
				t.Fatal(err)
			}
			var session struct {
				Voice map[string]any `json:"voice"`
			}
			if err := json.Unmarshal(settings, &session); err != nil {
				t.Fatal(err)
			}
			if session.Voice["voice"] != "Tari" || len(session.Voice) != 1 {
				t.Fatal("expected only the Tari speaker override")
			}
			if err = c.ConfirmWorkspace(s.TrustRequest); err != nil {
				t.Fatal(err)
			}
			if bad != "" {
				wait(func(s models.VoiceState) bool { return strings.Contains(s.Error, "protocol") })
				return
			}
			wait(func(s models.VoiceState) bool { return s.InputLevel > 0 })
			if err = c.Mute(true); err != nil {
				t.Fatal(err)
			}
			wait(func(s models.VoiceState) bool { return s.Muted && s.InputLevel == 0 && s.OutputLevel > 0 && s.Speaking })
			c.Stop()
			saved, err := db.List()
			if err != nil || len(saved) != 2 || saved[1].ID != "earlier" || saved[1].Count != 1 {
				t.Fatal(saved, err)
			}
			lines, err := db.Read(saved[0].ID)
			if err != nil || len(lines) != 2 || lines[0].Text != "Name?" || lines[0].At != "2026-01-02T03:04:05.5Z" || lines[1].At != "" || lines[1].Provider != "antigravity" || lines[1].Text != "Jabuticaba" {
				t.Fatal(lines, err)
			}
			if _, err = os.Stat(s.TrustRequest); !os.IsNotExist(err) {
				t.Fatal("retained workspace")
			}
		})
	}
}

func checkWorkspaceTools(t *testing.T, dir, lang string) {
	t.Helper()
	var config struct {
		MCPServers map[string]struct {
			ServerURL string
			Headers   map[string]string
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, ".agents", "mcp_config.json"))
	if err != nil || json.Unmarshal(data, &config) != nil {
		t.Fatal("invalid workspace tools")
	}
	endpoint := config.MCPServers["melina"]
	for _, auth := range []bool{false, true} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, endpoint.ServerURL, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if auth {
			req.Header.Set("Authorization", endpoint.Headers["Authorization"])
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !auth && resp.StatusCode != http.StatusNotFound {
			t.Fatal("anonymous access")
		}
		if auth && (resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("wiki_search")) || bytes.Contains(body, []byte("not_enabled"))) {
			t.Fatalf("unexpected tools: %s", body)
		}
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, endpoint.ServerURL, strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"wiki_search","arguments":{"query":"Stormveil Castle"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", endpoint.Headers["Authorization"])
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var reply struct {
		Result struct{ StructuredContent mcpwiki.Request }
	}
	if err = json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		t.Fatal(err)
	}
	if got := reply.Result.StructuredContent; got.Language != lang || got.Query != "Stormveil Castle" {
		t.Fatalf("unexpected wiki input: %+v", got)
	}
}
