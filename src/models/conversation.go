package models

type Conversation struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Updated string `json:"updated"`
	Count   int    `json:"count"`
}

type TranscriptLine struct {
	VoiceMessage
	Provider string `json:"provider"`
	CallID   string `json:"callId"`
	Started  string `json:"started"`
}

type RecalledMessage struct {
	Number  int    `json:"number"`
	Role    string `json:"role"`
	Text    string `json:"text"`
	Started string `json:"started"`
}

type ConversationSummary struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	Updated  string            `json:"updated"`
	Count    int               `json:"count"`
	Excerpts []RecalledMessage `json:"excerpts,omitempty"`
}

type ConversationMatches struct {
	Conversations []ConversationSummary `json:"conversations"`
}

type ConversationPage struct {
	ID       string            `json:"id"`
	Total    int               `json:"total"`
	Messages []RecalledMessage `json:"messages"`
	Before   int               `json:"before,omitempty"`
}
