package testutil

import (
	"database/sql"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	testDB *sql.DB
	once   sync.Once
	dbURL  = "postgres://geoalert:geoalert@localhost:5433/geoalert?sslmode=disable"
)

// TestDB возвращает общий экземпляр тестовой БД
func TestDB(t *testing.T) *sql.DB {
	once.Do(func() {
		var err error
		testDB, err = sql.Open("pgx", dbURL)
		require.NoError(t, err)
		require.NoError(t, testDB.Ping())
	})
	return testDB
}

// ResetDB очищает данные в тестовой БД
func ResetDB(t *testing.T) {
	db := TestDB(t)
	_, err := db.Exec(`
		TRUNCATE TABLE incidents, location_checks 
		RESTART IDENTITY 
		CASCADE;
	`)
	require.NoError(t, err)
}
