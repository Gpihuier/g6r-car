package storage

import (
	"context"
	"fmt"

	"github.com/Gpihuier/g6r-car/internal/config"
	"github.com/redis/go-redis/v9"
)

// OpenRedis 在配置生效前通过 PING 验证连接。调用方在使用该客户端的请求结束后执行返回的清理函数。
func OpenRedis(ctx context.Context, cfg config.Redis) (*redis.Client, func(), error) {
	client := redis.NewClient(&redis.Options{
		Addr:                  cfg.Address,  // Redis 地址，格式为主机:端口。
		Username:              cfg.User,     // ACL 用户名，留空时使用默认用户。
		Password:              cfg.Password, // Redis 认证密码。
		DB:                    cfg.DB,       // 逻辑数据库编号，默认使用 0。
		ContextTimeoutEnabled: true,         // 读写操作遵循调用方 context 的截止时间。
	})
	closeClient := func() { _ = client.Close() }

	if err := client.Ping(ctx).Err(); err != nil {
		closeClient()
		return nil, nil, fmt.Errorf("connect redis: %w", err)
	}
	return client, closeClient, nil
}
