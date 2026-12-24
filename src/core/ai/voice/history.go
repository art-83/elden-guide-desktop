package voice

import (
	"crypto/rand"
	"log"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type recording struct {
	store                 contracts.Conversations
	id, provider, started string
	lines                 []models.VoiceMessage
}

// Each call is a new conversation, stored only after it ends.
func newRecording(store contracts.Conversations, provider string) *recording {
	if store == nil {
		return nil
	}
	return &recording{store: store, id: rand.Text(), provider: provider, started: time.Now().UTC().Format(time.RFC3339Nano)}
}

func (r *recording) finish() {
	if r == nil {
		return
	}
	if err := r.store.Save(r.id, r.provider, r.started, r.lines); err != nil {
		log.Print("Could not save Melina transcript")
	}
}
