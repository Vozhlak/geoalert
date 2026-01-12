package app

import (
	"github.com/Vozhlak/geoalert/internal/handler"
	httpMiddlware "github.com/Vozhlak/geoalert/pkg/http/middleware"
	"github.com/gin-gonic/gin"
)

type RouterDeps struct {
	LocationHandler *handler.LocationHandler
	IncidentHandler *handler.IncidentHandler
	HealthHandler   *handler.HealthHandler
	OperatorApiKey  string
}

func RegisterRoutes(r *gin.Engine, deps RouterDeps) {
	api := r.Group("/api/v1")

	// Публичные эндпоинты
	api.GET("/system/health", deps.HealthHandler.Check)
	api.POST("/location/check", deps.LocationHandler.CheckLocation)
	api.GET("/incidents/stats", deps.LocationHandler.GetStats)

	// Защищённые эндпоинты
	incidents := api.Group("/incidents")
	incidents.Use(httpMiddlware.ApiKeyAuth(deps.OperatorApiKey))
	{
		incidents.POST("", deps.IncidentHandler.Create)
		incidents.GET("", deps.IncidentHandler.List)
		incidents.GET("/:id", deps.IncidentHandler.GetByID)
		incidents.PUT("/:id", deps.IncidentHandler.Update)
		incidents.DELETE("/:id", deps.IncidentHandler.Deactivate)
	}
}
