package domain

import "time"

type Incident struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description,omitempty"`
	Polygon     [][]float64 `json:"polygon"`
	Active      bool        `json:"active"`
	CreatedAt   time.Time   `json:"created_at"`
}
