package domain

import "time"

type WebhookTask struct {
	Event              string    `json:"event"`
	UserID             string    `json:"user_id"`
	Lat                float64   `json:"lat"`
	Lon                float64   `json:"lon"`
	MatchedIncidentIDs []string  `json:"matched_incident_incident_ids"`
	Timestamp          time.Time `json:"timestamp"`
}
