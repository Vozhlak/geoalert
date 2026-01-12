package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Vozhlak/geoalert/internal/service"
	"github.com/gin-gonic/gin"
)

type IncidentHandler struct {
	service service.IncidentServiceInterface
}

func NewIncidentHandler(s service.IncidentServiceInterface) *IncidentHandler {
	return &IncidentHandler{
		service: s,
	}
}

type createIncidentRequest struct {
	Title       string      `json:"title" binding:"required"`
	Description string      `json:"description"`
	Polygon     [][]float64 `json:"polygon" binding:"required"`
}

type updateIncidentRequest struct {
	Title       *string     `json:"title"`
	Description *string     `json:"description"`
	Polygon     [][]float64 `json:"polygon"`
}

func (h *IncidentHandler) Create(c *gin.Context) {
	var req createIncidentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	incident, err := h.service.Create(ctx, req.Title, req.Description, req.Polygon)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, incident)
}

func (h *IncidentHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	ctx := c.Request.Context()

	incidents, err := h.service.List(ctx, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list incidents"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"incidents": incidents,
		"page":      page,
		"limit":     limit,
	})
}

func (h *IncidentHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	ctx := c.Request.Context()
	incident, err := h.service.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrIncidentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "internal error"})
		}
		return
	}

	c.JSON(http.StatusOK, incident)
}

func (h *IncidentHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req updateIncidentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	title := ""
	description := ""
	var coords [][]float64

	if req.Title != nil {
		title = *req.Title
	}
	if req.Description != nil {
		description = *req.Description
	}
	if len(req.Polygon) > 0 {
		coords = req.Polygon
	}

	ctx := c.Request.Context()
	updated, err := h.service.Update(ctx, id, title, description, coords)
	if err != nil {
		if errors.Is(err, service.ErrIncidentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else if strings.Contains(err.Error(), "cannot update deactivated incident") {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, updated)
}

func (h *IncidentHandler) Deactivate(c *gin.Context) {
	id := c.Param("id")
	ctx := c.Request.Context()
	err := h.service.Deactivate(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrIncidentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": service.ErrIncidentNotFound})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to deactivate"})
		}
		return
	}

	c.Status(http.StatusNoContent)
}
