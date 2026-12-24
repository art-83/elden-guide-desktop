package voice_test

import (
	"context"
	"errors"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/ai/voice"
	"github.com/art-83/elden-guide-desktop/src/models"
	service "github.com/art-83/elden-guide-desktop/src/services/voice"
)

type syntheticProvider struct {
	lang, sent     string
	style          string
	muted, stopped bool
	failure        error
}

func (p *syntheticProvider) Open(_ context.Context, options models.CallOptions) (contracts.VoiceCall, error) {
	p.lang, p.style = options.Language, options.Style
	if p.failure != nil {
		return nil, p.failure
	}
	return p, nil
}
func (p *syntheticProvider) Mute(value bool) error     { p.muted = value; return nil }
func (p *syntheticProvider) Send(message string) error { p.sent = message; return nil }
func (p *syntheticProvider) Stop()                     { p.stopped = true }
func (p *syntheticProvider) State() models.VoiceState {
	return models.VoiceState{Status: "connected", Muted: p.muted}
}

func TestInjectedVoiceProviders(t *testing.T) {
	codex, other := &syntheticProvider{}, &syntheticProvider{}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := voice.NewCalls(ctx, map[string]contracts.VoiceProvider{"codex": codex, "other": other})
	start := service.Start{Session: calls}
	for _, args := range [][]any{{"pt", "unknown"}, {"xx", "codex"}, {"pt", 1}, {"pt", "other", "bad"}, {"pt", "other", ""}, {"pt", "other", 1}, {"pt", "other", "moderate", "x"}} {
		if _, err := start.Execute(args...); err == nil {
			t.Fatal(args)
		}
	}
	if _, err := start.Execute("en", "other"); err != nil || other.lang != "en" || codex.lang != "" {
		t.Fatal("wrong provider", err)
	}
	if calls.Start("pt") == nil || calls.Mute(true) != nil || calls.Send("hi") != nil || !calls.State().Muted || other.sent != "hi" {
		t.Fatal("call routing failure")
	}
	calls.Stop()
	if !other.stopped || calls.State().Status != "idle" || calls.Mute(true) == nil || calls.Send("hello") == nil {
		t.Fatal("inactive operations")
	}
	if _, err := start.Execute(); err != nil || codex.lang != "pt" {
		t.Fatal("wrong default", err)
	}
	calls.Stop()
	if _, err := start.Execute("pt", "other", "descriptive"); err != nil || other.style != "descriptive" {
		t.Fatal("answer style lost", other.style, err)
	}
	calls.Stop()
	cancel()
	if !errors.Is(calls.Start("pt"), context.Canceled) {
		t.Fatal("started after shutdown")
	}
}

func TestUnavailableProviderNeverStartsCodex(t *testing.T) {
	codex := &syntheticProvider{}
	calls := voice.NewCalls(t.Context(), map[string]contracts.VoiceProvider{"codex": codex, "other": &syntheticProvider{failure: context.DeadlineExceeded}})
	if err := calls.StartProvider("other", models.CallOptions{Language: "pt"}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if codex.lang != "" || calls.State().Status != "idle" {
		t.Fatal("unexpected audio fallback")
	}
}

func (p *syntheticProvider) Transcript() models.LiveTranscript {
	return models.LiveTranscript{Status: "connected", Conversation: "test"}
}

func TestPassiveTranscript(t *testing.T) {
	calls := voice.NewCalls(t.Context(), map[string]contracts.VoiceProvider{"codex": &syntheticProvider{}})
	state := service.State{Session: calls}
	if calls.Transcript().Status != "idle" {
		t.Fatal("unexpected call")
	}
	if err := calls.Start("pt"); err != nil {
		t.Fatal(err)
	}
	raw, err := state.Execute("transcript")
	if err != nil || raw.(models.LiveTranscript).Provider != "codex" || raw.(models.LiveTranscript).Conversation != "test" {
		t.Fatal(raw, err)
	}
	calls.Stop()
	if calls.Transcript().Conversation != "" {
		t.Fatal("stale transcript")
	}
}

func TestCallPreparesSearchWithoutWaiting(t *testing.T) {
	calls := voice.NewCalls(t.Context(), map[string]contracts.VoiceProvider{"codex": &syntheticProvider{}})
	defer calls.Stop()
	release := make(chan struct{})
	prepared := make(chan string, 1)
	calls.Prepare = func(lang string) { <-release; prepared <- lang }
	if err := calls.Start("en"); err != nil {
		t.Fatal(err)
	}
	close(release)
	if lang := <-prepared; lang != "en" {
		t.Fatal(lang)
	}
}
