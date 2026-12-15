package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"

	"github.com/yililith/auth-platform/internal/config"
	"github.com/yililith/auth-platform/internal/handler"
	"github.com/yililith/auth-platform/internal/middleware"
	"github.com/yililith/auth-platform/internal/response"
)

func New(cfg *config.Config, log *zap.Logger, db *sqlx.DB) *gin.Engine {
	gin.SetMode(cfg.App.Mode)

	r := gin.New()
	r.Use(middleware.AccessLog(log), middleware.Recovery(log))

	r.NoRoute(func(c *gin.Context) {
		response.NotFound(c, "route not found")
	})

	health := handler.NewHealthHandler(db)
	r.GET("/health", health.Check)

	api := r.Group("/api/v1")
	_ = api

	return r
}
