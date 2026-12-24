package models

// GameFrame holds a top-down 32-bit BGRX client image in memory.
type GameFrame struct {
	Width, Height int
	Pixels        []byte
}

func (f GameFrame) ValidSize() bool {
	return f.Width > 0 && f.Height > 0 && f.Width <= 8192 && f.Height <= 8192 && f.Width*f.Height <= 4096*2304
}
