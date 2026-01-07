package pg

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseGeoJSONToPolygon(t *testing.T) {
	testCases := []struct {
		name     string
		geoJSON  string
		expected [][]float64
		wantErr  bool
	}{
		{
			name:    "valid polygon",
			geoJSON: `{"type":"Polygon","coordinates":[[[37.61,55.75],[37.62,55.75],[37.62,55.76],[37.61,55.76],[37.61,55.75]]]}`,
			expected: [][]float64{
				{37.61, 55.75},
				{37.62, 55.75},
				{37.62, 55.76},
				{37.61, 55.76},
				{37.61, 55.75},
			},
			wantErr: false,
		},
		{
			name:    "empty geojson",
			geoJSON: "",
			wantErr: true,
		},
		{
			name:    "not a polygon",
			geoJSON: `{"type":"Point","coordinates":[37.61,55.75]}`,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			polygon, err := parseGeoJSONToPolygon(tc.geoJSON)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, polygon)
			}
		})
	}
}

func TestPolygonToWKT(t *testing.T) {
	testCases := []struct {
		name     string
		polygon  [][]float64
		expected string
		wantErr  bool
	}{
		{
			name: "valid closed polygon",
			polygon: [][]float64{
				{37.61, 55.75},
				{37.62, 55.75},
				{37.62, 55.76},
				{37.61, 55.76},
				{37.61, 55.75},
			},
			expected: "POLYGON((37.610000 55.750000, 37.620000 55.750000, 37.620000 55.760000, 37.610000 55.760000, 37.610000 55.750000))",
			wantErr:  false,
		},
		{
			name: "not enough points",
			polygon: [][]float64{
				{37.61, 55.75},
				{37.62, 55.75},
			},
			wantErr: true,
		},
		{
			name: "not closed",
			polygon: [][]float64{
				{37.61, 55.75},
				{37.62, 55.75},
				{37.62, 55.76},
				{37.61, 55.76},
			},
			wantErr: true,
		},
		{
			name: "out of range coordinates",
			polygon: [][]float64{
				{200.0, 55.75},
				{201.0, 55.75},
				{201.0, 55.76},
				{200.0, 55.76},
				{200.0, 55.75},
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			wkt, err := polygonToWKT(tc.polygon)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, wkt)
			}
		})
	}
}
