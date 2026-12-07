package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/g6r-car/demo/internal/app"
	"github.com/g6r-car/demo/internal/config"
	"github.com/g6r-car/demo/internal/logging"
	"github.com/g6r-car/demo/internal/storage"
)

// main 将 Ctrl+C 和 SIGTERM 转成取消信号，交给 run 协调 HTTP 服务与数据库的退出顺序。
func main() {
	path := flag.String("config", "configs/app.example.yaml", "application configuration")
	flag.Parse()
	log := logging.New()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, *path, log)
	stop()
	if err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run 按配置、数据库、HTTP 服务的顺序启动。任一步初始化失败都会返回到 main。
func run(ctx context.Context, path string, log *slog.Logger) error {
	c, err := config.Load(path)
	if err != nil {
		return fmt.Errorf("load application configuration: %w", err)
	}
	// Open 会先完成数据库迁移，确保第一个请求进来时，车行、账号和业务表都已就绪。
	db, err := storage.Open(ctx, c.DSN, c.AdminPassword)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	// 将数据库和微信客户端装配到 Server，随后由 Routes 把请求分派到对应的 Gin 路由组。
	app, err := app.New(db, c, log)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr: c.Listen,
		Handler: app.Routes(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 45 * time.Second,
		WriteTimeout: 60 * time.Second, IdleTimeout: time.Minute,
	}
	log.Info("listening", "address", c.Listen, "demo_login", c.DemoLogin)
	stopped := make(chan error, 1)
	go func() { stopped <- srv.ListenAndServe() }()
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		// 收到停机信号时 ctx 已取消。单独给在途请求 8 秒收尾，超时就强制关闭连接。
		deadline, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := srv.Shutdown(deadline); err != nil {
			_ = srv.Close()
			<-stopped
			return fmt.Errorf("shutdown: %w", err)
		}
		if err := <-stopped; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
