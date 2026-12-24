package contracts

import "github.com/art-83/elden-guide-desktop/src/models"

type SaveReader interface {
	Characters(path string) ([]models.Character, error)
}

type SnapshotProvider interface {
	Snapshot() models.SaveSnapshot
}
