package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/yililith/auth-platform/internal/api"
	"github.com/yililith/auth-platform/internal/config"
	"github.com/yililith/auth-platform/internal/db"
	"github.com/yililith/auth-platform/internal/logger"
	"github.com/yililith/auth-platform/internal/service"
)

// Run 完成配置、日志、数据库等初始化，并启动 HTTP 服务直至收到退出信号。
func Run(configPath string) error {
	// 第一步：加载配置文件。
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// 第二步：根据配置初始化 zap 日志。
	log, err := logger.New(cfg.Log)
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	defer func() { _ = log.Sync() }()

	// 第三步：连接 MySQL 并校验连通性。
	mysqlDB, err := db.NewMySQL(cfg.MySQL)
	if err != nil {
		return fmt.Errorf("connect mysql: %w", err)
	}
	defer func() { _ = mysqlDB.Close() }()

	// 第四步：组装 service 层依赖。
	healthSvc := service.NewHealthService(mysqlDB)

	// 第五步：构造 HTTP 服务并注册路由。
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: api.NewRouter(cfg, log, healthSvc),
	}

	// 第六步：在独立 goroutine 中启动监听，避免阻塞主流程。
	errCh := make(chan error, 1)
	go func() {
		log.Info("server starting", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// 第七步：注册系统退出信号（Ctrl+C、kill），等待退出或服务异常。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		// 监听异常时直接返回错误。
		return fmt.Errorf("server listen: %w", err)
	case <-quit:
		// 收到退出信号后进入优雅关闭流程。
	}

	log.Info("server shutting down")

	// 第八步：在超时时间内优雅关闭 HTTP 服务，等待在途请求处理完成。
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server shutdown failed", zap.Error(err))
	}
	log.Info("server exited")

	return nil
}
