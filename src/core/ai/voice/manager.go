package voice

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type Manager struct {
	recording               *recording
	style                   string
	tools                   *sdk.Server
	parent                  context.Context
	audio                   contracts.VoiceAudio
	index                   contracts.WikiSearch
	mu                      sync.Mutex
	cancel                  context.CancelFunc
	done                    chan struct{}
	input                   chan string
	state                   models.VoiceState
	lastPoll                time.Time
	speakingUntil           time.Time
	inputLevel, outputLevel audioLevel
}

func New(ctx context.Context, a contracts.VoiceAudio, index contracts.WikiSearch) *Manager {
	return &Manager{parent: ctx, audio: a, index: index, state: models.VoiceState{Status: "idle"}}
}

func (m *Manager) Start(language string) error {
	return m.start(language, m.run)
}
func (m *Manager) start(language string, run func(context.Context, string) error) error {
	if language != "pt" && language != "en" {
		return errors.New("invalid voice language")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cancel != nil {
		return errors.New("voice session already active")
	}
	if err := m.parent.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(m.parent)
	m.cancel = cancel
	m.done = make(chan struct{})
	m.input = make(chan string, 1)
	m.lastPoll = time.Now()
	m.state = models.VoiceState{Status: "connecting"}
	m.speakingUntil = time.Time{}
	m.inputLevel, m.outputLevel = audioLevel{}, audioLevel{}
	go func() {
		err := run(ctx, language)
		m.recording.finish()
		m.mu.Lock()
		defer m.mu.Unlock()
		m.state.Status = "idle"
		m.state.TrustRequest = ""
		if err != nil && ctx.Err() == nil {
			m.state.Status = "failed"
			m.state.Error = err.Error()
		}
		cancel()
		m.cancel = nil
		close(m.done)
	}()
	return nil
}

func (m *Manager) Stop() {
	m.mu.Lock()
	cancel, done := m.cancel, m.done
	m.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

func (m *Manager) Mute(value bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cancel == nil {
		return errors.New("voice session inactive")
	}
	m.state.Muted = value
	if value {
		m.inputLevel = audioLevel{}
	}
	return nil
}

func (m *Manager) Send(text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 512 {
		return errors.New("invalid voice message")
	}
	if m.state.Status != "connected" {
		return errors.New("voice session inactive")
	}
	select {
	case m.input <- text:
		return nil
	default:
		return errors.New("voice input busy")
	}
}
func (m *Manager) State() models.VoiceState {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastPoll = time.Now()
	s := m.state
	s.Speaking = s.Status == "connected" && m.lastPoll.Before(m.speakingUntil)
	if s.Status == "connected" {
		s.InputLevel = m.inputLevel.read(m.lastPoll)
		s.OutputLevel = m.outputLevel.read(m.lastPoll)
	}
	s.Messages = slices.Clone(s.Messages)
	s.Sources = slices.Clone(s.Sources)
	return s
}
func (m *Manager) message(role, text string) { m.messageAt(role, text, time.Now()) }

func (m *Manager) messageAt(role, text string, at time.Time) {
	text = strings.TrimSpace(text)
	if text == "" || role != "user" && role != "assistant" {
		return
	}
	line := models.VoiceMessage{Role: role, Text: text}
	if !at.IsZero() {
		line.At = at.UTC().Format(time.RFC3339Nano)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.recording != nil {
		m.recording.lines = append(m.recording.lines, line)
	}
	list := m.state.Messages
	if len(list) >= 60 {
		list = list[len(list)-59:]
	}
	m.state.Messages = append(list, line)
}

func NewWithTools(ctx context.Context, a contracts.VoiceAudio, index contracts.WikiSearch, server *sdk.Server) *Manager {
	m := New(ctx, a, index)
	m.tools = server
	return m
}

type audioLevel struct {
	level float64
	at    time.Time
}

func (a audioLevel) read(now time.Time) float64 {
	return max(0, a.level-now.Sub(a.at).Seconds()*5)
}

func (a *audioLevel) update(energy int64, samples int, now time.Time) {
	if samples == 0 {
		return
	}
	// Map -60 to 0 dBFS onto the visible meter range.
	level := 1 + math.Log10(float64(energy)/float64(samples)/(32768*32768))/6
	a.level = max(a.read(now), level)
	a.at = now
}

// Transcript observes the call without renewing the voice window heartbeat.
func (m *Manager) Transcript() models.LiveTranscript {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := models.LiveTranscript{Status: m.state.Status}
	if m.recording != nil {
		result.Conversation = m.recording.id
	}
	if m.state.Status == "connected" {
		result.Messages = slices.Clone(m.state.Messages)
	}
	return result
}
