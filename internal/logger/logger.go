package logger

import (
	"fmt"

	"go.uber.org/zap"

	"github.com/yililith/auth-platform/internal/config"
)

// New 根据日志配置创建 zap 日志实例。
func New(cfg config.LogConfig) (*zap.Logger, error) {
	// 第一步：根据格式选择 JSON（生产）或 Console（开发）默认配置。
	var zapCfg zap.Config
	if cfg.Format == "json" {
		zapCfg = zap.NewProductionConfig()
	} else {
		zapCfg = zap.NewDevelopmentConfig()
	}

	// 第二步：解析并设置日志级别。
	level, err := zap.ParseAtomicLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("parse log level: %w", err)
	}
	zapCfg.Level = level

	// 第三步：设置输出路径，非 stdout/stderr 时视为文件路径。
	if cfg.Output != "" && cfg.Output != "stdout" && cfg.Output != "stderr" {
		zapCfg.OutputPaths = []string{cfg.Output}
		zapCfg.ErrorOutputPaths = []string{cfg.Output}
	}

	// 第四步：构建日志实例。
	log, err := zapCfg.Build()
	if err != nil {
		return nil, fmt.Errorf("build logger: %w", err)
	}
	return log, nil
}
