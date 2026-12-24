package models

type EventFlags struct {
	ByteCount int                       `json:"byteCount"`
	Check     func(uint32) (bool, bool) `json:"-"`
}
