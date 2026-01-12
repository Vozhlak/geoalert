package service

import (
	"context"

	"github.com/Vozhlak/geoalert/internal/domain"
)

type IncidentServiceInterface interface {
	Create(ctx context.Context, title, description string, coordinates [][]float64) (*domain.Incident, error)
	List(ctx context.Context, page, limit int) ([]domain.Incident, error)
	GetByID(ctx context.Context, id string) (*domain.Incident, error)
	Update(ctx context.Context, id, title, description string, newPolygon [][]float64) (*domain.Incident, error)
	Deactivate(ctx context.Context, id string) error
}

type LocationServiceInterface interface {
	FindIncidentsContaining(ctx context.Context, userID string, lat, lon float64) ([]domain.Incident, error)
	SaveLocationCheck(ctx context.Context, userID string, lat, lon float64, matchedIDs []string) (*domain.LocationCheck, error)
	EnqueueWebhook(ctx context.Context, userID string, lat, lon float64, matchedIDs []string) error
	GetStats(ctx context.Context, windowMinutes int) (int, error)
}
