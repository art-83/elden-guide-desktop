package voice_test

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/ai/history"
	gametools "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/game"
	"github.com/art-83/elden-guide-desktop/src/core/ai/voice"
	"github.com/art-83/elden-guide-desktop/src/models"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func TestMain(m *testing.M) {
	if os.Getenv("VOICE_TEST_BINARY") == "antigravity" {
		agyArgs = strings.Join(os.Args[1:], " ")
		os.Args = []string{os.Args[0], "-test.run=^TestAgyHelper$"}
	}
	if os.Getenv("VOICE_TEST_BINARY") == "loopback" {
		os.Args = []string{os.Args[0], "-test.run=^TestVoiceHelper$"}
	}
	os.Exit(m.Run())
}

type fakeAudio struct{ received chan bool }

func (f fakeAudio) Capture(ctx context.Context, send func([]byte) error) error {
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			b := make([]byte, 1920)
			for i := 0; i < 960; i++ {
				binary.LittleEndian.PutUint16(b[2*i:], uint16(int16(12000*math.Sin(2*math.Pi*6500*float64(i)/48000))))
			}
			if err := send(b); err != nil {
				return err
			}
		}
	}
}
func tonePresent(b []byte) bool {
	var re, im float64
	for i := 0; i < len(b)/2; i++ {
		angle := 2 * math.Pi * 6500 * float64(i) / 48000
		v := float64(int16(binary.LittleEndian.Uint16(b[2*i:])))
		re += v * math.Cos(angle)
		im += v * math.Sin(angle)
	}
	return len(b) == 1920 && math.Hypot(re, im) > 960*500
}
func (f fakeAudio) Play(ctx context.Context, frames <-chan []byte) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case b := <-frames:
			select {
			case f.received <- tonePresent(b):
			case <-ctx.Done():
				return nil
			}
		}
	}
}
func (f fakeAudio) Search(_ context.Context, q models.WikiQuery) (models.WikiResults, error) {
	return models.WikiResults{Build: "mock", Hits: []models.Evidence{{Section: "p1-s1", Language: q.Language, Content: "Test cave"}}}, nil
}
func TestVoiceLoopback(t *testing.T) {
	dir := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("VOICE_TEST_BINARY", "loopback")
	t.Setenv("PATH", dir)
	binary := "codex"
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	data, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, binary), data, 0700); err != nil {
		t.Fatal(err)
	}
	f := fakeAudio{make(chan bool, 10)}
	server := sdk.NewServer(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	var reads, active atomic.Int32
	both := make(chan struct{})
	sdk.AddTool(server, &sdk.Tool{Name: "character_state", Description: "Read level", Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true}}, func(context.Context, *sdk.CallToolRequest, struct{}) (*sdk.CallToolResult, map[string]int, error) {
		active.Add(1)
		defer active.Add(-1)
		// The second and third reads finish only if they overlap.
		switch reads.Add(1) {
		case 2:
			select {
			case <-both:
			case <-time.After(3 * time.Second):
				return nil, nil, errors.New("reads ran one at a time")
			}
		case 3:
			close(both)
		}
		return nil, map[string]int{"level": 42}, nil
	})
	sdk.AddTool(server, &sdk.Tool{Name: "open_game", Description: "Open"}, func(context.Context, *sdk.CallToolRequest, struct{}) (*sdk.CallToolResult, map[string]bool, error) {
		alone := active.Add(1) == 1
		defer active.Add(-1)
		time.Sleep(50 * time.Millisecond)
		return nil, map[string]bool{"alone": alone && active.Load() == 1}, nil
	})
	gametools.RegisterScreenshot(server, f)
	sdk.AddTool(server, &sdk.Tool{Name: "unlisted_tool", Description: "Unavailable to Melina"}, func(context.Context, *sdk.CallToolRequest, struct{}) (*sdk.CallToolResult, map[string]int, error) {
		return nil, map[string]int{"secret": 1}, nil
	})
	db, err := history.Open(filepath.Join(t.TempDir(), "history.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	m := voice.NewCalls(t.Context(), map[string]contracts.VoiceProvider{"codex": voice.CodexProvider{History: db, Audio: f, Index: f, Tools: server}})
	defer m.Stop()
	if err = m.StartProvider("codex", models.CallOptions{Language: "pt", Style: "descriptive"}); err != nil {
		t.Fatal(err)
	}
	if m.Start("pt") == nil {
		t.Fatal("duplicate start")
	}
	wait := func(want bool) {
		t.Helper()
		timer := time.NewTimer(15 * time.Second)
		defer timer.Stop()
		for {
			select {
			case got := <-f.received:
				if got == want {
					return
				}
			case <-timer.C:
				t.Fatalf("no audio, state %+v", m.State())
			}
		}
	}
	wait(true)
	if s := m.State(); s.InputLevel <= 0 || s.OutputLevel <= 0 || s.InputLevel > 1 || s.OutputLevel > 1 {
		t.Fatal("invalid audio levels", s)
	}
	if !m.State().Speaking {
		t.Fatal("remote audio should activate speech")
	}
	if err = m.Mute(true); err != nil {
		t.Fatal(err)
	}
	wait(false)
	for deadline := time.Now().Add(3 * time.Second); m.State().Speaking; {
		if time.Now().After(deadline) {
			t.Fatal("silence should clear speech")
		}
		wait(false)
	}
	if s := m.State(); s.InputLevel != 0 || s.OutputLevel != 0 {
		t.Fatal("muted loopback should be silent", s)
	}
	if err = m.Mute(false); err != nil {
		t.Fatal(err)
	}
	wait(true)
	if s := m.State(); s.InputLevel <= 0 || s.OutputLevel <= 0 || s.InputLevel > 1 || s.OutputLevel > 1 {
		t.Fatal("invalid audio levels", s)
	}
	if !m.State().Speaking {
		t.Fatal("remote audio should activate speech")
	}
	if err = m.Send("Where is the cave?"); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline) && len(m.State().Messages) < 2; {
		time.Sleep(10 * time.Millisecond)
	}
	s := m.State()
	if len(s.Messages) != 2 || s.Messages[1].Text != "Test response" || len(s.Sources) != 1 {
		t.Fatal(s)
	}
	s.Messages[0].Text = "tampered"
	if m.State().Messages[0].Text == "tampered" {
		t.Fatal("shared snapshot")
	}
	m.Stop()
	saved, err := db.List()
	if err != nil || len(saved) != 1 {
		t.Fatal(saved, err)
	}
	lines, err := db.Read(saved[0].ID)
	if err != nil || len(lines) != 2 || lines[1].Text != "Test response" {
		t.Fatal(lines, err)
	}
	var times [3]time.Time
	for i, value := range []string{lines[0].Started, lines[0].At, lines[1].At} {
		if times[i], err = time.Parse(time.RFC3339Nano, value); err != nil {
			t.Fatal(err)
		}
	}
	if !times[1].After(times[0]) || times[2].Before(times[1]) {
		t.Fatal("messages without their own time", times)
	}
	if m.State().Status != "idle" {
		t.Fatal(m.State())
	}
}

func TestVoiceHelper(t *testing.T) {
	if os.Getenv("VOICE_TEST_BINARY") != "loopback" {
		t.Skip("subprocess only")
	}
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus, ClockRate: 48000, Channels: 2}, "audio", "mock")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pc.AddTrack(track); err != nil {
		t.Fatal(err)
	}
	pc.OnTrack(func(remote *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		for {
			pkt, _, err := remote.ReadRTP()
			if err != nil {
				return
			}
			if track.WriteSample(media.Sample{Data: pkt.Payload, Duration: 20 * time.Millisecond}) != nil {
				return
			}
		}
	})
	enc := json.NewEncoder(os.Stdout)
	in := bufio.NewScanner(os.Stdin)
	type obj = map[string]any
	for in.Scan() {
		var msg struct {
			ID     int
			Method string
			Params struct {
				Model                 string
				ServiceTier           string
				DynamicTools          []struct{ Name, Description, Type string }
				BaseInstructions      string
				Prompt                string
				DeveloperInstructions string
				Config                map[string]any
				Transport             struct{ SDP string }
				Text                  string
			}
		}
		if err = json.Unmarshal(in.Bytes(), &msg); err != nil {
			t.Fatal(err)
		}
		switch msg.Method {
		case "initialize":
			enc.Encode(obj{"id": msg.ID, "result": obj{}})
		case "thread/start":
			if msg.Params.ServiceTier != "priority" {
				t.Fatal("missing Fast service tier")
			}
			for _, tool := range msg.Params.DynamicTools {
				if tool.Type != "function" {
					t.Fatalf("expected canonical function format for %q, got %q", tool.Name, tool.Type)
				}
				if tool.Name == "game_screenshot" && !strings.Contains(tool.Description, "image(await tools.game_screenshot({}))") {
					t.Fatal("scripts are not told how to show the screenshot")
				}
			}
			if !strings.Contains(msg.Params.DeveloperInstructions, "MCP") || len(msg.Params.DynamicTools) != 4 || !strings.Contains(msg.Params.BaseInstructions, "character_state") {
				t.Fatal("missing MCP context")
			}
			if !strings.Contains(msg.Params.BaseInstructions, "four to seven sentences") {
				t.Fatal("answer style not applied")
			}
			if msg.Params.Config["model_reasoning_effort"] != "medium" {
				t.Fatal("unexpected reasoning effort")
			}
			if features, _ := msg.Params.Config["features"].(obj); features["apps"] != false {
				t.Fatal("connectors slow down every step", msg.Params.Config)
			}
			if msg.Params.Model != "gpt-6.3-astra" {
				t.Fatalf("unexpected backing model %q", msg.Params.Model)
			}
			enc.Encode(obj{"id": msg.ID, "result": obj{"thread": obj{"id": "test"}}})
		case "thread/realtime/start":
			if !strings.Contains(msg.Params.Prompt, "game_screenshot") || !strings.Contains(msg.Params.Prompt, "wiki_search") || strings.Contains(msg.Params.Prompt, "remove_beacon") {
				t.Fatal("wrong realtime tool selection")
			}
			enc.Encode(obj{"id": 122, "method": "item/tool/call", "params": obj{"threadId": "test", "tool": "unlisted_tool", "arguments": obj{}}})
			if !in.Scan() || !strings.Contains(in.Text(), "Unavailable tool") {
				t.Fatal("unlisted tool accepted")
			}
			enc.Encode(obj{"id": 123, "method": "item/tool/call", "params": obj{"threadId": "test", "tool": "character_state", "arguments": obj{}}})
			if !in.Scan() || !strings.Contains(in.Text(), "42") {
				t.Fatal("missing MCP result")
			}
			for id := 125; id <= 126; id++ {
				enc.Encode(obj{"id": id, "method": "item/tool/call", "params": obj{"threadId": "test", "tool": "character_state", "arguments": obj{}}})
			}
			for range 2 {
				if !in.Scan() || !strings.Contains(in.Text(), "42") {
					t.Fatal("parallel reads failed", in.Text())
				}
			}
			for id, tool := range []string{"open_game", "open_game", "character_state"} {
				enc.Encode(obj{"id": 130 + id, "method": "item/tool/call", "params": obj{"threadId": "test", "tool": tool, "arguments": obj{}}})
			}
			for range 3 {
				if !in.Scan() || strings.Contains(in.Text(), "false") {
					t.Fatal("an action overlapped another call", in.Text())
				}
			}
			enc.Encode(obj{"id": 124, "method": "item/tool/call", "params": obj{"threadId": "test", "tool": "game_screenshot", "arguments": obj{}}})
			if !in.Scan() || !strings.Contains(in.Text(), "inputImage") || !strings.Contains(in.Text(), "data:image/jpeg;base64,/9j/") {
				t.Fatal("missing inline game screenshot")
			}
			if err = pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: msg.Params.Transport.SDP}); err != nil {
				t.Fatal(err)
			}
			answer, err := pc.CreateAnswer(nil)
			if err != nil {
				t.Fatal(err)
			}
			ready := webrtc.GatheringCompletePromise(pc)
			if err = pc.SetLocalDescription(answer); err != nil {
				t.Fatal(err)
			}
			<-ready
			enc.Encode(obj{"method": "thread/realtime/sdp", "params": obj{"threadId": "test", "sdp": pc.LocalDescription().SDP}})
		case "thread/realtime/appendText":
			if !strings.Contains(msg.Params.Text, "Test cave") {
				t.Fatal("missing context")
			}
			enc.Encode(obj{"method": "thread/realtime/transcript/done", "params": obj{"threadId": "test", "role": "assistant", "text": "Test response"}})
		}
	}
}

func (fakeAudio) CaptureGame(context.Context) (models.GameFrame, error) {
	return models.GameFrame{Width: 1, Height: 1, Pixels: []byte{32, 64, 128, 255}}, nil
}
