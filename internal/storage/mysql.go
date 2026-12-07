package storage

import (
	"context"
	"time"

	"github.com/g6r-car/demo/migrations"
	driver "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open 建立 GORM 连接池并执行待应用的迁移。成功后由调用方在服务停机时关闭连接池。
func Open(ctx context.Context, dsn, password string) (*gorm.DB, error) {
	cfg, err := driver.ParseDSN(dsn)
	if err != nil {
		return nil, err
	}
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	db, err := gorm.Open(mysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetConnMaxLifetime(5 * time.Minute)
	pool.SetMaxOpenConns(24)
	err = migrations.Initialize(ctx, db, func(tx *gorm.DB) error { return seed(tx, password) })
	if err != nil {
		pool.Close()
		return nil, err
	}
	return db, nil
}

func seed(tx *gorm.DB, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	shops := []Shop{
		{Slug: "qinghe", Name: "青禾车行", Address: "杭州 · 拱墅区湖州街 28 号", Phone: "0571-55550101"},
		{Slug: "yuanshan", Name: "远山车行", Address: "杭州 · 西湖区振华路 86 号", Phone: "0571-55550202"},
	}
	cars := []Vehicle{
		{Shop: "qinghe", Model: "大众 高尔夫 1.4T", Registered: "2019-06",
			KM: 64800, Price: 79800, Photos: []string{"/demo/golf.jpg"}},
		{Shop: "yuanshan", Model: "丰田 凯美瑞 2.0G", Registered: "2020-09",
			KM: 52600, Price: 128000, Photos: []string{"/demo/camry.jpg"}},
	}
	for i, shop := range shops {
		if err = tx.Create(&shop).Error; err != nil {
			return err
		}
		owner := User{Provider: "admin", Subject: shop.Slug, PasswordHash: string(hash)}
		if err = tx.Create(&owner).Error; err != nil {
			return err
		}
		if err = tx.Create(&Member{UserID: owner.ID, Shop: shop.Slug, Role: "owner"}).Error; err != nil {
			return err
		}
		cars[i].Notes = "展车资料用于演示，照片为生成配图。"
		cars[i].Status = "published"
		if err = tx.Create(&cars[i]).Error; err != nil {
			return err
		}
	}
	return nil
}
