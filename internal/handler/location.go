package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Vozhlak/geoalert/internal/service"
	"github.com/gin-gonic/gin"
)

type LocationHandler struct {
	service service.LocationServiceInterface
}

func NewLocationHandler(s service.LocationServiceInterface) *LocationHandler {
	return &LocationHandler{
		service: s,
	}
}

type checkLocationRequest struct {
	UserID string  `json:"user_id" binding:"required,uuid"`
	Lat    float64 `json:"lat" binding:"required"`
	Lon    float64 `json:"lon" binding:"required"`
}

func (h *LocationHandler) CheckLocation(c *gin.Context) {
	var req checkLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	incidents, err := h.service.FindIncidentsContaining(ctx, req.UserID, req.Lat, req.Lon)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	response := make([]gin.H, len(incidents))
	for i, inc := range incidents {
		response[i] = gin.H{
			"id":          inc.ID,
			"title":       inc.Title,
			"description": inc.Description,
		}
	}

	c.JSON(http.StatusOK, gin.H{"incidents": response})

	if len(incidents) > 0 {
		userID := req.UserID
		lat := req.Lat
		lon := req.Lon
		matchedIDs := make([]string, len(incidents))
		for i, inc := range incidents {
			matchedIDs[i] = inc.ID
		}

		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			// Сохраняем факт проверки
			_, err = h.service.SaveLocationCheck(bgCtx, userID, lat, lon, matchedIDs)
			if err != nil {
				slog.Error("failed to save location check", "user_id", userID, "error", err)
			}

			// Ставим задачу вебхука
			err = h.service.EnqueueWebhook(bgCtx, userID, lat, lon, matchedIDs)
			if err != nil {
				slog.Error("failed to enqueue webhook", "user_id", userID, "error", err)
			}
		}()
	}
}

func (h *LocationHandler) GetStats(c *gin.Context) {
	windowStr := c.DefaultQuery("window", "15")
	window, err := strconv.Atoi(windowStr)
	if err != nil || window <= 0 {
		window = 15
	}

	ctx := c.Request.Context()
	count, err := h.service.GetStats(ctx, window)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user_count": count})
}
