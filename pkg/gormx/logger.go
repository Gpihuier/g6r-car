package gormx

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm/logger"
)

type gormLogger struct {
	log   *slog.Logger
	level logger.LogLevel
	slow  time.Duration
}

// NewLogger 将查询失败和慢查询写到指定模块。阈值为零时关闭慢查询标记，LogMode 仍决定是否记录普通查询。
func NewLogger(log *slog.Logger, slow time.Duration) logger.Interface {
	return gormLogger{log: log, level: logger.Warn, slow: slow}
}

func (l gormLogger) LogMode(level logger.LogLevel) logger.Interface {
	l.level = level
	return l
}

func (l gormLogger) Info(ctx context.Context, msg string, args ...any) {
	if l.level >= logger.Info {
		l.log.InfoContext(ctx, fmt.Sprintf(msg, args...))
	}
}

func (l gormLogger) Warn(ctx context.Context, msg string, args ...any) {
	if l.level >= logger.Warn {
		l.log.WarnContext(ctx, fmt.Sprintf(msg, args...))
	}
}

func (l gormLogger) Error(ctx context.Context, msg string, args ...any) {
	if l.level >= logger.Error {
		l.log.ErrorContext(ctx, fmt.Sprintf(msg, args...))
	}
}

// ParamsFilter 告知 GORM 在构造日志 SQL 时跳过实参插值。
func (l gormLogger) ParamsFilter(_ context.Context, sql string, _ ...any) (string, []any) {
	return sql, nil
}

func (l gormLogger) Trace(ctx context.Context, start time.Time, query func() (string, int64), err error) {
	elapsed := time.Since(start)
	var level slog.Level
	var msg string
	switch {
	case err != nil && !errors.Is(err, logger.ErrRecordNotFound) && l.level >= logger.Error:
		level, msg = slog.LevelError, "database query failed"
	case l.level >= logger.Warn && l.slow > 0 && elapsed >= l.slow:
		level, msg = slog.LevelWarn, "slow database query"
	case l.level >= logger.Info:
		level, msg = slog.LevelInfo, "database query"
	default:
		return
	}

	// 原生 SQL 可能含字面量，驱动错误也可能带入重复键的值；仅输出操作类型和错误编号。
	sql, rows := query()
	operation, _, _ := strings.Cut(strings.TrimSpace(sql), " ")
	switch strings.ToUpper(operation) {
	case "SELECT", "INSERT", "UPDATE", "DELETE", "CREATE", "ALTER", "DROP":
		operation = strings.ToUpper(operation)
	default:
		operation = "OTHER"
	}
	attrs := []slog.Attr{slog.String("operation", operation), slog.Int64("duration_ms", elapsed.Milliseconds()), slog.Int64("rows", rows)}
	var sqlErr *driver.MySQLError
	if errors.As(err, &sqlErr) {
		attrs = append(attrs, slog.Int("mysql_errno", int(sqlErr.Number)))
	}
	l.log.LogAttrs(ctx, level, msg, attrs...)
}
