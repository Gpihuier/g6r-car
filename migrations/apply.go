package migrations

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

//go:embed 001_initial.sql
var _initialSchema string

//go:embed 002_identity_collation.sql
var _identityCollation string

// Initialize 按版本顺序执行迁移。多个实例同时启动时，通过当前数据库的命名锁串行初始化。
func Initialize(ctx context.Context, db *gorm.DB, seed func(*gorm.DB) error) error {
	return db.WithContext(ctx).Connection(func(conn *gorm.DB) error {
		// MySQL 命名锁属于物理连接。共用这条连接，同时让各条 GORM 查询独立构造语句。
		conn = conn.Session(&gorm.Session{NewDB: true})
		var locked int
		if err := conn.Raw("SELECT GET_LOCK(CONCAT('car-init-',LEFT(SHA2(DATABASE(),256),40)),30)").Scan(&locked).Error; err != nil {
			return err
		}
		if locked != 1 {
			return errors.New("database bootstrap lock timeout")
		}
		defer conn.Exec("SELECT RELEASE_LOCK(CONCAT('car-init-',LEFT(SHA2(DATABASE(),256),40)))")
		if err := conn.Exec("CREATE TABLE IF NOT EXISTS schema_versions (version INT PRIMARY KEY)").Error; err != nil {
			return err
		}
		for i, script := range []string{_initialSchema, _identityCollation} {
			version := i + 1
			var count int64
			if err := conn.Table("schema_versions").Where("version=?", version).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				continue
			}
			for _, stmt := range strings.Split(script, ";") {
				if strings.TrimSpace(stmt) == "" {
					continue
				}
				if err := conn.Exec(stmt).Error; err != nil {
					return fmt.Errorf("migration %d: %w", version, err)
				}
			}
			// 初始车行、账号和首个版本号一起提交。后续启动跳过已登记的版本，保留车行数据。
			err := conn.Transaction(func(tx *gorm.DB) error {
				if version == 1 {
					if err := seed(tx); err != nil {
						return err
					}
				}
				return tx.Table("schema_versions").Create(map[string]any{"version": version}).Error
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
}
