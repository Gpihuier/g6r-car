// Package redisx 提供跨服务实例共享的 Redis 计数窗口。
package redisx

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

var window = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return n
`)

// Allow 在同一次 Redis 操作内计数并设置首次到期时间，避免留下永久限流键。
func Allow(ctx context.Context, client redis.Scripter, key string, limit int64, ttl time.Duration) (bool, error) {
	n, err := window.Run(ctx, client, []string{key}, ttl.Milliseconds()).Int64()
	return err == nil && n <= limit, err
}
