// Package ginx 提供与业务模块无关的 Gin 中间件。
package ginx

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// AccessLog 延续 W3C traceparent，将同一追踪编号交给请求上下文、客户端与访问日志。
func AccessLog(log *slog.Logger) gin.HandlerFunc {
	tracer := sdktrace.NewTracerProvider().Tracer("ginx")
	return func(c *gin.Context) {
		start := time.Now()
		parent := propagation.TraceContext{}.Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))
		ctx, span := tracer.Start(parent, c.Request.Method+" "+c.FullPath(), trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		id := span.SpanContext().TraceID().String()
		c.Request = c.Request.WithContext(ctx)
		c.Header("X-Trace-ID", id)

		c.Next()
		log.InfoContext(ctx, "request", "trace_id", id, "route", c.FullPath(), "method", c.Request.Method,
			"status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds())
	}
}
