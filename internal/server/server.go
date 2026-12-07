package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/Gpihuier/g6r-car/internal/config"
	"github.com/Gpihuier/g6r-car/internal/logging"
	"github.com/Gpihuier/g6r-car/internal/storage"
	"github.com/Gpihuier/g6r-car/pkg/gormx"
	"github.com/fsnotify/fsnotify"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Run 加载配置并启动 HTTP 服务，持续监听配置变更，直到 ctx 取消或服务退出。
// 启动或运行失败时先记录错误，再返回给进程入口决定退出码。
// path 配置文件路径
func Run(ctx context.Context, path string) error {
	gin.SetMode(gin.ReleaseMode)
	s := &service{log: logging.New()}
	err := s.run(ctx, path)
	if err != nil {
		s.log.Error("server stopped", "error", err)
	}
	return err
}

type service struct {
	mu          sync.RWMutex
	releaseApp  func()
	handler     http.Handler
	cfg         config.Config
	log         *slog.Logger
	db          *gorm.DB
	listener    net.Listener
	httpServer  *http.Server
	serveErrors chan error
}

func (s *service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 请求持有读锁直至处理结束，配置切换后即可安全释放旧连接池。
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.handler.ServeHTTP(w, r)
}

func (s *service) run(ctx context.Context, path string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	// 创建配置变更监听器
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()

	// 监听父目录，编辑器原子替换文件后仍可收到后续变更。
	if err := watcher.Add(filepath.Dir(path)); err != nil {
		return err
	}

	// 启动 HTTP 服务，监听配置变更
	s.httpServer = &http.Server{
		Handler:           s,                // 服务处理程序
		ReadHeaderTimeout: 5 * time.Second,  // 读取请求头超时
		ReadTimeout:       45 * time.Second, // 读取请求体超时
		WriteTimeout:      60 * time.Second, // 写入响应超时
		IdleTimeout:       time.Minute,      // 空闲连接超时
	}
	// serveErrors 用于接收服务启动或运行时的错误
	s.serveErrors = make(chan error, 1)
	if err := s.reload(ctx, path); err != nil {
		return err
	}
	defer s.shutdown()

	// changed 为 nil 时，select 会跳过定时器分支；有待处理的变更时才接入 timer.C。
	var changed <-chan time.Time
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			// 收到停机信号后正常返回，由延迟调用的 shutdown 等待在途请求结束。
			return nil
		case err := <-s.serveErrors:
			// HTTP 监听意外退出时向上返回错误，进程入口据此设置退出码。
			return err
		case err, ok := <-watcher.Errors:
			// 错误通道关闭表示监听已结束；单次监听错误只触发一次延迟重读，以补偿可能遗漏的变更。
			if !ok {
				return errors.New("configuration watcher stopped")
			}
			s.log.Error("configuration watcher error", "error", err)
			timer.Reset(100 * time.Millisecond)
			changed = timer.C
		case event, ok := <-watcher.Events:
			// 事件通道关闭后无法再感知配置变更，退出监听循环并报告错误。
			if !ok {
				return errors.New("configuration watcher stopped")
			}
			// 父目录中只有目标文件的事件需要处理；连续保存会推迟重读，直到最后一次事件过去 100 毫秒。
			if event.Name == path {
				timer.Reset(100 * time.Millisecond)
				changed = timer.C
			}
		case <-changed:
			// 定时器到期后撤下此分支并重读一次配置；加载失败时继续使用当前配置，等待下一次变更。
			changed = nil
			if err := s.reload(ctx, path); err != nil {
				s.log.Error("configuration reload failed", "error", err)
			}
		}
	}
}

// reload 重新加载配置并启动服务
func (s *service) reload(ctx context.Context, path string) error {
	// 加载配置
	c, err := config.Load(path)
	if err != nil {
		return err
	}
	// 配置未变更则直接返回
	if c == s.cfg {
		return nil
	}

	// 创建日志记录器
	log, err := logging.Module(c.Log.Dir, "server")
	if err != nil {
		return err
	}
	// 首次启动时先启用文件日志，让后续的数据库连接或端口监听错误也能写入 server 日志。
	// 热更新期间沿用当前日志目录，等新配置成功生效后再切换。
	if s.db == nil {
		s.log = log
	}

	// 访问日志和进程日志分别输出。
	appLog, err := logging.Module(c.Log.Dir, "app")
	if err != nil {
		return err
	}

	db := s.db
	reconnect := db == nil || s.cfg.MySQL != c.MySQL
	if reconnect || s.cfg.Log.Dir != c.Log.Dir {
		mysqlLog, err := logging.Module(c.Log.Dir, "mysql")
		if err != nil {
			return err
		}
		// Info 记录普通查询，耗时达到 1 秒的查询以 Warn 级别记录。
		trace := gormx.NewLogger(mysqlLog, time.Second).LogMode(logger.Info)
		if reconnect {
			db, err = storage.Open(ctx, c.MySQL, trace)
			if err != nil {
				return fmt.Errorf("initialize database: %w", err)
			}
			defer func() {
				if db != s.db {
					closeDB(db)
				}
			}()
		} else {
			// 新会话共享原连接池，切换日志目录或阈值时可以继续使用现有连接。
			db = db.Session(&gorm.Session{Logger: trace})
		}
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}

	// 先验证新一代路由的依赖，再切换流量。
	handler, release, err := assemble(ctx, pool, c, appLog)
	if err != nil {
		return err
	}
	// 若监听地址绑定失败，候选应用尚未接收请求，应释放它的资源。
	activated := false
	defer func() {
		if !activated {
			release()
		}
	}()
	ln := s.listener
	if ln == nil || s.cfg.Listen != c.Listen {
		ln, err = net.Listen("tcp", c.Listen)
		if err != nil {
			return err
		}
	}

	oldDB, oldListener, oldRelease := s.db, s.listener, s.releaseApp
	s.mu.Lock()
	s.handler, s.db, s.cfg, s.listener, s.log = handler, db, c, ln, log
	s.releaseApp = release
	activated = true
	s.mu.Unlock()
	if oldRelease != nil {
		oldRelease()
	}
	if ln != oldListener {
		go func() {
			err := s.httpServer.Serve(ln)
			if !errors.Is(err, net.ErrClosed) && !errors.Is(err, http.ErrServerClosed) {
				s.serveErrors <- err
			}
		}()
		if oldListener != nil {
			_ = oldListener.Close()
		}
	}
	if oldDB != nil && reconnect {
		closeDB(oldDB)
	}
	log.Info("configuration active", "address", ln.Addr().String())
	return nil
}

func closeDB(db *gorm.DB) {
	if pool, err := db.DB(); err == nil {
		_ = pool.Close()
	}
}

func (s *service) shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := s.httpServer.Shutdown(ctx); err != nil {
		_ = s.httpServer.Close()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.releaseApp()
	closeDB(s.db)
}
