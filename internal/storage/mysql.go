package storage

import (
	"context"
	"time"

	"github.com/Gpihuier/g6r-car/internal/config"
	"github.com/Gpihuier/g6r-car/pkg/gormx"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open 验证数据库连接并设置连接池。基础服务可以直接使用空库启动。
func Open(ctx context.Context, cfg config.MySQL, log logger.Interface) (*gorm.DB, error) {
	db, err := gormx.OpenMySQL(ctx, cfg.DSN(), cfg.GORM.TablePrefix, log)
	if err != nil {
		return nil, err
	}

	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(24)                 // 同时打开的连接最多 24 个。
	pool.SetMaxIdleConns(2)                  // 空闲时保留至多 2 个连接供后续请求复用。
	pool.SetConnMaxLifetime(5 * time.Minute) // 单个连接最多复用 5 分钟。
	return db, nil
}
