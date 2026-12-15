package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AccessLog 返回记录请求访问日志的 Gin 中间件。
func AccessLog(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 第一步：记录请求开始时间及路径、查询参数。
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// 第二步：执行后续处理器并等待其完成。
		c.Next()

		// 第三步：汇总状态码、耗时、客户端信息等日志字段。
		fields := []zap.Field{
			zap.Int("status", c.Writer.Status()),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.Duration("latency", time.Since(start)),
			zap.String("user_agent", c.Request.UserAgent()),
		}
		// 第四步：若链路中记录了错误，追加到日志字段中。
		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("errors", c.Errors.ByType(gin.ErrorTypePrivate).String()))
		}
		// 第五步：输出访问日志。
		log.Info("request", fields...)
	}
}
