package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Vozhlak/geoalert/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestLocationHandler_CheckLocation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validIncidents := []domain.Incident{
		{ID: "inc-1", Title: "Fire", Description: "Forest fire"},
		{ID: "inc-2", Title: "Flood", Description: "River overflow"},
	}

	testCases := []struct {
		name             string
		requestBody      string
		serviceIncidents []domain.Incident
		serviceErr       error
		expectedStatus   int
		expectedBody     map[string]interface{}
	}{
		{
			name: "valid request with incidents",
			requestBody: `{
                "user_id": "123e4567-e89b-12d3-a456-426614174000",
                "lat": 55.755,
                "lon": 37.615
            }`,
			serviceIncidents: validIncidents,
			expectedStatus:   http.StatusOK,
			expectedBody: map[string]interface{}{
				"incidents": []interface{}{
					map[string]interface{}{"id": "inc-1", "title": "Fire", "description": "Forest fire"},
					map[string]interface{}{"id": "inc-2", "title": "Flood", "description": "River overflow"},
				},
			},
		},
		{
			name: "valid request no incidents",
			requestBody: `{
                "user_id": "123e4567-e89b-12d3-a456-426614174000",
                "lat": 55.8,
                "lon": 38.0
            }`,
			serviceIncidents: []domain.Incident{},
			expectedStatus:   http.StatusOK,
			expectedBody: map[string]interface{}{
				"incidents": []interface{}{},
			},
		},
		{
			name: "missing user_id",
			requestBody: `{
                "lat": 55.755,
                "lon": 37.615
            }`,
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error": "Key: 'checkLocationRequest.UserID' Error:Field validation for 'UserID' failed on the 'required' tag",
			},
		},
		{
			name: "invalid user_id format",
			requestBody: `{
                "user_id": "not-a-uuid",
                "lat": 55.755,
                "lon": 37.615
            }`,
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error": "Key: 'checkLocationRequest.UserID' Error:Field validation for 'UserID' failed on the 'uuid' tag",
			},
		},
		{
			name: "missing lat",
			requestBody: `{
                "user_id": "123e4567-e89b-12d3-a456-426614174000",
                "lon": 37.615
            }`,
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error": "Key: 'checkLocationRequest.Lat' Error:Field validation for 'Lat' failed on the 'required' tag",
			},
		},
		{
			name: "service error",
			requestBody: `{
                "user_id": "123e4567-e89b-12d3-a456-426614174000",
                "lat": 55.755,
                "lon": 37.615
            }`,
			serviceErr:     errors.New("service error"),
			expectedStatus: http.StatusInternalServerError,
			expectedBody: map[string]interface{}{
				"error": "internal error",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan struct{}, 2)

			mockService := new(MockLocationService)

			shouldWait := tc.expectedStatus == http.StatusOK && len(tc.serviceIncidents) > 0

			if shouldWait {
				mockService.On("SaveLocationCheck", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(&domain.LocationCheck{}, nil).
					Once().
					Run(func(args mock.Arguments) { done <- struct{}{} })
				mockService.On("EnqueueWebhook", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(nil).
					Once().
					Run(func(args mock.Arguments) { done <- struct{}{} })
			} else {
				mockService.On("SaveLocationCheck", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(&domain.LocationCheck{}, nil).Maybe()
				mockService.On("EnqueueWebhook", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(nil).Maybe()
			}

			if tc.expectedStatus == http.StatusOK || tc.expectedStatus == http.StatusInternalServerError {
				if tc.serviceErr == nil {
					mockService.On("FindIncidentsContaining", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
						Return(tc.serviceIncidents, tc.serviceErr)
				} else {
					mockService.On("FindIncidentsContaining", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
						Return([]domain.Incident{}, tc.serviceErr)
				}
			}

			handler := NewLocationHandler(mockService)
			router := gin.New()
			router.POST("/location/check", handler.CheckLocation)

			req := httptest.NewRequest("POST", "/location/check", bytes.NewBufferString(tc.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)

			if tc.expectedBody != nil {
				var actual map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &actual)
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedBody, actual)
			}

			if shouldWait {
				<-done // SaveLocationCheck
				<-done // EnqueueWebhook
			}

			if tc.expectedStatus == http.StatusOK || tc.expectedStatus == http.StatusInternalServerError {
				mockService.AssertExpectations(t)
			}
		})
	}
}

func TestLocationHandler_GetStats(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name           string
		queryParam     string
		serviceCount   int
		serviceErr     error
		expectedStatus int
		expectedBody   map[string]interface{}
		expectedWindow int
	}{
		{
			name:           "valid window",
			queryParam:     "15",
			serviceCount:   42,
			expectedStatus: http.StatusOK,
			expectedBody:   map[string]interface{}{"user_count": 42.0},
			expectedWindow: 15,
		},
		{
			name:           "default window (no param)",
			queryParam:     "",
			serviceCount:   24,
			expectedStatus: http.StatusOK,
			expectedBody:   map[string]interface{}{"user_count": 24.0},
			expectedWindow: 15,
		},
		{
			name:           "invalid window (non-numeric)",
			queryParam:     "abc",
			serviceCount:   24,
			expectedStatus: http.StatusOK,
			expectedBody:   map[string]interface{}{"user_count": 24.0},
			expectedWindow: 15,
		},
		{
			name:           "negative window",
			queryParam:     "-5",
			serviceCount:   24,
			expectedStatus: http.StatusOK,
			expectedBody:   map[string]interface{}{"user_count": 24.0},
			expectedWindow: 15,
		},
		{
			name:           "service error",
			queryParam:     "15",
			serviceErr:     errors.New("stats error"),
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   map[string]interface{}{"error": "failed to get stats"},
			expectedWindow: 15,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockService := new(MockLocationService)

			if tc.serviceErr == nil {
				mockService.On("GetStats", mock.Anything, tc.expectedWindow).
					Return(tc.serviceCount, tc.serviceErr)
			} else {
				mockService.On("GetStats", mock.Anything, tc.expectedWindow).
					Return(0, tc.serviceErr)
			}

			handler := NewLocationHandler(mockService)
			router := gin.New()
			router.GET("/location/stats", handler.GetStats)

			url := "/location/stats"
			if tc.queryParam != "" {
				url += "?window=" + tc.queryParam
			}

			req := httptest.NewRequest("GET", url, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)

			if tc.expectedBody != nil {
				var actual map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &actual)
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedBody, actual)
			}

			mockService.AssertExpectations(t)
		})
	}
}
