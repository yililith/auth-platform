package api

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/yililith/auth-platform/internal/config"
	"github.com/yililith/auth-platform/internal/middleware"
	"github.com/yililith/auth-platform/internal/response"
	"github.com/yililith/auth-platform/internal/service"
)

func NewRouter(cfg *config.Config, log *zap.Logger, healthSvc *service.HealthService) *gin.Engine {
	gin.SetMode(cfg.App.Mode)

	r := gin.New()
	r.Use(middleware.AccessLog(log), middleware.Recovery(log))

	r.NoRoute(func(c *gin.Context) {
		response.NotFound(c, "route not found")
	})

	healthHandler := NewHealthHandler(healthSvc)
	r.GET("/health", healthHandler.Check)

	api := r.Group("/api/v1")
	_ = api

	return r
}
