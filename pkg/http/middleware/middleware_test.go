package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestAPIKeyAuth(t *testing.T) {
	const validKey = "secret123"

	testCases := []struct {
		name           string
		apiKey         string
		expectStatus   int
		expectBodyJSON string
	}{
		{
			name:           "valid API key",
			apiKey:         validKey,
			expectStatus:   http.StatusOK,
			expectBodyJSON: "",
		},
		{
			name:           "invalid API key",
			apiKey:         "wrong-key",
			expectStatus:   http.StatusForbidden,
			expectBodyJSON: `{"error": "invalid API key"}`,
		},
		{
			name:           "missing API key",
			apiKey:         "",
			expectStatus:   http.StatusForbidden,
			expectBodyJSON: `{"error": "invalid API key"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			router := gin.New()
			router.Use(ApiKeyAuth(validKey))
			router.GET("/test", func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest("GET", "/test", nil)
			if tc.apiKey != "" {
				req.Header.Set("X-API-Key", tc.apiKey)
			}
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectStatus, w.Code)
			if tc.expectBodyJSON != "" {
				assert.JSONEq(t, tc.expectBodyJSON, w.Body.String())
			}
		})
	}
}

func TestRequestID(t *testing.T) {
	testCases := []struct {
		name           string
		requestID      string
		expectCustomID bool
		expectNonEmpty bool
	}{
		{
			name:           "with X-Request-ID header",
			requestID:      "custom-id-123",
			expectCustomID: true,
		},
		{
			name:           "without X-Request-ID header",
			requestID:      "",
			expectNonEmpty: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			router := gin.New()
			router.Use(RequestID())
			router.GET("/test", func(c *gin.Context) {
				id := RequestIDFromContext(c.Request.Context())
				c.Header("X-Returned-ID", id)
				c.Status(http.StatusOK)
				// Проверим, что ID доступен в контексте
				if id == "" {
					c.AbortWithStatus(http.StatusInternalServerError)
				}
			})

			req := httptest.NewRequest("GET", "/test", nil)
			if tc.requestID != "" {
				req.Header.Set("X-Request-ID", tc.requestID)
			}
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			returnedID := w.Header().Get("X-Returned-ID")
			headerID := w.Header().Get("X-Request-ID")

			if tc.expectCustomID {
				assert.Equal(t, tc.requestID, returnedID)
				assert.Equal(t, tc.requestID, headerID)
			}
			if tc.expectNonEmpty {
				assert.NotEmpty(t, returnedID)
				assert.NotEmpty(t, headerID)
				assert.Equal(t, returnedID, headerID)
			}
			assert.Equal(t, http.StatusOK, w.Code)
		})
	}
}

func TestRequestIDFromContext(t *testing.T) {
	ctx := context.Background()

	// Без значения
	assert.Empty(t, RequestIDFromContext(ctx))

	// С корректным значением
	ctxWithValue := context.WithValue(ctx, RequestIDKey, "test-id")
	assert.Equal(t, "test-id", RequestIDFromContext(ctxWithValue))

	// С некорректным типом значения
	ctxWithWrongType := context.WithValue(ctx, RequestIDKey, 123)
	assert.Empty(t, RequestIDFromContext(ctxWithWrongType))
}

func TestSlogLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(SlogLogger(logger))
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})

	req := httptest.NewRequest("GET", "/test?foo=bar", nil)
	req.Header.Set("User-Agent", "test-agent")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	logOutput := buf.String()
	assert.Contains(t, logOutput, `"method":"GET"`)
	assert.Contains(t, logOutput, `"path":"/test"`)
	assert.Contains(t, logOutput, `"query":"foo=bar"`)
	assert.Contains(t, logOutput, `"status":201`)
	assert.Contains(t, logOutput, `"user_agent":"test-agent"`)
	assert.Contains(t, logOutput, `"msg":"request completed"`)
	assert.Contains(t, logOutput, `"request_id":"`)
}

func TestSlogLogger_NilLogger(t *testing.T) {
	var logger *slog.Logger // nil

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(SlogLogger(logger))
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// Этот вызов не должен вызывать панику
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
