package db

import (
	"context"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"github.com/yililith/auth-platform/internal/config"
)

// NewMySQL 创建 MySQL 连接池并校验数据库连通性。
func NewMySQL(cfg config.MySQLConfig) (*sqlx.DB, error) {
	// 第一步：根据 DSN 打开数据库连接（此时尚未建立真实连接）。
	db, err := sqlx.Open("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	// 第二步：设置连接池参数。
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// 第三步：在 5 秒超时内 Ping 数据库，确认连接可用。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		// Ping 失败时关闭连接池，避免资源泄漏。
		_ = db.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return db, nil
}
