package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/Vozhlak/geoalert/internal/domain"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestIncidentService_Create(t *testing.T) {
	validIncident := &domain.Incident{
		ID:          "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:       "Fire",
		Description: "Forest fire",
		Polygon:     [][]float64{{37.61, 55.75}, {37.62, 55.75}, {37.62, 55.76}, {37.61, 55.76}, {37.61, 55.75}},
		Active:      true,
		CreatedAt:   time.Now(),
	}

	testCases := []struct {
		name             string
		title            string
		description      string
		polygon          [][]float64
		repoIncident     *domain.Incident
		repoErr          error
		expectErr        bool
		cacheInvalidated bool
	}{
		{
			name:             "valid incident",
			title:            "Fire",
			description:      "Forest fire",
			polygon:          [][]float64{{37.61, 55.75}, {37.62, 55.75}, {37.62, 55.76}, {37.61, 55.76}, {37.61, 55.75}},
			repoIncident:     validIncident,
			repoErr:          nil,
			expectErr:        false,
			cacheInvalidated: true,
		},
		{
			name:             "repo error",
			title:            "Error",
			description:      "Will fail",
			polygon:          [][]float64{{37.61, 55.75}, {37.62, 55.75}, {37.62, 55.76}, {37.61, 55.76}, {37.61, 55.75}},
			repoIncident:     nil,
			repoErr:          errors.New("db error"),
			expectErr:        true,
			cacheInvalidated: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(MockIncidentRepo)
			mockRedis := new(MockRedisClient)

			service := NewIncidentService(mockRepo, mockRedis)

			// Настройка моков
			mockRepo.On("Create", mock.Anything, tc.title, tc.description, tc.polygon).
				Return(tc.repoIncident, tc.repoErr)

			if tc.cacheInvalidated {
				mockRedis.On("Del", mock.Anything, []string{"active_incidents_geojson"}).
					Return(redis.NewIntResult(1, nil))
			}

			ctx := context.Background()
			incident, err := service.Create(ctx, tc.title, tc.description, tc.polygon)

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.repoIncident, incident)
			}

			mockRepo.AssertExpectations(t)
			if tc.cacheInvalidated {
				mockRedis.AssertExpectations(t)
			}
		})
	}
}

func TestIncidentService_List(t *testing.T) {
	incidentList := []domain.Incident{
		{ID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890", Title: "Fire", Active: true},
		{ID: "09876543-21fe-dcba-9876-543210fedcba", Title: "Flood", Active: true},
	}

	testCases := []struct {
		name          string
		page          int
		limit         int
		expectedPage  int
		expectedLimit int
		repoList      []domain.Incident
		repoErr       error
		expectErr     bool
	}{
		{
			name:          "valid pagination",
			page:          2,
			limit:         10,
			expectedPage:  2,
			expectedLimit: 10,
			repoList:      incidentList,
			expectErr:     false,
		},
		{
			name:          "page 0 → becomes 1",
			page:          0,
			limit:         20,
			expectedPage:  1,
			expectedLimit: 20,
			repoList:      incidentList,
			expectErr:     false,
		},
		{
			name:          "limit 0 → becomes 20",
			page:          1,
			limit:         0,
			expectedPage:  1,
			expectedLimit: 20,
			repoList:      incidentList,
			expectErr:     false,
		},
		{
			name:          "limit above max (150 → 100)",
			page:          1,
			limit:         150,
			expectedPage:  1,
			expectedLimit: 100,
			repoList:      incidentList,
			expectErr:     false,
		},
		{
			name:          "repo error",
			page:          1,
			limit:         10,
			expectedPage:  1,
			expectedLimit: 10,
			repoList:      nil,
			repoErr:       errors.New("db error"),
			expectErr:     true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(MockIncidentRepo)
			mockRedis := new(MockRedisClient)

			service := NewIncidentService(mockRepo, mockRedis)

			mockRepo.On("ListActiveWithPagination", mock.Anything, tc.expectedPage, tc.expectedLimit).
				Return(tc.repoList, tc.repoErr)

			ctx := context.Background()
			incidents, err := service.List(ctx, tc.page, tc.limit)

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.repoList, incidents)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestIncidentService_GetByID(t *testing.T) {
	inc1 := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	validIncident := &domain.Incident{
		ID:        inc1,
		Title:     "Fire",
		Active:    true,
		CreatedAt: time.Now(),
	}

	testCases := []struct {
		name           string
		id             string
		repoIncident   *domain.Incident
		repoErr        error
		expectErr      bool
		expectNotFound bool
	}{
		{
			name:         "existing incident",
			id:           inc1,
			repoIncident: validIncident,
			repoErr:      nil,
			expectErr:    false,
		},
		{
			name:           "not found",
			id:             "non-existent",
			repoIncident:   nil,
			repoErr:        sql.ErrNoRows,
			expectErr:      true,
			expectNotFound: true,
		},
		{
			name:         "repo error",
			id:           inc1,
			repoIncident: nil,
			repoErr:      errors.New("db error"),
			expectErr:    true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(MockIncidentRepo)
			mockRedis := new(MockRedisClient)

			service := NewIncidentService(mockRepo, mockRedis)

			mockRepo.On("GetById", mock.Anything, tc.id).
				Return(tc.repoIncident, tc.repoErr)

			ctx := context.Background()
			incident, err := service.GetByID(ctx, tc.id)

			if tc.expectErr {
				assert.Error(t, err)
				if tc.expectNotFound {
					assert.Equal(t, ErrIncidentNotFound, err)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.repoIncident, incident)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestIncidentService_Update(t *testing.T) {
	inc1 := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	inc2 := "09876543-21fe-dcba-9876-543210fedcba"

	activeIncident := &domain.Incident{
		ID:        inc1,
		Title:     "Old title",
		Active:    true,
		CreatedAt: time.Now(),
	}

	deactivatedIncident := &domain.Incident{
		ID:        inc2,
		Title:     "Deactivated",
		Active:    false,
		CreatedAt: time.Now(),
	}

	updatedIncident := &domain.Incident{
		ID:        inc1,
		Title:     "New title",
		Active:    true,
		CreatedAt: time.Now(),
	}

	testCases := []struct {
		name                 string
		id                   string
		newTitle             string
		newDescription       string
		newPolygon           [][]float64
		existingIncident     *domain.Incident
		getByIdErr           error
		updateResult         *domain.Incident
		updateErr            error
		expectErr            bool
		expectNotFound       bool
		expectDeactivatedErr bool
		cacheInvalidated     bool
	}{
		{
			name:             "valid update active incident",
			id:               inc1,
			newTitle:         "New title",
			newDescription:   "New desc",
			newPolygon:       [][]float64{{37.63, 55.75}, {37.64, 55.75}, {37.64, 55.76}, {37.63, 55.76}, {37.63, 55.75}},
			existingIncident: activeIncident,
			getByIdErr:       nil,
			updateResult:     updatedIncident,
			updateErr:        nil,
			expectErr:        false,
			cacheInvalidated: true,
		},
		{
			name:                 "update deactivated incident",
			id:                   inc2,
			newTitle:             "New title",
			newDescription:       "New desc",
			newPolygon:           [][]float64{{37.63, 55.75}, {37.64, 55.75}, {37.64, 55.76}, {37.63, 55.76}, {37.63, 55.75}},
			existingIncident:     deactivatedIncident,
			getByIdErr:           nil,
			updateResult:         nil,
			updateErr:            nil,
			expectErr:            true,
			expectDeactivatedErr: true,
		},
		{
			name:             "incident not found",
			id:               "non-existent",
			existingIncident: nil,
			getByIdErr:       sql.ErrNoRows,
			updateResult:     nil,
			updateErr:        nil,
			expectErr:        true,
			expectNotFound:   true,
		},
		{
			name:             "repo update error",
			id:               inc1,
			newTitle:         "New title",
			newDescription:   "New desc",
			newPolygon:       [][]float64{{37.63, 55.75}, {37.64, 55.75}, {37.64, 55.76}, {37.63, 55.76}, {37.63, 55.75}},
			existingIncident: activeIncident,
			getByIdErr:       nil,
			updateResult:     nil,
			updateErr:        errors.New("db update failed"),
			expectErr:        true,
		},
		{
			name:             "getById returns generic error",
			id:               inc1,
			existingIncident: nil,
			getByIdErr:       errors.New("db connection failed"),
			updateResult:     nil,
			updateErr:        nil,
			expectErr:        true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(MockIncidentRepo)
			mockRedis := new(MockRedisClient)

			service := NewIncidentService(mockRepo, mockRedis)

			mockRepo.On("GetById", mock.Anything, tc.id).
				Return(tc.existingIncident, tc.getByIdErr)

			// Настраиваем Update только если:
			// - есть существующий инцидент
			// - он активен
			// - не ожидаем ошибку деактивации
			// - не ожидаем ошибку "не найден"
			if tc.existingIncident != nil &&
				tc.existingIncident.Active &&
				!tc.expectDeactivatedErr &&
				!tc.expectNotFound {

				mockRepo.On("Update", mock.Anything, tc.id, tc.newTitle, tc.newDescription, tc.newPolygon).
					Return(tc.updateResult, tc.updateErr)

				if tc.cacheInvalidated {
					mockRedis.On("Del", mock.Anything, []string{"active_incidents_geojson"})
				}
			}

			ctx := context.Background()
			incident, err := service.Update(ctx, tc.id, tc.newTitle, tc.newDescription, tc.newPolygon)

			if tc.expectErr {
				assert.Error(t, err)
				if tc.expectNotFound {
					assert.Equal(t, ErrIncidentNotFound, err)
				}
				if tc.expectDeactivatedErr {
					assert.Contains(t, err.Error(), "cannot update deactivated incident")
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.updateResult, incident)
			}

			mockRepo.AssertExpectations(t)
			if tc.cacheInvalidated {
				mockRedis.AssertExpectations(t)
			}
		})
	}
}

func TestIncidentService_Deactivate(t *testing.T) {
	inc1 := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"

	testCases := []struct {
		name             string
		id               string
		repoErr          error
		expectErr        bool
		expectNotFound   bool
		cacheInvalidated bool
	}{
		{
			name:             "valid deactivate",
			id:               inc1,
			repoErr:          nil,
			expectErr:        false,
			cacheInvalidated: true,
		},
		{
			name:           "not found",
			id:             "non-existent",
			repoErr:        sql.ErrNoRows,
			expectErr:      true,
			expectNotFound: true,
		},
		{
			name:      "repo error",
			id:        inc1,
			repoErr:   errors.New("db error"),
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(MockIncidentRepo)
			mockRedis := new(MockRedisClient)

			service := NewIncidentService(mockRepo, mockRedis)

			mockRepo.On("Deactivate", mock.Anything, tc.id).
				Return(tc.repoErr)

			if tc.cacheInvalidated {
				mockRedis.On("Del", mock.Anything, []string{"active_incidents_geojson"}).
					Return(redis.NewIntResult(1, nil))
			}

			ctx := context.Background()
			err := service.Deactivate(ctx, tc.id)

			if tc.expectErr {
				assert.Error(t, err)
				if tc.expectNotFound {
					assert.Equal(t, ErrIncidentNotFound, err)
				}
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
			if tc.cacheInvalidated {
				mockRedis.AssertExpectations(t)
			}
		})
	}
}
