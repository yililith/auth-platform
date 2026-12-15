package service

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
)

type HealthService struct {
	db *sqlx.DB
}

func NewHealthService(db *sqlx.DB) *HealthService {
	return &HealthService{db: db}
}

func (s *HealthService) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.db.PingContext(ctx)
}
