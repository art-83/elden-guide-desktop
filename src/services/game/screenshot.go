package game

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"sync/atomic"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type Screenshot struct {
	Source contracts.GameFrameSource
	busy   atomic.Bool
}

func (s *Screenshot) Capture(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !s.busy.CompareAndSwap(false, true) {
		return nil, errors.New("game capture already in progress")
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	// PrintWindow can block while the game is unresponsive. Never queue a second call.
	go func() {
		frame, err := s.Source.CaptureGame(ctx)
		var data []byte
		if err == nil && ctx.Err() == nil {
			data, err = encodeFrame(frame)
		}
		s.busy.Store(false)
		done <- result{data, err}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-done:
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return r.data, r.err
	}
}

func encodeFrame(f models.GameFrame) ([]byte, error) {
	if !f.ValidSize() || len(f.Pixels) != f.Width*f.Height*4 {
		return nil, errors.New("invalid game frame")
	}
	longest := max(1600, f.Width, f.Height)
	width, height := max(1, f.Width*1600/longest), max(1, f.Height*1600/longest)
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	var peak uint8
	for y := range height {
		y0, y1 := y*f.Height/height, (y+1)*f.Height/height
		for x := range width {
			x0, x1 := x*f.Width/width, (x+1)*f.Width/width
			var r, g, b int
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					i := (sy*f.Width + sx) * 4
					b += int(f.Pixels[i])
					g += int(f.Pixels[i+1])
					r += int(f.Pixels[i+2])
				}
			}
			n := (x1 - x0) * (y1 - y0)
			i := y*img.Stride + x*4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = byte(r/n), byte(g/n), byte(b/n), 255
			peak = max(peak, img.Pix[i], img.Pix[i+1], img.Pix[i+2])
		}
	}
	if peak < 8 {
		return nil, errors.New("game returned a black frame; try windowed or borderless mode")
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 86}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
