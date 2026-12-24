package voice

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

// Observed on agy 1.6.1. Fail closed if a newer speaker handshake is incompatible.
const speakerHello = "JETSKI-AUDIO/1 speaker rate=24000\n"

func (c *gravityCall) bridge(ctx context.Context, l net.Listener, pid int, ready chan<- struct{}) error {
	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer workers.Wait()
	defer l.Close()
	defer cancel()
	connections := make(chan net.Conn)
	workers.Go(func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				close(connections)
				return
			}
			if !ownsAudioSocket(conn, pid) {
				conn.Close()
				continue
			}
			select {
			case connections <- conn:
			case <-ctx.Done():
				conn.Close()
				return
			}
		}
	})
	var mic net.Conn
	var output io.Reader
	for mic == nil || output == nil {
		select {
		case <-ctx.Done():
			return nil
		case conn, ok := <-connections:
			if !ok {
				return errors.New("voice bridge closed")
			}
			defer conn.Close()
			_ = conn.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
			r := bufio.NewReader(conn)
			_, err := r.Peek(1)
			if timeout, ok := err.(net.Error); ok && timeout.Timeout() && mic == nil {
				_ = conn.SetReadDeadline(time.Time{})
				mic = conn
				continue
			}
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			header := make([]byte, len(speakerHello))
			if _, err = io.ReadFull(r, header); err != nil || string(header) != speakerHello || output != nil {
				return errors.New("unsupported Antigravity audio protocol")
			}
			_ = conn.SetReadDeadline(time.Time{})
			if _, err = io.WriteString(conn, "\nJETSKI-AUDIO/1 OK\n"); err != nil {
				return errors.New("cannot acknowledge speaker")
			}
			output = r
		}
	}
	_ = l.Close()
	close(ready)
	failures := make(chan error, 3)
	frames := make(chan []byte)
	workers.Go(func() { failures <- c.capture(ctx, mic) })
	workers.Go(func() { failures <- c.audio.Play(ctx, frames) })
	workers.Go(func() { failures <- c.playback(ctx, output, frames) })
	select {
	case <-ctx.Done():
		return nil
	case err := <-failures:
		if err == nil || errors.Is(err, io.EOF) {
			return errors.New("the Antigravity audio stream ended")
		}
		return err
	}
}

func (c *gravityCall) capture(ctx context.Context, conn net.Conn) error {
	var frame [frameBytes]byte
	var small [frameBytes / 3]byte
	used := 0
	return c.audio.Capture(ctx, func(data []byte) error {
		for len(data) > 0 {
			n := copy(frame[used:], data)
			used += n
			data = data[n:]
			if used != frameBytes {
				continue
			}
			used = 0
			c.prepareInput(frame[:])
			// Downsample mono 48 kHz to 16 kHz, averaging each triplet before decimation.
			for i := 0; i < len(frame); i += 6 {
				var sum int32
				for j := i; j < i+6; j += 2 {
					sum += int32(int16(binary.LittleEndian.Uint16(frame[j:])))
				}
				binary.LittleEndian.PutUint16(small[i/3:], uint16(sum/3))
			}
			if _, err := conn.Write(small[:]); err != nil {
				return errors.New("the Antigravity microphone disconnected")
			}
		}
		return nil
	})
}

func (c *gravityCall) playback(ctx context.Context, conn io.Reader, frames chan<- []byte) error {
	var header [5]byte
	var previous int32
	for {
		if _, err := io.ReadFull(conn, header[:]); err != nil {
			return errors.New("the Antigravity speaker disconnected")
		}
		size := binary.LittleEndian.Uint32(header[1:])
		if size == 0 {
			previous = 0
			continue
		}
		if header[0] != 'A' || size > 480000 || size%2 != 0 {
			return errors.New("unsupported Antigravity audio frame")
		}
		// Linear interpolation from 24 kHz to the desktop's 48 kHz playback format.
		for size > 0 {
			pcm := make([]byte, min(size, frameBytes/2))
			if _, err := io.ReadFull(conn, pcm); err != nil {
				return errors.New("incomplete Antigravity audio frame")
			}
			size -= uint32(len(pcm))
			audio := make([]byte, 2*len(pcm))
			var energy int64
			for i := 0; i < len(pcm); i += 2 {
				sample := int32(int16(binary.LittleEndian.Uint16(pcm[i:])))
				binary.LittleEndian.PutUint16(audio[2*i:], uint16((previous+sample)/2))
				binary.LittleEndian.PutUint16(audio[2*i+2:], uint16(sample))
				previous = sample
				energy += int64(sample) * int64(sample)
			}
			select {
			case <-ctx.Done():
				return nil
			case frames <- audio:
			}
			now := time.Now()
			samples := len(pcm) / 2
			c.mu.Lock()
			c.outputLevel.update(energy, samples, now)
			if energy > int64(samples)*200*200 {
				c.speakingUntil = now.Add(250 * time.Millisecond)
			}
			c.mu.Unlock()
		}
	}
}
