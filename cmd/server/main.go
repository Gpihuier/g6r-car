package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/Gpihuier/g6r-car/internal/server"
)

func main() {
	path := flag.String("config", "configs/app.example.yaml", "application configuration")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := server.Run(ctx, *path)
	// 收到 Ctrl+C，Context 被取消
	// 立即执行 stop()，注销信号监听
	stop()
	if err != nil {
		os.Exit(1)
	}
}
