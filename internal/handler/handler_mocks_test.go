package handler

import (
	"context"

	"github.com/Vozhlak/geoalert/internal/domain"
	"github.com/Vozhlak/geoalert/internal/service"
	"github.com/stretchr/testify/mock"
)

// MockIncidentService мок для IncidentService
type MockIncidentService struct {
	mock.Mock
}

func (m *MockIncidentService) Create(ctx context.Context, title, description string, coordinates [][]float64) (*domain.Incident, error) {
	args := m.Called(ctx, title, description, coordinates)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Incident), args.Error(1)
}

func (m *MockIncidentService) List(ctx context.Context, page, limit int) ([]domain.Incident, error) {
	args := m.Called(ctx, page, limit)
	return args.Get(0).([]domain.Incident), args.Error(1)
}

func (m *MockIncidentService) GetByID(ctx context.Context, id string) (*domain.Incident, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Incident), args.Error(1)
}

func (m *MockIncidentService) Update(ctx context.Context, id, title, description string, newPolygon [][]float64) (*domain.Incident, error) {
	args := m.Called(ctx, id, title, description, newPolygon)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Incident), args.Error(1)
}

func (m *MockIncidentService) Deactivate(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

var _ service.IncidentServiceInterface = (*MockIncidentService)(nil)

// MockLocationService мок для LocationService
type MockLocationService struct {
	mock.Mock
}

func (m *MockLocationService) SaveLocationCheck(ctx context.Context, userID string, lat, lon float64, matchedIDs []string) (*domain.LocationCheck, error) {
	args := m.Called(ctx, userID, lat, lon, matchedIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.LocationCheck), args.Error(1)
}

func (m *MockLocationService) EnqueueWebhook(ctx context.Context, userID string, lat, lon float64, matchedIDs []string) error {
	args := m.Called(ctx, userID, lat, lon, matchedIDs)
	return args.Error(0)
}

func (m *MockLocationService) FindIncidentsContaining(ctx context.Context, userID string, lat, lon float64) ([]domain.Incident, error) {
	args := m.Called(ctx, userID, lat, lon)
	return args.Get(0).([]domain.Incident), args.Error(1)
}

func (m *MockLocationService) GetStats(ctx context.Context, windowMinutes int) (int, error) {
	args := m.Called(ctx, windowMinutes)
	return args.Get(0).(int), args.Error(1)
}

var _ service.LocationServiceInterface = (*MockLocationService)(nil)
