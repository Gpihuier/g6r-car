// Package access 提供基础服务的令牌撤销和基于角色的授权。
package access

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"time"

	"github.com/Gpihuier/g6r-car/pkg/casbinx"
	"github.com/Gpihuier/g6r-car/pkg/jwtx"
	"github.com/Gpihuier/g6r-car/pkg/redisx"
	"github.com/casbin/casbin/v2"
	"github.com/redis/go-redis/v9"
)

//go:embed model.conf
var modelText string

//go:embed policy.csv
var policyText string

// Service 在每次授权时读取 Redis 中的角色，以便多个实例立即观察到角色变更。
type Service struct {
	Tokens *jwtx.Signer
	client *redis.Client
	prefix string
	rules  *casbin.SyncedEnforcer
}

// New 将同一签发密钥的实例放在同一个权限和撤销命名空间。
func New(client *redis.Client, key string) (*Service, error) {
	tokens, err := jwtx.New([]byte(key), "g6r-car")
	if err != nil {
		return nil, err
	}
	rules, err := casbinx.New(modelText, policyText)
	if err != nil {
		return nil, err
	}

	id := sha256.Sum256([]byte(key))
	return &Service{Tokens: tokens, client: client, prefix: "g6r:" + hex.EncodeToString(id[:16]) + ":", rules: rules}, nil
}

// Allowed 对已验签的用户执行指定操作的 RBAC 判断。缺少角色绑定时使用基础登录角色。
func (s *Service) Allowed(ctx context.Context, subject, action string) (bool, error) {
	role, err := s.client.HGet(ctx, s.prefix+"roles", subject).Result()
	if errors.Is(err, redis.Nil) {
		role = "authenticated"
	} else if err != nil {
		return false, err
	}
	return s.rules.Enforce(role, action)
}

// RequestAllowed 在所有实例之间共享受保护接口的每分钟来源额度。
func (s *Service) RequestAllowed(ctx context.Context, ip string) (bool, error) {
	return redisx.Allow(ctx, s.client, s.prefix+"rate:"+ip, 120, time.Minute)
}

// Revoked 检查签名仍有效的令牌是否已主动退出。
func (s *Service) Revoked(ctx context.Context, id string) (bool, error) {
	n, err := s.client.Exists(ctx, s.prefix+"revoked:"+id).Result()
	return n > 0, err
}

// Revoke 仅保留退出标记到这份令牌原本的过期时间。
func (s *Service) Revoke(ctx context.Context, id string, expires time.Time) error {
	ttl := time.Until(expires)
	if ttl <= 0 {
		return nil
	}
	return s.client.Set(ctx, s.prefix+"revoked:"+id, 1, ttl).Err()
}
