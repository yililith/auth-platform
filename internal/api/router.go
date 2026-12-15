package api

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/yililith/auth-platform/internal/config"
	"github.com/yililith/auth-platform/internal/middleware"
	"github.com/yililith/auth-platform/internal/response"
	"github.com/yililith/auth-platform/internal/service"
)

var (
	authRouterGroup   = make([]func(r *gin.RouterGroup), 0)
	noAuthRouterGroup = make([]func(r *gin.RouterGroup), 0)
)

// NewRouter 创建 Gin 引擎并注册全局中间件与路由。
func NewRouter(cfg *config.Config, log *zap.Logger, healthSvc *service.HealthService) *gin.Engine {
	// 第一步：根据配置设置 Gin 运行模式（debug/release/test）。
	gin.SetMode(cfg.App.Mode)

	// 第二步：使用无默认中间件的引擎，并挂载访问日志与 panic 恢复中间件。
	r := gin.New()
	r.Use(middleware.AccessLog(log), middleware.Recovery(log))

	// 第三步：统一未匹配路由的 404 返回结构。
	r.NoRoute(func(c *gin.Context) {
		response.NotFound(c, "route not found")
	})

	// 第四步：注册健康检查路由。
	healthHandler := NewHealthHandler(healthSvc)
	r.GET("/health", healthHandler.Check)

	// 第五步：注册认证路由和非认证路由，分别挂载到 /api/v1/auth 和 /api/v1 路径下。
	authRouter(r)
	noAuthRouter(r)

	// 第六步：打印所有注册的路由，方便调试。
	printRoutes(r, log)

	return r
}

func printRoutes(r *gin.Engine, log *zap.Logger) {
	routes := r.Routes()
	for _, route := range routes {
		log.Info("route", zap.String("path", route.Path), zap.String("method", route.Method))
	}
}

// authRouter 注册认证相关路由。
func authRouter(r *gin.Engine) {
	group := r.Group("/api/v1/auth")
	// 注册认证相关路由
	for _, router := range authRouterGroup {
		router(group)
	}
}

// noAuthRouter 注册无需认证的路由。
func noAuthRouter(r *gin.Engine) {
	group := r.Group("/api/v1")
	// 注册无需认证的路由
	for _, router := range noAuthRouterGroup {
		router(group)
	}
}
