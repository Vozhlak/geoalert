package pg

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/Vozhlak/geoalert/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIncidentRepository_Create(t *testing.T) {
	testDB := testutil.TestDB(t)
	repo := NewIncidentRepository(testDB)

	testCases := []struct {
		name        string
		title       string
		description string
		polygon     [][]float64
		expectErr   bool
	}{
		{
			name:        "valid incident",
			title:       "Fire zone",
			description: "Near forest",
			polygon: [][]float64{
				{37.61, 55.75},
				{37.62, 55.75},
				{37.62, 55.76},
				{37.61, 55.76},
				{37.61, 55.75},
			},
			expectErr: false,
		},
		{
			name:        "empty title",
			title:       "",
			description: "desc",
			polygon: [][]float64{
				{37.61, 55.75},
				{37.62, 55.75},
				{37.62, 55.76},
				{37.61, 55.76},
				{37.61, 55.75},
			},
			expectErr: false,
		},
		{
			name:        "invalid polygon - not closed",
			title:       "Bad zone",
			description: "Open ring",
			polygon: [][]float64{
				{37.61, 55.75},
				{37.62, 55.75},
				{37.62, 55.76},
				{37.61, 55.76},
			},
			expectErr: true,
		},
		{
			name:        "invalid polygon - too few points",
			title:       "Tiny zone",
			description: "2 points",
			polygon: [][]float64{
				{37.61, 55.75},
				{37.62, 55.75},
			},
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.ResetDB(t)

			ctx := context.Background()

			incident, err := repo.Create(ctx, tc.title, tc.description, tc.polygon)

			if tc.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, incident.ID)
				assert.Equal(t, tc.title, incident.Title)
				assert.Equal(t, tc.description, incident.Description)
				assert.Len(t, incident.Polygon, len(tc.polygon))
				assert.True(t, incident.Active)
			}
		})
	}
}

func TestIncidentRepository_GetById(t *testing.T) {
	testDB := testutil.TestDB(t)
	repo := NewIncidentRepository(testDB)
	ctx := context.Background()

	created, err := repo.Create(ctx, "test", "desc", [][]float64{
		{37.61, 55.75},
		{37.62, 55.75},
		{37.62, 55.76},
		{37.61, 55.76},
		{37.61, 55.75},
	})
	require.NoError(t, err)

	testCases := []struct {
		name      string
		id        string
		expectErr bool
	}{
		{
			name:      "existing incident",
			id:        created.ID,
			expectErr: false,
		},
		{
			name:      "non-existing incident",
			id:        "00000000-0000-0000-0000-000000000000",
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			incident, err := repo.GetById(ctx, tc.id)

			if tc.expectErr {
				require.Error(t, err)
				assert.True(t, errors.Is(err, sql.ErrNoRows) || err.Error() == "parse geojson for incident not-a-uuid: invalid UUID")
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.id, incident.ID)
				assert.Equal(t, "test", incident.Title)
			}
		})
	}
}

func TestIncidentRepository_ListActiveWithPagination(t *testing.T) {
	testDB := testutil.TestDB(t)
	repo := NewIncidentRepository(testDB)

	ctx := context.Background()

	testutil.ResetDB(t)

	for i := 0; i < 5; i++ {
		_, err := repo.Create(ctx, "test"+string(rune('A'+i)), "desc", [][]float64{
			{37.61, 55.75},
			{37.62, 55.75},
			{37.62, 55.76},
			{37.61, 55.76},
			{37.61, 55.75},
		})
		require.NoError(t, err)
	}

	testCases := []struct {
		name      string
		page      int
		limit     int
		expectLen int
		expectErr bool
	}{
		{
			name:      "first page, limit 2",
			page:      1,
			limit:     2,
			expectLen: 2,
		},
		{
			name:      "second page, limit 2",
			page:      2,
			limit:     2,
			expectLen: 2,
		},
		{
			name:      "third page, limit 2",
			page:      3,
			limit:     2,
			expectLen: 1,
		},
		{
			name:      "page 0 → should be 1",
			page:      0,
			limit:     10,
			expectLen: 5,
		},
		{
			name:      "limit above max (100)",
			page:      1,
			limit:     150,
			expectLen: 5,
		},
		{
			name:      "empty result",
			page:      100,
			limit:     10,
			expectLen: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			incidents, err := repo.ListActiveWithPagination(ctx, tc.page, tc.limit)

			if tc.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Len(t, incidents, tc.expectLen)

				// Проверяем, что все активны
				for _, inc := range incidents {
					assert.True(t, inc.Active)
				}
			}
		})
	}
}

func TestIncidentRepository_FindContainedIncidents(t *testing.T) {
	testDB := testutil.TestDB(t)
	repo := NewIncidentRepository(testDB)

	testCases := []struct {
		name      string
		lat       float64
		lon       float64
		expectLen int
	}{
		{
			name:      "inside the zone",
			lat:       55.755,
			lon:       37.615,
			expectLen: 1,
		},
		{
			name:      "on the vertex",
			lat:       55.75,
			lon:       37.61,
			expectLen: 1,
		},
		{
			name:      "outside the zone",
			lat:       55.8,
			lon:       38.0,
			expectLen: 0,
		},
		{
			name:      "invalid coordinates (lat out of range)",
			lat:       100.0,
			lon:       37.615,
			expectLen: 0, // PostGIS не вернёт ошибку, но ST_Intersects — false
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.ResetDB(t)
			ctx := context.Background()

			_, err := repo.Create(ctx, "danger zone", "central", [][]float64{
				{37.61, 55.75},
				{37.62, 55.75},
				{37.62, 55.76},
				{37.61, 55.76},
				{37.61, 55.75},
			})
			require.NoError(t, err)

			incidents, err := repo.FindContainedIncidents(ctx, tc.lat, tc.lon)

			// Примечание: PostGIS не падает на координатах вне [-180,180]/[-90,90],
			// но ST_Intersects вернёт false
			require.NoError(t, err)
			assert.Len(t, incidents, tc.expectLen)
			for _, inc := range incidents {
				assert.True(t, inc.Active)
			}
		})
	}
}

func TestIncidentRepository_Deactivate(t *testing.T) {
	testDB := testutil.TestDB(t)

	repo := NewIncidentRepository(testDB)
	ctx := context.Background()

	testutil.ResetDB(t)

	created, err := repo.Create(ctx, "to deactivate", "desc", [][]float64{
		{37.61, 55.75},
		{37.62, 55.75},
		{37.62, 55.76},
		{37.61, 55.76},
		{37.61, 55.75},
	})
	require.NoError(t, err)

	testCases := []struct {
		name      string
		id        string
		expectErr bool
	}{
		{
			name:      "deactivate existing active incident",
			id:        created.ID,
			expectErr: false,
		},
		{
			name:      "deactivate already deactivated",
			id:        created.ID, // повторно
			expectErr: true,       // sql.ErrNoRows
		},
		{
			name:      "deactivate non-existing",
			id:        "00000000-0000-0000-0000-000000000000",
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := repo.Deactivate(ctx, tc.id)

			if tc.expectErr {
				require.Error(t, err)
				assert.True(t, errors.Is(err, sql.ErrNoRows))
			} else {
				require.NoError(t, err)

				// Проверяем, что инцидент теперь неактивен
				inc, err := repo.GetById(ctx, tc.id)
				require.NoError(t, err)
				assert.False(t, inc.Active)
			}
		})
	}
}

func createIncident(t *testing.T, ctx context.Context, repo *IncidentRepository) string {
	created, err := repo.Create(ctx, "old title", "old desc", [][]float64{
		{37.61, 55.75},
		{37.62, 55.75},
		{37.62, 55.76},
		{37.61, 55.76},
		{37.61, 55.75},
	})
	require.NoError(t, err)
	return created.ID
}

func TestIncidentRepository_Update(t *testing.T) {
	testDB := testutil.TestDB(t)
	repo := NewIncidentRepository(testDB)

	testCases := []struct {
		name       string
		setup      func(t *testing.T, ctx context.Context, repo *IncidentRepository) string
		newTitle   string
		newDesc    string
		newPolygon [][]float64
		expectErr  bool
	}{
		{
			name:       "valid update",
			setup:      createIncident,
			newTitle:   "new title",
			newDesc:    "new desc",
			newPolygon: [][]float64{{37.63, 55.75}, {37.64, 55.75}, {37.64, 55.76}, {37.63, 55.76}, {37.63, 55.75}},
			expectErr:  false,
		},
		{
			name: "update non-existing",
			setup: func(t *testing.T, ctx context.Context, repo *IncidentRepository) string {
				return "00000000-0000-0000-0000-000000000000"
			},
			newTitle:  "any",
			newDesc:   "any",
			expectErr: true,
		},
		{
			name:       "update with invalid polygon",
			setup:      createIncident,
			newTitle:   "bad poly",
			newDesc:    "invalid",
			newPolygon: [][]float64{{37.63, 55.75}, {37.64, 55.75}},
			expectErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.ResetDB(t)
			ctx := context.Background()

			id := tc.setup(t, ctx, repo)

			incident, err := repo.Update(ctx, id, tc.newTitle, tc.newDesc, tc.newPolygon)

			if tc.expectErr {
				require.Error(t, err)
				assert.True(t, errors.Is(err, sql.ErrNoRows) || err.Error() == "convert polygon to wkt: polygon must have at least 4 points")
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.newTitle, incident.Title)
				assert.Equal(t, tc.newDesc, incident.Description)
				assert.Len(t, incident.Polygon, len(tc.newPolygon))
				assert.True(t, incident.Active)
			}
		})
	}
}
