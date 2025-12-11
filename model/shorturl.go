package model

import "time"

type ShortURL struct {
	OriginalURL string    `json:"original_url"`
	ShortCode   string    `json:"short_code"`
	CreatedAt   time.Time `json:"created_at"`
	Status      string    `json:"status"`     // A = active, D = deleted
	CallCount   int64     `json:"call_count"` // redirect counter
}
