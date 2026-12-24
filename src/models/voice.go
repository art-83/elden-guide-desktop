package models

type VoiceMessage struct {
	Role string `json:"role"`
	Text string `json:"text"`
	// At is when the transcript was completed. Older calls leave it empty.
	At string `json:"at,omitempty"`
}

type VoiceState struct {
	TrustRequest string         `json:"trustRequest,omitempty"`
	InputLevel   float64        `json:"inputLevel"`
	OutputLevel  float64        `json:"outputLevel"`
	Speaking     bool           `json:"speaking"`
	Status       string         `json:"status"`
	Error        string         `json:"error,omitempty"`
	Muted        bool           `json:"muted"`
	Messages     []VoiceMessage `json:"messages"`
	Sources      []Evidence     `json:"sources"`
	Build        string         `json:"build,omitempty"`
}

type LiveTranscript struct {
	Status       string         `json:"status"`
	Provider     string         `json:"provider"`
	Conversation string         `json:"conversation"`
	Messages     []VoiceMessage `json:"messages"`
}

// CallOptions are fixed when a call starts. An empty style means moderate answers.
type CallOptions struct {
	Language string
	Style    string
}
