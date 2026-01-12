// internal/service/service_mocks_test.go
package service

import (
	"context"

	"github.com/Vozhlak/geoalert/internal/domain"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/mock"
)

// ++++++++++++++++++++++++++
// МОКИ ДЛЯ INCIDENT SERVICE
// ++++++++++++++++++++++++++

type MockIncidentRepo struct {
	mock.Mock
}

func (m *MockIncidentRepo) Create(ctx context.Context, title, description string, polygon [][]float64) (*domain.Incident, error) {
	args := m.Called(ctx, title, description, polygon)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Incident), args.Error(1)
}

func (m *MockIncidentRepo) GetById(ctx context.Context, id string) (*domain.Incident, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Incident), args.Error(1)
}

func (m *MockIncidentRepo) ListActiveWithPagination(ctx context.Context, page, limit int) ([]domain.Incident, error) {
	args := m.Called(ctx, page, limit)
	return args.Get(0).([]domain.Incident), args.Error(1)
}

func (m *MockIncidentRepo) Deactivate(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockIncidentRepo) Update(ctx context.Context, id, title, description string, polygon [][]float64) (*domain.Incident, error) {
	args := m.Called(ctx, id, title, description, polygon)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Incident), args.Error(1)
}

// ++++++++++++++++++++++++++
// МОКИ ДЛЯ LOCATION SERVICE
// ++++++++++++++++++++++++++

type MockLocationRepo struct {
	mock.Mock
}

func (m *MockIncidentRepo) FindContainedIncidents(ctx context.Context, lat, lon float64) ([]domain.Incident, error) {
	args := m.Called(ctx, lat, lon)
	return args.Get(0).([]domain.Incident), args.Error(1)
}

func (m *MockLocationRepo) Create(ctx context.Context, userID string, lat, lon float64, matchedIncidentIDs []string) (*domain.LocationCheck, error) {
	args := m.Called(ctx, userID, lat, lon, matchedIncidentIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.LocationCheck), args.Error(1)
}

func (m *MockLocationRepo) CountUniqueUsersInWindow(ctx context.Context, windowMinutes int) (int, error) {
	args := m.Called(ctx, windowMinutes)
	return args.Get(0).(int), args.Error(1)
}

// +++++++++++++++++++++++++++++++++++
// МОК REDIS (общий для всех сервисов)
// +++++++++++++++++++++++++++++++++++

type MockRedisClient struct {
	mock.Mock
}

func (m *MockRedisClient) RPush(ctx context.Context, key string, value ...interface{}) *redis.IntCmd {
	args := m.Called(ctx, key, value)
	return redis.NewIntResult(1, args.Error(0))
}

func (m *MockRedisClient) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	m.Called(ctx, keys)
	return redis.NewIntResult(1, nil)
}
