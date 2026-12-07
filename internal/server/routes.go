package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Gpihuier/g6r-car/internal/access"
	"github.com/Gpihuier/g6r-car/internal/config"
	"github.com/Gpihuier/g6r-car/pkg/ginx"
	"github.com/Gpihuier/g6r-car/pkg/jwtx"
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func optionalAccess(cfg config.Config, client *redis.Client) (*access.Service, error) {
	if cfg.JWTSecret == "" {
		return nil, nil
	}
	return access.New(client, cfg.JWTSecret)
}

type dependencies struct {
	MySQL bool `json:"mysql"`
	Redis bool `json:"redis"`
}
type status struct {
	OK bool `json:"ok"`
}
type session struct {
	Subject  string `json:"subject"`
	Provider string `json:"provider"`
}

type dbPinger interface {
	PingContext(context.Context) error
}

func newHandler(db dbPinger, client *redis.Client, cfg config.Config, log *slog.Logger, auth *access.Service) http.Handler {
	engine := gin.New()
	_ = engine.SetTrustedProxies(nil)
	engine.Use(ginx.AccessLog(log))
	engine.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ any) {
		log.ErrorContext(c.Request.Context(), "request panic", "route", c.FullPath(), "trace_id", c.Writer.Header().Get("X-Trace-ID"))
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
	}))
	if cfg.CORSOrigin != "" {
		engine.Use(cors.New(cors.Config{
			AllowOrigins: []string{cfg.CORSOrigin}, AllowMethods: []string{"GET", "DELETE", "OPTIONS"},
			AllowHeaders:  []string{"Authorization", "Content-Type", "Traceparent"},
			ExposeHeaders: []string{"X-Trace-ID"}, MaxAge: 10 * time.Minute,
		}))
	}

	api := engine.Group("", gzip.Gzip(gzip.BestSpeed), func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("X-Content-Type-Options", "nosniff")
	})
	docs := ginx.NewDocs()
	docs.Handle(api, "GET", "/health/live", ginx.Operation{Summary: "进程存活", Output: status{}}, func(c *gin.Context) {
		c.JSON(http.StatusOK, status{OK: true})
	})
	probe := func(parent context.Context) dependencies {
		ctx, cancel := context.WithTimeout(parent, 2*time.Second)
		defer cancel()
		return dependencies{MySQL: db.PingContext(ctx) == nil, Redis: client.Ping(ctx).Err() == nil}
	}
	docs.Handle(api, "GET", "/health/ready", ginx.Operation{
		Summary: "依赖就绪", Output: status{},
		AdditionalOutputs: map[int]any{http.StatusServiceUnavailable: status{}},
	}, func(c *gin.Context) {
		check := probe(c.Request.Context())
		if !check.MySQL || !check.Redis {
			c.JSON(http.StatusServiceUnavailable, status{OK: false})
			return
		}
		c.JSON(http.StatusOK, status{OK: true})
	})

	// 业务身份提供方将在后续模块中签发 JWT；本层只消费共享签发方的有效令牌。
	if auth != nil {
		docs.Handle(api, "GET", "/api/v1/session", ginx.Operation{Summary: "当前令牌身份", Output: session{}, Protected: true},
			guard(auth, "session.read", func(c *gin.Context, claims jwtx.Claims) {
				c.JSON(http.StatusOK, session{Subject: claims.Subject, Provider: claims.Provider})
			}))
		docs.Handle(api, "DELETE", "/api/v1/session", ginx.Operation{Summary: "撤销当前令牌", Output: status{}, Protected: true},
			guard(auth, "session.revoke", func(c *gin.Context, claims jwtx.Claims) {
				if err := auth.Revoke(c.Request.Context(), claims.ID, claims.ExpiresAt.Time); err != nil {
					unavailable(c)
					return
				}
				c.JSON(http.StatusOK, status{OK: true})
			}))
		docs.Handle(api, "GET", "/api/v1/diagnostics", ginx.Operation{Summary: "运维角色查看依赖详情", Output: dependencies{}, Protected: true},
			guard(auth, "system.inspect", func(c *gin.Context, _ jwtx.Claims) { c.JSON(http.StatusOK, probe(c.Request.Context())) }))
	}
	docs.Mount(engine, "g6r-car 基础服务")
	engine.GET("/", func(c *gin.Context) { c.Redirect(http.StatusFound, "/docs") })
	return engine
}

func unavailable(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "授权服务暂时不可用"})
}

func guard(auth *access.Service, permission string, next func(*gin.Context, jwtx.Claims)) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		allowed, err := auth.RequestAllowed(ctx, c.RemoteIP())
		if err != nil {
			unavailable(c)
			return
		}
		if !allowed {
			c.Header("Retry-After", "60")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "请求过于频繁"})
			return
		}

		scheme, token, _ := strings.Cut(c.GetHeader("Authorization"), " ")
		unauthorized := func() {
			c.Header("WWW-Authenticate", "Bearer")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "需要有效的登录令牌"})
		}
		if !strings.EqualFold(scheme, "Bearer") || token == "" {
			unauthorized()
			return
		}
		claims, err := auth.Tokens.Verify(token)
		if err != nil {
			unauthorized()
			return
		}
		revoked, err := auth.Revoked(ctx, claims.ID)
		if err != nil {
			unavailable(c)
			return
		}
		if revoked {
			unauthorized()
			return
		}

		allowed, err = auth.Allowed(ctx, claims.Subject, permission)
		if err != nil {
			unavailable(c)
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "缺少所需权限"})
			return
		}
		next(c, claims)
	}
}
