package pg

import (
	"context"

	"github.com/Vozhlak/geoalert/internal/domain"
)

// IncidentRepositoryInterface описывает методы репозитория инцидентов
type IncidentRepositoryInterface interface {
	Create(ctx context.Context, title, description string, polygon [][]float64) (*domain.Incident, error)
	GetById(ctx context.Context, id string) (*domain.Incident, error)
	ListActiveWithPagination(ctx context.Context, page, limit int) ([]domain.Incident, error)
	FindContainedIncidents(ctx context.Context, lat, lon float64) ([]domain.Incident, error)
	Deactivate(ctx context.Context, id string) error
	Update(ctx context.Context, id, title, description string, polygon [][]float64) (*domain.Incident, error)
}

// LocationCheckRepositoryInterface описывает методы репозитория проверок
type LocationCheckRepositoryInterface interface {
	Create(ctx context.Context, userID string, lat, lon float64, matchedIncidentIDs []string) (*domain.LocationCheck, error)
	CountUniqueUsersInWindow(ctx context.Context, windowMinutes int) (int, error)
}
