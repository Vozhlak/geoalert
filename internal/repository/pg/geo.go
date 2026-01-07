package pg

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

func parseGeoJSONToPolygon(geoJSON string) ([][]float64, error) {
	if geoJSON == "" {
		return nil, errors.New("empty geojson")
	}

	var geom struct {
		Type        string        `json:"type"`
		Coordinates [][][]float64 `json:"coordinates"`
	}

	if err := json.Unmarshal([]byte(geoJSON), &geom); err != nil {
		return nil, err
	}

	if geom.Type != "Polygon" {
		return nil, errors.New("expected Polygon")
	}

	if len(geom.Coordinates) == 0 || len(geom.Coordinates[0]) == 0 {
		return nil, errors.New("empty coordinates")
	}

	// GeoJSON: coordinates = [ [ [lon,lat], [lon,lat], ... ] ]
	// Берём внешнее кольцо
	return geom.Coordinates[0], nil
}

func polygonToWKT(polygon [][]float64) (string, error) {
	if len(polygon) < 4 {
		return "", errors.New("polygon must have at least 4 points")
	}

	// Проверяем замкнутость
	first := polygon[0]
	last := polygon[len(polygon)-1]
	if first[0] != last[0] || first[1] != last[1] {
		return "", errors.New("polygon must be closed")
	}

	var points []string
	for _, pt := range polygon {
		if len(pt) != 2 {
			return "", errors.New("each point must have 2 coordinates")
		}
		lon, lat := pt[0], pt[1]
		if lon < -180 || lon > 180 || lat < -90 || lat > 90 {
			return "", errors.New("coordinates out of range")
		}
		points = append(points, fmt.Sprintf("%f %f", lon, lat))
	}

	return fmt.Sprintf("POLYGON((%s))", strings.Join(points, ", ")), nil
}
