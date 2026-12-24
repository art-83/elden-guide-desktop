package contracts

import "github.com/art-83/elden-guide-desktop/src/models"

type Conversations interface {
	Save(string, string, string, []models.VoiceMessage) error
	List() ([]models.Conversation, error)
	Read(string) ([]models.TranscriptLine, error)
	Delete(string) error
	Rename(string, string) error
}
