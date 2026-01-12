package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Vozhlak/geoalert/internal/domain"
	"github.com/Vozhlak/geoalert/internal/repository/pg"
	"github.com/Vozhlak/geoalert/internal/repository/redis"
)

var (
	ErrIncidentNotFound = errors.New("incident not found")
)

type IncidentService struct {
	repo        pg.IncidentRepositoryInterface
	redisClient redis.ClientRedisInterface
	logger      *slog.Logger
}

func NewIncidentService(repo pg.IncidentRepositoryInterface, redis redis.ClientRedisInterface) *IncidentService {
	return &IncidentService{
		repo:        repo,
		redisClient: redis,
		logger:      slog.Default(),
	}
}

// Create позволяет создать инцидент
func (s *IncidentService) Create(ctx context.Context, title, description string, coordinates [][]float64) (*domain.Incident, error) {
	incident, err := s.repo.Create(ctx, title, description, coordinates)
	if err != nil {
		return nil, fmt.Errorf("create in repo: %w", err)
	}

	if err = s.redisClient.Del(ctx, "active_incidents_geojson").Err(); err != nil {
		s.logger.Warn("failed to invalidate incident cache", "error", err)
	}

	return incident, nil
}

// List возвращает активные инциденты с пагинацией
func (s *IncidentService) List(ctx context.Context, page, limit int) ([]domain.Incident, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 20
	}

	if limit > 100 {
		limit = 100
	}

	return s.repo.ListActiveWithPagination(ctx, page, limit)
}

// GetByID возвращает инцидент по ID
func (s *IncidentService) GetByID(ctx context.Context, id string) (*domain.Incident, error) {
	incident, err := s.repo.GetById(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrIncidentNotFound
		}
		return nil, fmt.Errorf("get by id: %w", err)
	}

	return incident, nil
}

// Update обновляет инцидент (только активные можно обновлять)
func (s *IncidentService) Update(ctx context.Context, id, title, description string, newPolygon [][]float64) (*domain.Incident, error) {
	existing, err := s.repo.GetById(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrIncidentNotFound
		}
		return nil, fmt.Errorf("fetch for update: %w", err)
	}
	if !existing.Active {
		return nil, errors.New("cannot update deactivated incident")
	}

	incident, err := s.repo.Update(ctx, id, title, description, newPolygon)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrIncidentNotFound
		}
		return nil, fmt.Errorf("update in repo: %w", err)
	}

	if err = s.redisClient.Del(ctx, "active_incidents_geojson").Err(); err != nil {
		s.logger.Warn("failed to invalidate cache after update", "error", err)
	}

	return incident, nil
}

// Deactivate деактивирует инцидент
func (s *IncidentService) Deactivate(ctx context.Context, id string) error {
	err := s.repo.Deactivate(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrIncidentNotFound
		}
		return fmt.Errorf("deactivate: %w", err)
	}

	if err = s.redisClient.Del(ctx, "active_incidents_geojson").Err(); err != nil {
		s.logger.Warn("failed to invalidate incident cache", "error", err)
	}

	return nil
}
