package domain

import "time"

type ProcessedFile struct {
	Name        string    `json:"name"`
	Date        string    `json:"date"`
	Kind        string    `json:"kind,omitempty"`
	ContentType string    `json:"contentType,omitempty"`
	SizeBytes   int64     `json:"sizeBytes,omitempty"`
	Path        string    `json:"-"`
	CreatedAt   time.Time `json:"-"`
}
