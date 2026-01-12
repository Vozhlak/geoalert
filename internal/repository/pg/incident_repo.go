package pg

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Vozhlak/geoalert/internal/domain"
)

type IncidentRepository struct {
	db *sql.DB
}

func NewIncidentRepository(db *sql.DB) *IncidentRepository {
	return &IncidentRepository{
		db: db,
	}
}

func (r *IncidentRepository) Create(ctx context.Context, title, description string, polygon [][]float64) (*domain.Incident, error) {
	wkt, err := polygonToWKT(polygon)
	if err != nil {
		return nil, fmt.Errorf("convert polygon to wkt: %w", err)
	}

	query := `
		INSERT INTO incidents (title, description, geog)
		VALUES ($1, $2, ST_GeogFromText($3))
		RETURNING id, title, description, ST_AsGeoJSON(geog) AS geo_json, active, created_at
	`

	var (
		idStr     string
		desc      string
		geoJSON   string
		active    bool
		createdAt time.Time
	)

	err = r.db.QueryRowContext(ctx, query, title, description, wkt).
		Scan(&idStr, &title, &desc, &geoJSON, &active, &createdAt)
	if err != nil {
		slog.Error("failed to create incident", "error", err)
		return nil, fmt.Errorf("create incident: %w", err)
	}

	parsedPolygon, err := parseGeoJSONToPolygon(geoJSON)
	if err != nil {
		return nil, fmt.Errorf("parse geojson after create: %w", err)
	}

	return &domain.Incident{
		ID:          idStr,
		Title:       title,
		Description: desc,
		Polygon:     parsedPolygon,
		Active:      active,
		CreatedAt:   createdAt,
	}, nil
}

func (r *IncidentRepository) ListActiveWithPagination(ctx context.Context, page, limit int) ([]domain.Incident, error) {
	if page < 1 {
		page = 1
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	query := `
		SELECT id, title, description, ST_AsGeoJSON(geog) AS geo_json, active, created_at
		FROM incidents
		WHERE active = true
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		slog.Error("failed to list active incidents", "error", err)
		return nil, fmt.Errorf("list active: %w", err)
	}
	defer rows.Close()

	var incidents []domain.Incident
	for rows.Next() {
		var (
			idStr     string
			title     string
			desc      string
			geoJSON   string
			active    bool
			createdAt time.Time
		)

		if err = rows.Scan(&idStr, &title, &desc, &geoJSON, &active, &createdAt); err != nil {
			return nil, err
		}

		polygon, err := parseGeoJSONToPolygon(geoJSON)
		if err != nil {
			slog.Warn("failed to parse geojson in list", "id", idStr, "error", err)
			continue
		}

		incidents = append(incidents, domain.Incident{
			ID:          idStr,
			Title:       title,
			Description: desc,
			Polygon:     polygon,
			Active:      active,
			CreatedAt:   createdAt,
		})
	}

	return incidents, nil
}

func (r *IncidentRepository) FindContainedIncidents(ctx context.Context, lat, lon float64) ([]domain.Incident, error) {
	wktPoint := fmt.Sprintf("POINT(%f %f)", lon, lat) // PostGIS: долгота, широта!

	query := `
		SELECT id, title, description, ST_AsGeoJSON(geog), active, created_at
		FROM incidents
		WHERE active = true
		AND ST_Intersects(geog, ST_GeogFromText($1))
	`

	rows, err := r.db.QueryContext(ctx, query, wktPoint)
	if err != nil {
		slog.Error("failed to find contained incidents", "lat", lat, "lon", lon, "error", err)
		return nil, fmt.Errorf("find contained: %w", err)
	}
	defer rows.Close()

	var incidents []domain.Incident
	for rows.Next() {
		var (
			idStr     string
			title     string
			desc      string
			geoJSON   string
			active    bool
			createdAt time.Time
		)

		if err = rows.Scan(&idStr, &title, &desc, &geoJSON, &active, &createdAt); err != nil {
			return nil, err
		}

		polygon, err := parseGeoJSONToPolygon(geoJSON)
		if err != nil {
			slog.Warn("failed to parse geojson in find", "id", idStr, "error", err)
			continue
		}

		incidents = append(incidents, domain.Incident{
			ID:          idStr,
			Title:       title,
			Description: desc,
			Polygon:     polygon,
			Active:      active,
			CreatedAt:   createdAt,
		})
	}

	return incidents, nil
}

func (r *IncidentRepository) Deactivate(ctx context.Context, id string) error {
	query := `
		UPDATE incidents
		SET active = false, deactivated_at = NOW()
		WHERE id = $1 AND active = true
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		slog.Error("failed to deactivate incident", "id", id, "error", err)
		return fmt.Errorf("deactivate: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *IncidentRepository) GetById(ctx context.Context, id string) (*domain.Incident, error) {
	query := `
		SELECT id, title, description, ST_AsGeoJSON(geog) AS geo_json, active, created_at
		FROM incidents
		WHERE id = $1
	`

	var (
		idStr     string
		title     string
		desc      string
		geoJSON   string
		active    bool
		createdAt time.Time
	)

	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&idStr, &title, &desc, &geoJSON, &active, &createdAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		slog.Error("failed to get incident by id", "id", id, "error", err)
		return nil, fmt.Errorf("get by id: %w", err)
	}

	polygon, err := parseGeoJSONToPolygon(geoJSON)
	if err != nil {
		return nil, fmt.Errorf("parse geojson for incident %s: %w", id, err)
	}

	return &domain.Incident{
		ID:          idStr,
		Title:       title,
		Description: desc,
		Polygon:     polygon,
		Active:      active,
		CreatedAt:   createdAt,
	}, nil
}

func (r *IncidentRepository) Update(ctx context.Context, id, title, description string, polygon [][]float64) (*domain.Incident, error) {
	wkt, err := polygonToWKT(polygon)
	if err != nil {
		return nil, fmt.Errorf("convert polygon to wkt: %w", err)
	}

	query := `
		UPDATE incidents
		SET title = $1, description = $2, geog = ST_GeogFromText($3), created_at = NOW()
		WHERE id = $4 AND active = true
		RETURNING id, title, description, ST_AsGeoJSON(geog) AS geo_json, active, created_at
	`

	var (
		idStr     string
		newTitle  string
		newDesc   string
		geoJSON   string
		active    bool
		createdAt time.Time
	)

	err = r.db.QueryRowContext(ctx, query, title, description, wkt, id).
		Scan(&idStr, &newTitle, &newDesc, &geoJSON, &active, &createdAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		slog.Error("failed to update incident", "id", id, "error", err)
		return nil, fmt.Errorf("update incident: %w", err)
	}

	parsedPolygon, err := parseGeoJSONToPolygon(geoJSON)
	if err != nil {
		return nil, fmt.Errorf("parse geojson after update: %w", err)
	}

	return &domain.Incident{
		ID:          idStr,
		Title:       newTitle,
		Description: newDesc,
		Polygon:     parsedPolygon,
		Active:      active,
		CreatedAt:   createdAt,
	}, nil
}
