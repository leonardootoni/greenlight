package models

import (
	"time"
)

type Movie struct {
	ID        int       `json:"id,string"`
	CreatedAt time.Time `json:"-"` // dash to omit the CreatedAt field from JSON responses
	Title     string    `json:"title"`
	Year      int       `json:"year,omitzero"`
	Runtime   Runtime   `json:"runtime,omitempty"`
	Genres    []string  `json:"genres,omitempty"`
	Version   int       `json:"version"`
}
