package voice_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/ai/voice"
	"github.com/art-83/elden-guide-desktop/src/models"
	service "github.com/art-83/elden-guide-desktop/src/services/voice"
)

func TestVoiceLifecycle(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	m := voice.New(ctx, voice.SystemAudio{}, nil)
	defer m.Stop()
	if m.State().Speaking || m.State().Status != "idle" || m.Start("xx") == nil || m.Send("test") == nil || m.Mute(true) == nil {
		t.Fatal("invalid initial state")
	}
	for _, op := range []contracts.Service{service.Start{Session: m}, service.Send{Session: m}, service.Mute{Session: m}, service.Stop{Session: m}, service.State{Session: m}} {
		if _, err := op.Execute(1); err == nil {
			t.Fatal("invalid argument accepted")
		}
		if _, err := op.Execute(true, false); err == nil {
			t.Fatal("extra argument accepted")
		}
	}
	if _, err := (service.Start{Session: m}).Execute("pt"); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline) && m.State().Status == "connecting"; {
		time.Sleep(time.Millisecond)
	}
	if s := m.State(); s.Status != "failed" || !strings.Contains(s.Error, "Codex CLI") {
		t.Fatal(s)
	}
	m.Stop()
	cancel()
	if !errors.Is(m.Start("en"), context.Canceled) {
		t.Fatal("started after shutdown")
	}
}

type recordingSession struct {
	contracts.VoiceSession
	language string
}

func (s *recordingSession) Start(language string) error {
	s.language = language
	return nil
}
func TestVoiceDefaultsToPortuguese(t *testing.T) {
	s := &recordingSession{}
	start := service.Start{Session: s}
	for _, tc := range []struct {
		args []any
		want string
	}{{nil, "pt"}, {[]any{"en"}, "en"}, {[]any{"pt"}, "pt"}} {
		if _, err := start.Execute(tc.args...); err != nil || s.language != tc.want {
			t.Fatalf("got %q, %v, want %q", s.language, err, tc.want)
		}
	}
}

func (s *recordingSession) State() models.VoiceState {
	return models.VoiceState{Status: "connected", Speaking: true, Muted: true, Messages: []models.VoiceMessage{{Text: "hello"}}, Sources: []models.Evidence{{Content: "sample"}}, Build: "test"}
}

func TestActivityPollOmitsConversation(t *testing.T) {
	op := service.State{Session: &recordingSession{}}
	value, err := op.Execute("activity")
	if err != nil {
		t.Fatal(err)
	}
	got := value.(models.VoiceState)
	if !got.Speaking || !got.Muted || got.Status != "connected" || got.Messages != nil || got.Sources != nil || got.Build != "" {
		t.Fatal(got)
	}
	full, err := op.Execute()
	if err != nil || len(full.(models.VoiceState).Messages) != 1 {
		t.Fatal(full, err)
	}
}
