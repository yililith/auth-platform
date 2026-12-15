package middleware

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/yililith/auth-platform/internal/response"
)

// Recovery 返回捕获 panic 并统一返回 500 响应的 Gin 中间件。
func Recovery(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 第一步：通过 defer 捕获后续处理器中发生的 panic。
		defer func() {
			if r := recover(); r != nil {
				// 第二步：记录 panic 信息、请求信息及堆栈。
				log.Error("panic recovered",
					zap.Any("error", r),
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
					zap.Stack("stack"),
				)
				// 第三步：返回统一内部错误响应并终止后续处理。
				response.InternalError(c)
				c.Abort()
			}
		}()
		// 第四步：执行后续处理器。
		c.Next()
	}
}
