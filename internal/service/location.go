package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/Vozhlak/geoalert/internal/domain"
	"github.com/Vozhlak/geoalert/internal/repository/pg"
	"github.com/Vozhlak/geoalert/internal/repository/redis"
)

var (
	ErrorInvalidCoordinates = errors.New("coordinates out of range")
	ErrorInvalidUserID      = errors.New("invalid user_id")
)

type LocationService struct {
	incidentRepo pg.IncidentRepositoryInterface
	locationRepo pg.LocationCheckRepositoryInterface
	redisClient  redis.ClientRedisInterface
	webHookURL   string
	logger       *slog.Logger
}

func NewLocationService(incidentRepo pg.IncidentRepositoryInterface,
	locationRepo pg.LocationCheckRepositoryInterface,
	redisClient redis.ClientRedisInterface,
	webhookURL string) *LocationService {
	return &LocationService{
		incidentRepo: incidentRepo,
		locationRepo: locationRepo,
		redisClient:  redisClient,
		webHookURL:   webhookURL,
		logger:       slog.Default(),
	}
}

func (s *LocationService) FindIncidentsContaining(ctx context.Context, userID string, lat, lon float64) ([]domain.Incident, error) {
	if userID == "" {
		return nil, ErrorInvalidUserID
	}

	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return nil, ErrorInvalidCoordinates
	}

	return s.incidentRepo.FindContainedIncidents(ctx, lat, lon)
}

func (s *LocationService) SaveLocationCheck(ctx context.Context, userID string, lat, lon float64, matchedIDs []string) (*domain.LocationCheck, error) {
	return s.locationRepo.Create(ctx, userID, lat, lon, matchedIDs)
}

func (s *LocationService) EnqueueWebhook(ctx context.Context, userID string, lat, lon float64, matchedIDs []string) error {
	task := domain.WebhookTask{
		Event:              "location_check_with_alert",
		UserID:             userID,
		Lat:                lat,
		Lon:                lon,
		MatchedIncidentIDs: matchedIDs,
		Timestamp:          time.Now().UTC(),
	}
	data, _ := json.Marshal(task)
	return s.redisClient.RPush(ctx, "webhook_queue", data).Err()
}

func (s *LocationService) GetStats(ctx context.Context, windowMinutes int) (int, error) {
	if windowMinutes <= 0 {
		windowMinutes = 15
	}

	return s.locationRepo.CountUniqueUsersInWindow(ctx, windowMinutes)
}
