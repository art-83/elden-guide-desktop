package voice

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"strconv"
)

type SystemAudio struct{}

func hideWindow(_ *exec.Cmd) {}
func (SystemAudio) Capture(ctx context.Context, send func([]byte) error) error {
	cmd := exec.CommandContext(ctx, "parec", "--raw", "--format=s16le", "--channels=1", "--rate="+strconv.Itoa(sampleRate), "--latency-msec=50")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if cmd.Start() != nil {
		return errors.New("cannot start parec. Install PulseAudio utilities")
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	frame := make([]byte, frameBytes)
	for {
		if _, err = io.ReadFull(out, frame); err != nil {
			return errors.New("microphone unavailable")
		}
		if err = send(frame); err != nil {
			return err
		}
	}
}
func (SystemAudio) Play(ctx context.Context, frames <-chan []byte) error {
	cmd := exec.CommandContext(ctx, "pacat", "--playback", "--raw", "--format=s16le", "--channels=1", "--rate="+strconv.Itoa(sampleRate), "--latency-msec=70")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if cmd.Start() != nil {
		return errors.New("cannot start pacat. Install PulseAudio utilities")
	}
	defer func() { in.Close(); cmd.Process.Kill(); cmd.Wait() }()
	for {
		select {
		case <-ctx.Done():
			return nil
		case frame := <-frames:
			if _, err = in.Write(frame); err != nil {
				return errors.New("speaker unavailable")
			}
		}
	}
}
