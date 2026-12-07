//go:build wireinject

package server

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/Gpihuier/g6r-car/internal/config"
	"github.com/Gpihuier/g6r-car/internal/storage"
	"github.com/google/wire"
)

// assemble 为一代 HTTP 路由装配共享依赖。配置切换时由 service 在旧请求结束后执行清理。
func assemble(ctx context.Context, db *sql.DB, cfg config.Config, log *slog.Logger) (http.Handler, func(), error) {
	wire.Build(wire.FieldsOf(new(config.Config), "Redis"), storage.OpenRedis, optionalAccess, wire.Bind(new(dbPinger), new(*sql.DB)), newHandler)
	return nil, nil, nil
}
