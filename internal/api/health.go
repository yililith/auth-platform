package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yililith/auth-platform/internal/response"
	"github.com/yililith/auth-platform/internal/service"
)

type HealthHandler struct {
	svc *service.HealthService
}

func NewHealthHandler(svc *service.HealthService) *HealthHandler {
	return &HealthHandler{svc: svc}
}

func (h *HealthHandler) Check(c *gin.Context) {
	if err := h.svc.Check(c.Request.Context()); err != nil {
		response.Fail(c, http.StatusServiceUnavailable, response.CodeInternalError, "database unavailable")
		return
	}
	response.Success(c, gin.H{"status": "ok"})
}
