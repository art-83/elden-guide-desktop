package voice

import (
	"context"
	"encoding/binary"
	"errors"
	"sync"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/pion/opus"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

const (
	sampleRate    = 48000
	frameBytes    = sampleRate * 2 / 50
	frameDuration = 20 * time.Millisecond
)

type peer struct {
	encoder *opus.Encoder
	*webrtc.PeerConnection
	workers   sync.WaitGroup
	track     *webrtc.TrackLocalStaticSample
	speaker   chan []byte
	connected chan struct{}
	failures  chan error
}

func (p *peer) fail(err error) {
	select {
	case p.failures <- err:
	default:
	}
}

func (m *Manager) newPeer(ctx context.Context) (*peer, error) {
	conn, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return nil, err
	}
	p := &peer{PeerConnection: conn, speaker: make(chan []byte, 30), connected: make(chan struct{}, 1), failures: make(chan error, 1)}
	ok := false
	defer func() {
		if !ok {
			conn.Close()
		}
	}()
	p.encoder, err = opus.NewEncoder(opus.WithBitrate(64000), opus.WithBandwidth(opus.BandwidthFullband))
	if err != nil {
		return nil, err
	}
	p.track, err = webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus, ClockRate: sampleRate, Channels: 2}, "audio", "elden")
	if err != nil {
		return nil, err
	}
	sender, err := conn.AddTrack(p.track)
	if err != nil {
		return nil, err
	}
	for _, codec := range sender.GetParameters().Codecs {
		if codec.MimeType == webrtc.MimeTypeOpus {
			if err = conn.GetTransceivers()[0].SetCodecPreferences([]webrtc.RTPCodecParameters{codec}); err != nil {
				return nil, err
			}
			break
		}
	}
	go func() {
		for {
			if _, _, err := sender.ReadRTCP(); err != nil {
				return
			}
		}
	}()
	conn.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		switch state {
		case webrtc.PeerConnectionStateConnected:
			select {
			case p.connected <- struct{}{}:
			default:
			}
		case webrtc.PeerConnectionStateDisconnected, webrtc.PeerConnectionStateFailed:
			p.fail(errors.New("voice connection lost"))
		}
	})
	conn.OnTrack(func(t *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		if t.Codec().MimeType != webrtc.MimeTypeOpus {
			p.fail(errors.New("unsupported voice codec"))
			return
		}
		decoder, err := opus.NewDecoderWithOutput(sampleRate, 1)
		if err != nil {
			p.fail(err)
			return
		}
		samples := make([]int16, sampleRate*120/1000)
		for {
			packet, _, err := t.ReadRTP()
			if err != nil {
				return
			}
			n, err := decoder.DecodeToInt16(packet.Payload, samples)
			if err != nil {
				p.fail(errors.New("could not decode Opus voice audio"))
				return
			}
			pcm := make([]byte, n*2)
			var energy int64
			for i, v := range samples[:n] {
				energy += int64(v) * int64(v)
				binary.LittleEndian.PutUint16(pcm[2*i:], uint16(v))
			}
			select {
			case p.speaker <- pcm:
				m.mu.Lock()
				if ctx.Err() == nil {
					now := time.Now()
					m.outputLevel.update(energy, n, now)
					if energy > int64(n)*200*200 {
						m.speakingUntil = now.Add(250 * time.Millisecond)
					}
				}
				m.mu.Unlock()
			case <-ctx.Done():
				return
			default:
			}
		}
	})
	_, err = conn.CreateDataChannel("oai-events", nil)
	if err != nil {
		return nil, err
	}

	offer, err := conn.CreateOffer(nil)
	if err != nil {
		return nil, err
	}
	if err = conn.SetLocalDescription(offer); err != nil {
		return nil, err
	}
	ok = true
	return p, nil
}

func (p *peer) audio(ctx context.Context, a contracts.VoiceAudio, prepare func([]byte)) {
	p.workers.Go(func() { p.fail(a.Play(ctx, p.speaker)) })
	p.workers.Go(func() {
		var frame [frameBytes]byte
		var packet [1275]byte
		used := 0
		p.fail(a.Capture(ctx, func(pcm []byte) error {
			for len(pcm) > 0 {
				n := copy(frame[used:], pcm)
				used += n
				pcm = pcm[n:]
				prepare(frame[:used])
				if used < frameBytes {
					continue
				}
				used = 0
				size, err := p.encoder.Encode(frame[:], packet[:])
				if err != nil {
					return err
				}
				if err = p.track.WriteSample(media.Sample{Data: packet[:size], Duration: frameDuration}); err != nil {
					return err
				}
			}
			return nil
		}))
	})
}

func (m *Manager) prepareInput(frame []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.Muted {
		clear(frame)
		return
	}
	if len(frame) != frameBytes {
		return
	}
	var energy int64
	for i := 0; i < len(frame); i += 2 {
		sample := int64(int16(binary.LittleEndian.Uint16(frame[i:])))
		energy += sample * sample
	}
	m.inputLevel.update(energy, len(frame)/2, time.Now())
}
