package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Vozhlak/geoalert/internal/domain"
	"github.com/Vozhlak/geoalert/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestIncidentHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validIncident := &domain.Incident{
		ID:          "inc-1",
		Title:       "Fire",
		Description: "Forest fire",
		Polygon:     [][]float64{{37.61, 55.75}, {37.62, 55.75}, {37.62, 55.76}, {37.61, 55.76}, {37.61, 55.75}},
		Active:      true,
		CreatedAt:   time.Now(),
	}

	testCases := []struct {
		name            string
		requestBody     string
		serviceIncident *domain.Incident
		serviceErr      error
		expectedStatus  int
	}{
		{
			name: "valid incident",
			requestBody: `{
				"title": "Fire",
				"description": "Forest fire",
				"polygon": [[37.61, 55.75], [37.62, 55.75], [37.62, 55.76], [37.61, 55.76], [37.61, 55.75]]
			}`,
			serviceIncident: validIncident,
			expectedStatus:  http.StatusCreated,
		},
		{
			name: "missing title",
			requestBody: `{
				"description": "Forest fire",
				"polygon": [[37.61, 55.75], [37.62, 55.75], [37.62, 55.76], [37.61, 55.76], [37.61, 55.75]]
			}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing polygon",
			requestBody: `{
				"title": "Fire",
				"description": "Forest fire"
			}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "service error",
			requestBody: `{
				"title": "Fire",
				"description": "Forest fire",
				"polygon": [[37.61, 55.75], [37.62, 55.75], [37.62, 55.76], [37.61, 55.76], [37.61, 55.75]]
			}`,
			serviceErr:     errors.New("db error"),
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockService := new(MockIncidentService)

			if tc.serviceErr == nil && tc.serviceIncident != nil {
				mockService.On("Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(tc.serviceIncident, tc.serviceErr)
			} else if tc.serviceErr != nil {
				mockService.On("Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return(nil, tc.serviceErr)
			}

			handler := NewIncidentHandler(mockService)
			router := gin.New()
			router.POST("/incidents", handler.Create)

			req := httptest.NewRequest("POST", "/incidents", bytes.NewBufferString(tc.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)

			if tc.expectedStatus == http.StatusCreated {
				var actual domain.Incident
				err := json.Unmarshal(w.Body.Bytes(), &actual)
				assert.NoError(t, err)

				assert.Equal(t, tc.serviceIncident.ID, actual.ID)
				assert.Equal(t, tc.serviceIncident.Title, actual.Title)
				assert.Equal(t, tc.serviceIncident.Description, actual.Description)
				assert.Equal(t, tc.serviceIncident.Polygon, actual.Polygon)
				assert.Equal(t, tc.serviceIncident.Active, actual.Active)
			}

			if tc.serviceErr == nil && tc.serviceIncident != nil {
				mockService.AssertExpectations(t)
			}
		})
	}
}

func TestIncidentHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)

	incidents := []domain.Incident{
		{ID: "inc-1", Title: "Fire", Active: true},
		{ID: "inc-2", Title: "Flood", Active: true},
	}

	testCases := []struct {
		name             string
		queryParams      string
		serviceIncidents []domain.Incident
		serviceErr       error
		expectedStatus   int
		expectedPage     int
		expectedLimit    int
	}{
		{
			name:             "default pagination",
			queryParams:      "",
			serviceIncidents: incidents,
			expectedStatus:   http.StatusOK,
			expectedPage:     1,
			expectedLimit:    20,
		},
		{
			name:             "custom pagination",
			queryParams:      "?page=2&limit=10",
			serviceIncidents: incidents,
			expectedStatus:   http.StatusOK,
			expectedPage:     2,
			expectedLimit:    10,
		},
		{
			name:             "page 0 → becomes 1",
			queryParams:      "?page=0&limit=20",
			serviceIncidents: incidents,
			expectedStatus:   http.StatusOK,
			expectedPage:     1,
			expectedLimit:    20,
		},
		{
			name:             "limit above max → becomes 100",
			queryParams:      "?page=1&limit=150",
			serviceIncidents: incidents,
			expectedStatus:   http.StatusOK,
			expectedPage:     1,
			expectedLimit:    100,
		},
		{
			name:           "service error",
			queryParams:    "",
			serviceErr:     errors.New("db error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockService := new(MockIncidentService)

			if tc.serviceErr == nil {
				mockService.On("List", mock.Anything, tc.expectedPage, tc.expectedLimit).
					Return(tc.serviceIncidents, tc.serviceErr)
			} else {
				mockService.On("List", mock.Anything, mock.Anything, mock.Anything).
					Return([]domain.Incident{}, tc.serviceErr)
			}

			handler := NewIncidentHandler(mockService)
			router := gin.New()
			router.GET("/incidents", handler.List)

			url := "/incidents" + tc.queryParams
			req := httptest.NewRequest("GET", url, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)

			if tc.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, float64(tc.expectedPage), response["page"])
				assert.Equal(t, float64(tc.expectedLimit), response["limit"])
			}

			if tc.serviceErr == nil {
				mockService.AssertExpectations(t)
			}
		})
	}
}

func TestIncidentHandler_GetByID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validIncident := &domain.Incident{
		ID:          "inc-1",
		Title:       "Fire",
		Description: "Forest fire",
		Active:      true,
		CreatedAt:   time.Now(),
	}

	testCases := []struct {
		name            string
		id              string
		serviceIncident *domain.Incident
		serviceErr      error
		expectedStatus  int
	}{
		{
			name:            "existing incident",
			id:              "inc-1",
			serviceIncident: validIncident,
			expectedStatus:  http.StatusOK,
		},
		{
			name:           "not found",
			id:             "non-existent",
			serviceErr:     service.ErrIncidentNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "service error",
			id:             "inc-1",
			serviceErr:     errors.New("db error"),
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockService := new(MockIncidentService)

			if tc.serviceErr == nil {
				mockService.On("GetByID", mock.Anything, tc.id).
					Return(tc.serviceIncident, tc.serviceErr)
			} else {
				mockService.On("GetByID", mock.Anything, tc.id).
					Return(nil, tc.serviceErr)
			}

			handler := NewIncidentHandler(mockService)
			router := gin.New()
			router.GET("/incidents/:id", handler.GetByID)

			req := httptest.NewRequest("GET", "/incidents/"+tc.id, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)

			if tc.expectedStatus == http.StatusCreated {
				var actual domain.Incident
				err := json.Unmarshal(w.Body.Bytes(), &actual)
				assert.NoError(t, err)

				assert.Equal(t, tc.serviceIncident.ID, actual.ID)
				assert.Equal(t, tc.serviceIncident.Title, actual.Title)
				assert.Equal(t, tc.serviceIncident.Description, actual.Description)
				assert.Equal(t, tc.serviceIncident.Polygon, actual.Polygon)
				assert.Equal(t, tc.serviceIncident.Active, actual.Active)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestIncidentHandler_Update(t *testing.T) {
	gin.SetMode(gin.TestMode)

	updatedIncident := &domain.Incident{
		ID:          "inc-1",
		Title:       "New Title",
		Description: "New Description",
		Active:      true,
		CreatedAt:   time.Now(),
	}

	testCases := []struct {
		name            string
		id              string
		requestBody     string
		serviceIncident *domain.Incident
		serviceErr      error
		expectedStatus  int
	}{
		{
			name: "valid update",
			id:   "inc-1",
			requestBody: `{
				"title": "New Title",
				"description": "New Description",
				"polygon": [[37.63, 55.75], [37.64, 55.75], [37.64, 55.76], [37.63, 55.76], [37.63, 55.75]]
			}`,
			serviceIncident: updatedIncident,
			expectedStatus:  http.StatusOK,
		},
		{
			name: "partial update",
			id:   "inc-1",
			requestBody: `{
				"title": "Partial Update"
			}`,
			serviceIncident: &domain.Incident{ID: "inc-1", Title: "Partial Update"},
			expectedStatus:  http.StatusOK,
		},
		{
			name:           "not found",
			id:             "non-existent",
			requestBody:    `{"title": "New"}`,
			serviceErr:     service.ErrIncidentNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "deactivated incident",
			id:             "inc-1",
			requestBody:    `{"title": "New"}`,
			serviceErr:     errors.New("cannot update deactivated incident"),
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "service error",
			id:             "inc-1",
			requestBody:    `{"title": "New"}`,
			serviceErr:     errors.New("db error"),
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockService := new(MockIncidentService)

			if tc.serviceErr == nil {
				mockService.On("Update", mock.Anything, tc.id, mock.Anything, mock.Anything, mock.Anything).
					Return(tc.serviceIncident, tc.serviceErr)
			} else {
				mockService.On("Update", mock.Anything, tc.id, mock.Anything, mock.Anything, mock.Anything).
					Return(nil, tc.serviceErr)
			}

			handler := NewIncidentHandler(mockService)
			router := gin.New()
			router.PUT("/incidents/:id", handler.Update)

			req := httptest.NewRequest("PUT", "/incidents/"+tc.id, bytes.NewBufferString(tc.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)

			if tc.expectedStatus == http.StatusOK {
				var actual domain.Incident
				err := json.Unmarshal(w.Body.Bytes(), &actual)
				assert.NoError(t, err)
				assert.Equal(t, tc.serviceIncident.Title, actual.Title)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestIncidentHandler_Deactivate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name           string
		id             string
		serviceErr     error
		expectedStatus int
	}{
		{
			name:           "valid deactivate",
			id:             "inc-1",
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "not found",
			id:             "non-existent",
			serviceErr:     service.ErrIncidentNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "service error",
			id:             "inc-1",
			serviceErr:     errors.New("db error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockService := new(MockIncidentService)

			if tc.serviceErr == nil {
				mockService.On("Deactivate", mock.Anything, tc.id).
					Return(tc.serviceErr)
			} else {
				mockService.On("Deactivate", mock.Anything, tc.id).
					Return(tc.serviceErr)
			}

			handler := NewIncidentHandler(mockService)
			router := gin.New()
			router.DELETE("/incidents/:id", handler.Deactivate)

			req := httptest.NewRequest("DELETE", "/incidents/"+tc.id, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}
