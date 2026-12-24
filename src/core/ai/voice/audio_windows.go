package voice

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type SystemAudio struct{}

func hideWindow(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

type waveFormat struct {
	Tag, Channels        uint16
	Rate, BytesPerSecond uint32
	Align, Bits, Extra   uint16
}
type waveHeader struct {
	Data           uintptr
	Size, Recorded uint32
	User           uintptr
	Flags, Loops   uint32
	Next, Reserved uintptr
}

var winmm = windows.NewLazySystemDLL("winmm.dll")

func wave(ctx context.Context, send func([]byte) error, frames <-chan []byte) error {
	recording := send != nil
	prefix, submit := "waveOut", "Write"
	if recording {
		prefix, submit = "waveIn", "AddBuffer"
	}
	var pin runtime.Pinner
	defer pin.Unpin()
	var device uintptr
	format := waveFormat{Tag: 1, Channels: 1, Rate: sampleRate, BytesPerSecond: sampleRate * 2, Align: 2, Bits: 16}
	pin.Pin(&device)
	pin.Pin(&format)
	status, _, _ := winmm.NewProc(prefix+"Open").Call(uintptr(unsafe.Pointer(&device)), 0xffffffff, uintptr(unsafe.Pointer(&format)), 0, 0, 0)
	if status != 0 {
		return errors.New("cannot open the default audio device. Check microphone permissions and speakers")
	}
	const count = 5
	var headers [count]waveHeader
	var buffers [count][frameBytes]byte
	pin.Pin(&headers)
	pin.Pin(&buffers)
	prepared := 0
	call := func(method string, h *waveHeader) error {
		code, _, _ := winmm.NewProc(prefix+method).Call(device, uintptr(unsafe.Pointer(h)), unsafe.Sizeof(*h))
		if code != 0 {
			return errors.New("audio device operation failed")
		}
		return nil
	}
	defer func() {
		winmm.NewProc(prefix + "Reset").Call(device)
		for i := 0; i < prepared; i++ {
			_ = call("UnprepareHeader", &headers[i])
		}
		winmm.NewProc(prefix + "Close").Call(device)
	}()
	for i := range headers {
		h := &headers[i]
		h.Data = uintptr(unsafe.Pointer(&buffers[i][0]))
		h.Size = frameBytes
		if err := call("PrepareHeader", h); err != nil {
			return err
		}
		prepared++
		if recording {
			if err := call(submit, h); err != nil {
				return err
			}
		}
	}
	if recording {
		code, _, _ := winmm.NewProc("waveInStart").Call(device)
		if code != 0 {
			return errors.New("microphone could not start")
		}
	}
	tick := time.NewTicker(4 * time.Millisecond)
	defer tick.Stop()
	var pending []byte
	for n := 0; ; n++ {
		i := n % count
		h := &headers[i]
		for (recording || n >= count) && atomic.LoadUint32(&h.Flags)&1 == 0 {
			select {
			case <-ctx.Done():
				return nil
			case <-tick.C:
			}
		}
		if ctx.Err() != nil {
			return nil
		}
		if recording {
			if h.Recorded > frameBytes {
				return errors.New("invalid audio buffer size")
			}
			if err := send(buffers[i][:h.Recorded]); err != nil {
				return err
			}
			h.Recorded = 0
		} else {
			for len(pending) == 0 {
				select {
				case <-ctx.Done():
					return nil
				case pending = <-frames:
				}
			}
			size := copy(buffers[i][:], pending)
			pending = pending[size:]
			h.Size = uint32(size)
		}
		if err := call(submit, h); err != nil {
			return err
		}
	}
}
func (SystemAudio) Capture(ctx context.Context, send func([]byte) error) error {
	return wave(ctx, send, nil)
}
func (SystemAudio) Play(ctx context.Context, frames <-chan []byte) error {
	return wave(ctx, nil, frames)
}
