package service

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yililith/auth-platform/internal/model"
)

// HealthService 提供健康检查相关的业务逻辑。
type HealthService struct {
	db *sqlx.DB
}

// NewHealthService 创建健康检查服务实例。
func NewHealthService(g *model.Golbal) *HealthService {
	return &HealthService{db: g.DB}
}

// Check 在 2 秒超时内检测数据库连通性，失败时返回错误。
func (s *HealthService) Check(ctx context.Context) error {
	// 为数据库连通性检测设置独立的超时上下文。
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.db.PingContext(ctx)
}
