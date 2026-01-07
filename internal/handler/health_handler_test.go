package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Vozhlak/geoalert/internal/testutil"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestHealthHandler_Check_Integration(t *testing.T) {
	db := testutil.TestDB(t)
	redisClient := testutil.TestRedis(t)

	handler := NewHealthHandler(db, redisClient)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/health", handler.Check)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	expected := map[string]interface{}{
		"status": "OK",
		"db":     true,
		"redis":  true,
	}

	var actual map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &actual)
	assert.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestHealthHandler_Check_DBDown(t *testing.T) {
	// Создаём "битую" БД (неверный порт)
	badDB, err := sql.Open("pgx", "postgres://geoalert:geoalert@localhost:9999/geoalert?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}

	redisClient := testutil.TestRedis(t)

	handler := NewHealthHandler(badDB, redisClient)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/health", handler.Check)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)

	var actual map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &actual)
	assert.NoError(t, err)
	assert.Equal(t, false, actual["db"])
	assert.Equal(t, true, actual["redis"])
}

func TestHealthHandler_Check_RedisDown(t *testing.T) {
	db := testutil.TestDB(t)

	// Создаём "битый" Redis (неверный порт)
	badRedis := redis.NewClient(&redis.Options{
		Addr: "localhost:9999",
	})

	handler := NewHealthHandler(db, badRedis)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/health", handler.Check)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)

	var actual map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &actual)
	assert.NoError(t, err)
	assert.Equal(t, true, actual["db"])
	assert.Equal(t, false, actual["redis"])
}
