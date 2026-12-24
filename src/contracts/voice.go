package contracts

import (
	"context"

	"github.com/art-83/elden-guide-desktop/src/models"
)

type VoiceAudio interface {
	Capture(context.Context, func([]byte) error) error
	Play(context.Context, <-chan []byte) error
}

type VoiceSession interface {
	VoiceCall
	Start(string) error
}

type VoiceProvider interface {
	Open(context.Context, models.CallOptions) (VoiceCall, error)
}

type VoiceWorkspace interface {
	ConfirmWorkspace(string) error
}

type VoiceSelector interface {
	StartProvider(string, models.CallOptions) error
}

type VoiceCall interface {
	Stop()
	Mute(bool) error
	Send(string) error
	State() models.VoiceState
}

type TranscriptReader interface {
	Transcript() models.LiveTranscript
}
