package pg

import (
	"context"
	"testing"
	"time"

	"github.com/Vozhlak/geoalert/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocationCheckRepository_Create(t *testing.T) {
	validUUID := "123e4567-e89b-12d3-a456-426614174000"
	anotherUUID := "456e1234-e89b-12d3-a456-426614174000"
	incidentID1 := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	incidentID2 := "09876543-21fe-dcba-9876-543210fedcba"

	testDB := testutil.TestDB(t)
	repo := NewLocationCheckRepository(testDB)

	testCases := []struct {
		name                string
		userID              string
		lat                 float64
		lon                 float64
		matchedIncidentIDs  []string
		expectErr           bool
		expectMatchedLength int
	}{
		{
			name:                "valid location check",
			userID:              validUUID,
			lat:                 55.755,
			lon:                 37.615,
			matchedIncidentIDs:  []string{incidentID1, incidentID2},
			expectErr:           false,
			expectMatchedLength: 2,
		},
		{
			name:                "empty matched incidents",
			userID:              anotherUUID,
			lat:                 55.75,
			lon:                 37.61,
			matchedIncidentIDs:  []string{},
			expectErr:           false,
			expectMatchedLength: 0,
		},
		{
			name:               "empty user ID",
			userID:             "",
			lat:                55.75,
			lon:                37.61,
			matchedIncidentIDs: []string{incidentID1},
			expectErr:          true,
		},
		{
			name:               "latitude out of range",
			userID:             validUUID,
			lat:                100.0, // > 90
			lon:                37.615,
			matchedIncidentIDs: []string{incidentID1},
			expectErr:          true,
		},
		{
			name:               "longitude out of range",
			userID:             validUUID,
			lat:                55.755,
			lon:                200.0, // > 180
			matchedIncidentIDs: []string{incidentID1},
			expectErr:          true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.ResetDB(t)

			ctx := context.Background()

			check, err := repo.Create(ctx, tc.userID, tc.lat, tc.lon, tc.matchedIncidentIDs)

			if tc.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, check.ID)
				assert.Equal(t, tc.userID, check.UserID)
				assert.Equal(t, tc.lat, check.Lat)
				assert.Equal(t, tc.lon, check.Lon)
				assert.Len(t, check.MatchedIncidentIds, tc.expectMatchedLength)
				if tc.expectMatchedLength > 0 {
					assert.Equal(t, tc.matchedIncidentIDs, check.MatchedIncidentIds)
				}
				assert.WithinDuration(t, time.Now(), check.CreatedAt, 10*time.Second)
			}
		})
	}
}

func TestLocationCheckRepository_CountUniqueUsersInWindow(t *testing.T) {
	userId1 := "123e4567-e89b-12d3-a456-426614174000"
	userId2 := "456e1234-e89b-12d3-a456-426614174000"
	incidentID1 := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	incidentID2 := "09876543-21fe-dcba-9876-543210fedcba"

	testDB := testutil.TestDB(t)

	repo := NewLocationCheckRepository(testDB)

	testCases := []struct {
		name          string
		windowMinutes int
		expectedCount int
		expectErr     bool
	}{
		{
			name:          "within 15 minutes",
			windowMinutes: 15,
			expectedCount: 2, // userID1 и userID2
		},
		{
			name:          "within 1 minute",
			windowMinutes: 1,
			expectedCount: 2, // записи только что созданы
		},
		{
			name:          "zero window",
			windowMinutes: 0,
			expectedCount: 0, // NOW() - 0 = NOW(), но записи созданы ДО NOW()
		},
		{
			name:          "negative window",
			windowMinutes: -5,
			expectedCount: 0, // интервал в будущем
		},
		{
			name:          "large window",
			windowMinutes: 1000,
			expectedCount: 2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.ResetDB(t)

			ctx := context.Background()

			_, err := repo.Create(ctx, userId1, 55.755, 37.615, []string{incidentID1})
			require.NoError(t, err)
			_, err = repo.Create(ctx, userId2, 55.756, 37.616, []string{incidentID1})
			require.NoError(t, err)
			_, err = repo.Create(ctx, userId1, 55.757, 37.617, []string{incidentID2}) // дубликат userId1
			require.NoError(t, err)

			count, err := repo.CountUniqueUsersInWindow(ctx, tc.windowMinutes)

			if tc.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.expectedCount, count)
			}
		})
	}
}
