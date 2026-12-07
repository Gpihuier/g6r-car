package gormx

import (
	"context"
	"database/sql"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

// OpenMySQL 使用单数表名和指定前缀建立连接，调用方在停机时关闭连接池。
func OpenMySQL(ctx context.Context, dsn, tablePrefix string, log logger.Interface) (*gorm.DB, error) {
	cfg, err := driver.ParseDSN(dsn)
	if err != nil {
		return nil, err
	}
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}
	connector, err := driver.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	// 先用启动或重载的 context 探测连接，取消时及时释放候选连接池。
	pool := sql.OpenDB(connector)
	if err := pool.PingContext(ctx); err != nil {
		_ = pool.Close()
		return nil, err
	}

	// 驱动和命名策略在 Open 时确定。更换这些选项需要新建实例，已有表不会自动改名。
	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      pool, // 复用按 YAML 中的 DSN 建立并验证过的 MySQL 连接池。
		DefaultStringSize:         191,  // 未指定长度的普通字符串列默认使用 191。
		DontSupportRenameIndex:    true, // 迁移通过删除并重建索引来改名。
		SkipInitializeWithVersion: true, // 启动时跳过 SELECT VERSION() 探测。
	}), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   tablePrefix, // 给推导出的表名添加前缀，例如 car_。
			SingularTable: true,        // 使用单数表名，配合上述前缀可将 User 映射为 car_user。
		},
		SkipDefaultTransaction:                   true, // 跳过单次写操作的默认事务，显式 Transaction 仍生效。
		DisableForeignKeyConstraintWhenMigrating: true, // AutoMigrate 跳过创建外键，已有外键仍由 MySQL 检查。
		DisableAutomaticPing:                     true, // 上方已用 PingContext 检查连通性。
		Logger:                                   log,  // 使用 mysql 模块的 slog 适配器，控制台和文件均输出无颜色的 JSON。
	})
	if err != nil {
		_ = pool.Close()
		return nil, err
	}
	return db, nil
}
