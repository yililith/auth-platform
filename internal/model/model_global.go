package model

import (
	"github.com/jmoiron/sqlx"
	"github.com/yililith/auth-platform/internal/config"
	"go.uber.org/zap"
)

type Golbal struct {
	Config *config.Config
	Logger *zap.Logger
	DB     *sqlx.DB
}
