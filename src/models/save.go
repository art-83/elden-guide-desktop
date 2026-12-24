package models

import "time"

type SaveSnapshot struct {
	Characters  []Character `json:"characters"`
	UpdatedAt   time.Time   `json:"updatedAt"`
	Unavailable bool        `json:"unavailable"`
}
