package api

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/yililith/auth-platform/internal/middleware"
	"github.com/yililith/auth-platform/internal/model"
	"github.com/yililith/auth-platform/internal/response"
)

var (
	authRouterGroup   = make([]func(r *gin.RouterGroup, global *model.Golbal), 0)
	noAuthRouterGroup = make([]func(r *gin.RouterGroup, global *model.Golbal), 0)
)

// NewRouter 创建 Gin 引擎并注册全局中间件与路由。
func NewRouter(global *model.Golbal) *gin.Engine {
	// 第一步：根据配置设置 Gin 运行模式（debug/release/test）。
	gin.SetMode(global.Config.App.Mode)

	// 第二步：使用无默认中间件的引擎，并挂载访问日志与 panic 恢复中间件。
	r := gin.New()
	r.Use(middleware.AccessLog(global.Logger), middleware.Recovery(global.Logger))

	// 第三步：统一未匹配路由的 404 返回结构。
	r.NoRoute(func(c *gin.Context) {
		response.NotFound(c, "route not found")
	})

	// 第四步：注册认证路由和非认证路由，分别挂载到 /api/v1/auth 和 /api/v1 路径下。
	authRouter(r, global)
	noAuthRouter(r, global)

	// 第五步：打印所有注册的路由，方便调试。
	printRoutes(r, global.Logger)

	return r
}

func printRoutes(r *gin.Engine, log *zap.Logger) {
	routes := r.Routes()
	for _, route := range routes {
		log.Info("route", zap.String("path", route.Path), zap.String("method", route.Method))
	}
}

// authRouter 注册认证相关路由。
func authRouter(r *gin.Engine, global *model.Golbal) {
	// 检查是否有认证路由
	if len(authRouterGroup) <= 0 {
		return
	}

	group := r.Group("/api/v1/auth")
	// 注册认证相关路由
	for _, router := range authRouterGroup {
		router(group, global)
	}
}

// noAuthRouter 注册无需认证的路由。
func noAuthRouter(r *gin.Engine, global *model.Golbal) {

	// 检查是否有无需认证的路由
	if len(noAuthRouterGroup) <= 0 {
		return
	}

	group := r.Group("/api/v1")
	// 注册无需认证的路由
	for _, router := range noAuthRouterGroup {
		router(group, global)
	}
}
