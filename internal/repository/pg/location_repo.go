package pg

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/Vozhlak/geoalert/internal/domain"
	"github.com/lib/pq"
)

type LocationCheckRepository struct {
	db *sql.DB
}

func NewLocationCheckRepository(db *sql.DB) *LocationCheckRepository {
	return &LocationCheckRepository{
		db: db,
	}
}

func (r *LocationCheckRepository) Create(ctx context.Context, userID string, lat, lon float64, matchedIncidentIDs []string) (*domain.LocationCheck, error) {
	wktPoint := fmt.Sprintf("POINT(%f %f)", lon, lat)
	query := `
		INSERT INTO location_checks (user_id, lat, lon, point, matched_incidents)
		VALUES ($1, $2, $3, ST_GeogFromText($4), $5)
		RETURNING id, user_id, lat, lon, matched_incidents, created_at
	`

	var check domain.LocationCheck
	err := r.db.QueryRowContext(ctx, query,
		userID, lat, lon, wktPoint, pq.Array(matchedIncidentIDs),
	).Scan(&check.ID, &check.UserID, &check.Lat, &check.Lon, pq.Array(&check.MatchedIncidentIds), &check.CreatedAt)

	if err != nil {
		slog.Error("failed to save location check", "user_id", userID, "error", err)
		return nil, fmt.Errorf("create location check: %w", err)
	}

	return &check, nil
}

func (r *LocationCheckRepository) CountUniqueUsersInWindow(ctx context.Context, windowMinutes int) (int, error) {
	query := `
		SELECT COUNT(DISTINCT user_id)
		FROM location_checks
		WHERE created_at > NOW() - INTERVAL '1 minute' * $1
	`

	var count int
	err := r.db.QueryRowContext(ctx, query, windowMinutes).Scan(&count)
	if err != nil {
		slog.Error("failed to count unique users", "window", windowMinutes, "error", err)
		return 0, fmt.Errorf("count unique users: %w", err)
	}

	return count, nil
}
