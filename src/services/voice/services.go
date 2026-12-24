package voice

import (
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type Start struct{ Session contracts.VoiceSession }
type Stop struct{ Session contracts.VoiceSession }
type Mute struct{ Session contracts.VoiceSession }
type Send struct{ Session contracts.VoiceSession }
type State struct{ Session contracts.VoiceSession }

func apply[T any](args []any, fn func(T) error) (any, error) {
	if len(args) != 1 {
		return nil, errors.New("expected one voice argument")
	}
	value, ok := args[0].(T)
	if !ok {
		return nil, errors.New("invalid voice argument")
	}
	return nil, fn(value)
}
func (s Start) Execute(args ...any) (any, error) {
	if len(args) == 2 || len(args) == 3 {
		lang, ok := args[0].(string)
		provider, valid := args[1].(string)
		style := ""
		if len(args) == 3 {
			var named bool
			if style, named = args[2].(string); !named || style == "" {
				return nil, errors.New("invalid answer style")
			}
		}
		selector, selectable := s.Session.(contracts.VoiceSelector)
		if !ok || !valid || !selectable {
			return nil, errors.New("invalid voice provider arguments")
		}
		return nil, selector.StartProvider(provider, models.CallOptions{Language: lang, Style: style})
	}
	if len(args) == 0 {
		return nil, s.Session.Start("pt")
	}
	return apply(args, s.Session.Start)
}
func (s Mute) Execute(args ...any) (any, error) { return apply(args, s.Session.Mute) }
func (s Send) Execute(args ...any) (any, error) { return apply(args, s.Session.Send) }
func (s Stop) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("voice.stop takes no arguments")
	}
	s.Session.Stop()
	return nil, nil
}
func (s State) Execute(args ...any) (any, error) {
	if len(args) == 1 && args[0] == "transcript" {
		if reader, ok := s.Session.(contracts.TranscriptReader); ok {
			return reader.Transcript(), nil
		}
	}
	if len(args) == 1 && args[0] == "activity" {
		state := s.Session.State()
		state.Messages = nil
		state.Sources = nil
		state.Build = ""
		return state, nil
	}
	if len(args) != 0 {
		return nil, errors.New("expected no argument or activity")
	}
	return s.Session.State(), nil
}

type OpenWindow struct{ Open func() error }

func (s OpenWindow) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("voice.open takes no arguments")
	}
	return nil, s.Open()
}

type ConfirmWorkspace struct{ Session contracts.VoiceWorkspace }

func (s ConfirmWorkspace) Execute(args ...any) (any, error) {
	return apply(args, s.Session.ConfirmWorkspace)
}
