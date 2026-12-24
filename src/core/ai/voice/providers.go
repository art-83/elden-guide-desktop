package voice

import (
	"context"
	"errors"
	"maps"
	"sync"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/ai/melina"
	"github.com/art-83/elden-guide-desktop/src/models"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type CodexProvider struct {
	History contracts.Conversations
	Audio   contracts.VoiceAudio
	Index   contracts.WikiSearch
	Tools   *sdk.Server
}

func (p CodexProvider) Open(ctx context.Context, options models.CallOptions) (contracts.VoiceCall, error) {
	session := NewWithTools(ctx, p.Audio, p.Index, p.Tools)
	session.recording = newRecording(p.History, "codex")
	session.style = options.Style
	if err := session.Start(options.Language); err != nil {
		return nil, err
	}
	return session, nil
}

type Calls struct {
	// Prepare loads what a call will need while it connects.
	Prepare   func(language string)
	ctx       context.Context
	providers map[string]contracts.VoiceProvider
	mu        sync.Mutex
	call      contracts.VoiceCall
	provider  string
}

func NewCalls(ctx context.Context, providers map[string]contracts.VoiceProvider) *Calls {
	return &Calls{ctx: ctx, providers: maps.Clone(providers)}
}
func (c *Calls) Start(lang string) error {
	return c.StartProvider("codex", models.CallOptions{Language: lang})
}
func (c *Calls) StartProvider(name string, options models.CallOptions) error {
	if options.Language != "pt" && options.Language != "en" {
		return errors.New("invalid voice language")
	}
	if options.Style != "" && !melina.ValidStyle(options.Style) {
		return errors.New("invalid answer style")
	}
	p := c.providers[name]
	if p == nil {
		return errors.New("unknown voice provider")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.ctx.Err(); err != nil {
		return err
	}
	if c.call != nil {
		switch c.call.State().Status {
		case "idle", "failed":
			c.call.Stop()
		default:
			return errors.New("voice session already active")
		}
	}
	if c.Prepare != nil {
		go c.Prepare(options.Language)
	}
	call, err := p.Open(c.ctx, options)
	if err != nil {
		return err
	}
	c.call = call
	c.provider = name
	return nil
}
func (c *Calls) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.call != nil {
		c.call.Stop()
		c.call = nil
	}
}
func (c *Calls) State() models.VoiceState {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.call == nil {
		return models.VoiceState{Status: "idle"}
	}
	return c.call.State()
}
func (c *Calls) Mute(value bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.call == nil {
		return errors.New("voice session inactive")
	}
	return c.call.Mute(value)
}
func (c *Calls) Send(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.call == nil {
		return errors.New("voice session inactive")
	}
	return c.call.Send(text)
}

func (c *Calls) ConfirmWorkspace(request string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	call, ok := c.call.(contracts.VoiceWorkspace)
	if !ok {
		return errors.New("no workspace confirmation pending")
	}
	return call.ConfirmWorkspace(request)
}

func (c *Calls) Transcript() models.LiveTranscript {
	c.mu.Lock()
	defer c.mu.Unlock()
	if reader, ok := c.call.(contracts.TranscriptReader); ok {
		result := reader.Transcript()
		result.Provider = c.provider
		return result
	}
	return models.LiveTranscript{Status: "idle"}
}
