package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Vozhlak/geoalert/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestLocationService_FindIncidentsContaining(t *testing.T) {
	const userID = "123e4567-e89b-12d3-a456-426614174000"
	testCases := []struct {
		name          string
		userID        string
		lat           float64
		lon           float64
		repoIncidents []domain.Incident
		repoErr       error
		expectErr     error
	}{
		{
			name:          "valid request with incidents",
			userID:        userID,
			lat:           55.755,
			lon:           37.615,
			repoIncidents: []domain.Incident{{ID: "inc-1", Title: "Fire"}},
			repoErr:       nil,
			expectErr:     nil,
		},
		{
			name:          "valid request no incidents",
			userID:        userID,
			lat:           55.8,
			lon:           38.0,
			repoIncidents: []domain.Incident{},
			repoErr:       nil,
			expectErr:     nil,
		},
		{
			name:      "empty user_id",
			userID:    "",
			lat:       55.755,
			lon:       37.615,
			expectErr: ErrorInvalidUserID,
		},
		{
			name:      "lat out of range (too high)",
			userID:    userID,
			lat:       91.0,
			lon:       37.615,
			expectErr: ErrorInvalidCoordinates,
		},
		{
			name:      "lat out of range (too low)",
			userID:    userID,
			lat:       -91.0,
			lon:       37.615,
			expectErr: ErrorInvalidCoordinates,
		},
		{
			name:      "lon out of range (too high)",
			userID:    userID,
			lat:       55.755,
			lon:       181.0,
			expectErr: ErrorInvalidCoordinates,
		},
		{
			name:      "lon out of range (too low)",
			userID:    userID,
			lat:       55.755,
			lon:       -181.0,
			expectErr: ErrorInvalidCoordinates,
		},
		{
			name:          "repo returns error",
			userID:        userID,
			lat:           55.755,
			lon:           37.615,
			repoIncidents: nil,
			repoErr:       errors.New("db error"),
			expectErr:     errors.New("db error"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Моки
			mockIncidentRepo := new(MockIncidentRepo)
			mockLocationRepo := new(MockLocationRepo)
			mockRedis := new(MockRedisClient)

			service := NewLocationService(
				mockIncidentRepo,
				mockLocationRepo,
				mockRedis,
				"http://webhook.example.com",
			)

			// Настройка моков
			if tc.expectErr == nil || (!errors.Is(tc.expectErr, ErrorInvalidUserID) && !errors.Is(tc.expectErr, ErrorInvalidCoordinates)) {
				mockIncidentRepo.On("FindContainedIncidents", mock.Anything, tc.lat, tc.lon).
					Return(tc.repoIncidents, tc.repoErr)
			}

			ctx := context.Background()
			incidents, err := service.FindIncidentsContaining(ctx, tc.userID, tc.lat, tc.lon)

			if tc.expectErr != nil {
				assert.Error(t, err)
				if errors.Is(tc.expectErr, ErrorInvalidUserID) || errors.Is(tc.expectErr, ErrorInvalidCoordinates) {
					assert.Equal(t, tc.expectErr, err)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.repoIncidents, incidents)
			}

			mockIncidentRepo.AssertExpectations(t)
		})
	}
}

func TestLocationService_SaveLocationCheck(t *testing.T) {
	validUserID := "123e4567-e89b-12d3-a456-426614174000"
	incidentID1 := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	incidentID2 := "09876543-21fe-dcba-9876-543210fedcba"

	testCases := []struct {
		name        string
		userID      string
		lat         float64
		lon         float64
		matchedIDs  []string
		repoReturns *domain.LocationCheck
		repoErr     error
		expectErr   bool
	}{
		{
			name:       "valid save",
			userID:     validUserID,
			lat:        55.755,
			lon:        37.615,
			matchedIDs: []string{incidentID1, incidentID2},
			repoReturns: &domain.LocationCheck{
				ID:                 "check-1",
				UserID:             validUserID,
				Lat:                55.755,
				Lon:                37.615,
				MatchedIncidentIds: []string{incidentID1, incidentID2},
				CreatedAt:          time.Now(),
			},
			expectErr: false,
		},
		{
			name:        "repo error",
			userID:      validUserID,
			lat:         55.755,
			lon:         37.615,
			matchedIDs:  []string{incidentID1},
			repoReturns: nil,
			repoErr:     errors.New("db save failed"),
			expectErr:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockIncidentRepo := new(MockIncidentRepo)
			mockLocationRepo := new(MockLocationRepo)
			mockRedis := new(MockRedisClient)

			service := NewLocationService(
				mockIncidentRepo,
				mockLocationRepo,
				mockRedis,
				"http://webhook.example.com",
			)

			mockLocationRepo.On("Create", mock.Anything, tc.userID, tc.lat, tc.lon, tc.matchedIDs).
				Return(tc.repoReturns, tc.repoErr)

			ctx := context.Background()
			check, err := service.SaveLocationCheck(ctx, tc.userID, tc.lat, tc.lon, tc.matchedIDs)

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.repoReturns, check)
			}

			mockLocationRepo.AssertExpectations(t)
		})
	}
}

func TestLocationService_EnqueueWebhook(t *testing.T) {
	validUserID := "123e4567-e89b-12d3-a456-426614174000"
	incidentID1 := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"

	testCases := []struct {
		name       string
		userID     string
		lat        float64
		lon        float64
		matchedIDs []string
		redisErr   error
		expectErr  bool
	}{
		{
			name:       "valid enqueue",
			userID:     validUserID,
			lat:        55.755,
			lon:        37.615,
			matchedIDs: []string{incidentID1},
			redisErr:   nil,
			expectErr:  false,
		},
		{
			name:       "redis error",
			userID:     validUserID,
			lat:        55.755,
			lon:        37.615,
			matchedIDs: []string{incidentID1},
			redisErr:   errors.New("redis down"),
			expectErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockIncidentRepo := new(MockIncidentRepo)
			mockLocationRepo := new(MockLocationRepo)
			mockRedis := new(MockRedisClient)

			service := NewLocationService(
				mockIncidentRepo,
				mockLocationRepo,
				mockRedis,
				"http://webhook.example.com",
			)

			mockRedis.On("RPush", mock.Anything, "webhook_queue", mock.Anything).
				Return(tc.redisErr)

			ctx := context.Background()
			err := service.EnqueueWebhook(ctx, tc.userID, tc.lat, tc.lon, tc.matchedIDs)

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockRedis.AssertExpectations(t)
		})
	}
}

func TestLocationService_GetStats(t *testing.T) {
	testCases := []struct {
		name           string
		windowMinutes  int
		repoCount      int
		repoErr        error
		expectedWindow int
		expectErr      bool
	}{
		{
			name:           "valid window",
			windowMinutes:  30,
			repoCount:      5,
			repoErr:        nil,
			expectedWindow: 30,
			expectErr:      false,
		},
		{
			name:           "zero window → defaults to 15",
			windowMinutes:  0,
			repoCount:      3,
			repoErr:        nil,
			expectedWindow: 15,
			expectErr:      false,
		},
		{
			name:           "negative window → defaults to 15",
			windowMinutes:  -5,
			repoCount:      2,
			repoErr:        nil,
			expectedWindow: 15,
			expectErr:      false,
		},
		{
			name:           "repo error",
			windowMinutes:  10,
			repoCount:      0,
			repoErr:        errors.New("db stats failed"),
			expectedWindow: 10,
			expectErr:      true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockIncidentRepo := new(MockIncidentRepo)
			mockLocationRepo := new(MockLocationRepo)
			mockRedis := new(MockRedisClient)

			service := NewLocationService(
				mockIncidentRepo,
				mockLocationRepo,
				mockRedis,
				"http://webhook.example.com",
			)

			mockLocationRepo.On("CountUniqueUsersInWindow", mock.Anything, tc.expectedWindow).
				Return(tc.repoCount, tc.repoErr)

			ctx := context.Background()
			count, err := service.GetStats(ctx, tc.windowMinutes)

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.repoCount, count)
			}

			mockLocationRepo.AssertExpectations(t)
		})
	}
}
