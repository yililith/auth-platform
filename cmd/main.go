package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yililith/auth-platform/internal/app"
)

// main 是程序入口：解析命令行参数并启动应用。
func main() {
	// 解析配置文件路径参数，默认读取 configs/config.yaml。
	configPath := flag.String("f", "configs/config.yaml", "config file path")
	flag.Parse()

	// 启动应用，初始化失败时输出错误并以非零状态码退出。
	if err := app.Run(*configPath); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}
