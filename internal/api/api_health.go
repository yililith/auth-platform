package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yililith/auth-platform/internal/model"
	"github.com/yililith/auth-platform/internal/response"
	"github.com/yililith/auth-platform/internal/service"
)

func init() {
	noAuthRouterGroup = append(noAuthRouterGroup, healthNoAuthRouter)
}

func healthNoAuthRouter(r *gin.RouterGroup, g *model.Golbal) {
	api := NewHealthHandler(g)
	r.GET("/health", api.Check)
}

// HealthHandler 处理健康检查相关请求。
type HealthHandler struct {
	svc *service.HealthService
}

// NewHealthHandler 创建健康检查处理器。
func NewHealthHandler(g *model.Golbal) *HealthHandler {
	return &HealthHandler{svc: service.NewHealthService(g)}
}

// Check 处理 GET /health 请求：调用 service 层检测依赖状态并返回统一响应。
func (h *HealthHandler) Check(c *gin.Context) {
	// 调用 service 层检测数据库连通性，失败时返回 503 及统一错误结构。
	if err := h.svc.Check(c.Request.Context()); err != nil {
		response.Fail(c, http.StatusServiceUnavailable, response.CodeInternalError, "database unavailable")
		return
	}
	// 检测通过，返回统一成功响应。
	response.Success(c, gin.H{"status": "ok"})
}
