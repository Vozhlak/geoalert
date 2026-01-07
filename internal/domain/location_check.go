package domain

import "time"

type LocationCheck struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	Lat                float64   `json:"lat"`
	Lon                float64   `json:"lon"`
	MatchedIncidentIds []string  `json:"matched_incident_ids"`
	CreatedAt          time.Time `json:"created_at"`
}
