package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/g6r-car/demo/internal/config"
	"github.com/g6r-car/demo/internal/storage"
	"github.com/g6r-car/demo/internal/wechat"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Server struct {
	DB  *gorm.DB
	Cfg config.Config
	WX  *wechat.Client
	Log *slog.Logger
}
type problem struct {
	status  int
	message string
}

func (p problem) Error() string { return p.message }

func bad(s string) error { return problem{status: http.StatusBadRequest, message: s} }

var errForbidden = problem{status: http.StatusForbidden, message: "当前账号无权操作该店铺"}
var errMissing = problem{status: http.StatusNotFound, message: "记录不存在"}

type endpoint func(*gin.Context) (any, error)
type identity struct {
	ID       int64
	Provider string
}
type action func(*gin.Context, identity) (any, error)

func body(r *gin.Context, out any) error {
	dec := json.NewDecoder(r.Request.Body)
	if err := dec.Decode(out); err != nil {
		return bad("请求格式有误")
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		return bad("请求格式有误")
	}
	return nil
}

func (s *Server) authorize(c *gin.Context, role string) (identity, error) {
	u, err := s.identity(c)
	if err != nil {
		return u, err
	}
	if role == "buyer" && u.Provider == "admin" {
		return u, errForbidden
	}
	if role != "member" && role != "owner" {
		return u, nil
	}
	// 微信身份可访问多家展厅。管理权限由该用户与当前店铺的成员关系授予。
	var member storage.Member
	err = s.db(c).Where("user_id=? AND shop=?", u.ID, c.Param("shop")).Take(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return u, errForbidden
	}
	if err != nil {
		return u, err
	}
	if role == "owner" && (member.Role != "owner" || u.Provider != "admin") {
		return u, errForbidden
	}
	return u, nil
}

func (s *Server) fail(c *gin.Context, err error) {
	p := problem{status: http.StatusInternalServerError, message: "服务暂时不可用"}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		p = errMissing
	} else if !errors.As(err, &p) {
		s.Log.Error("request failed", "method", c.Request.Method, "route", c.FullPath(), "error", err)
	}
	c.AbortWithStatusJSON(p.status, gin.H{"error": p.message})
}

func (s *Server) require(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := s.authorize(c, role)
		if err != nil {
			s.fail(c, err)
			return
		}
		c.Set("identity", u)
		c.Next()
	}
}

func (s *Server) handle(fn endpoint) gin.HandlerFunc {
	return func(c *gin.Context) {
		v, err := fn(c)
		if err != nil {
			s.fail(c, err)
			return
		}
		if data, ok := v.([]byte); ok {
			c.Data(http.StatusOK, http.DetectContentType(data), data)
			return
		}
		if v == nil {
			v = gin.H{"ok": true}
		}
		c.JSON(http.StatusOK, v)
	}
}

func (s *Server) protected(fn action) gin.HandlerFunc {
	return s.handle(func(c *gin.Context) (any, error) {
		value, _ := c.Get("identity")
		u, ok := value.(identity)
		if !ok {
			return nil, errForbidden
		}
		return fn(c, u)
	})
}

// Routes 注册电脑后台、图片和两端共用的 API。受保护的请求先经 require 鉴权，
// 再由 protected 将已验证的身份交给业务处理器；handle 统一输出响应。
func (s *Server) Routes() *gin.Engine {
	engine := gin.New()
	engine.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		s.Log.Error("request panic", "route", c.FullPath(), "type", fmt.Sprintf("%T", recovered))
		s.fail(c, errors.New("unexpected panic"))
	}))
	engine.StaticFile("/", filepath.Join(s.Cfg.Web, "index.html"))
	engine.StaticFS("/assets", gin.Dir(filepath.Join(s.Cfg.Web, "assets"), false))
	engine.StaticFS("/demo", gin.Dir("assets/demo", false))
	engine.StaticFS("/media", gin.Dir(s.Cfg.Uploads, false))
	api := engine.Group("/api", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 9<<20)
		c.Header("Cache-Control", "no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	})
	api.GET("/health", s.handle(func(c *gin.Context) (any, error) { return nil, s.db(c).Exec("SELECT 1").Error }))
	api.GET("/settings", s.handle(func(c *gin.Context) (any, error) {
		return gin.H{"demo": s.Cfg.DemoLogin, "wechat": s.Cfg.AppID != "" && s.Cfg.Secret != ""}, nil
	}))
	auth := api.Group("/auth")
	auth.POST("/admin", s.handle(s.adminLogin))
	auth.POST("/wechat", s.handle(s.wxLogin))
	if s.Cfg.DemoLogin {
		auth.POST("/demo", s.handle(s.demoLogin))
	}
	account := api.Group("", s.require("account"))
	account.GET("/me", s.protected(s.me))
	account.POST("/logout", s.protected(s.logout))
	buyer := api.Group("", s.require("buyer"))
	buyer.POST("/phone", s.protected(s.phone))
	buyer.POST("/bind", s.protected(s.bind))
	// 分享卡片可以直接打开公开车源；同一家店的预约、库存管理和绑定码分别有自己的权限要求。
	shop := api.Group("/shops/:shop")
	shop.GET("", s.handle(s.shop))
	shop.GET("/vehicles", s.handle(s.publicList))
	shop.GET("/vehicles/:id", s.handle(s.publicDetail))
	bookings := shop.Group("/bookings", s.require("buyer"))
	bookings.GET("", s.protected(s.myBookings))
	bookings.POST("", s.protected(s.createBooking))
	manage := shop.Group("/manage", s.require("member"))
	manage.GET("/vehicles", s.protected(s.stock))
	manage.POST("/vehicles", s.protected(s.saveCar))
	manage.PUT("/vehicles/:id", s.protected(s.saveCar))
	manage.POST("/photos", s.protected(s.upload))
	manage.GET("/bookings", s.protected(s.allBookings))
	manage.PATCH("/bookings/:id", s.protected(s.moveBooking))
	owner := shop.Group("/manage", s.require("owner"))
	owner.POST("/invites", s.protected(s.invite))
	owner.GET("/shop-code", s.protected(s.shopCode))
	return engine
}

// New 准备上传目录并创建供各请求复用的微信客户端。微信接口在实际登录、取号或取店铺码时调用。
func New(db *gorm.DB, c config.Config, log *slog.Logger) (*Server, error) {
	if err := os.MkdirAll(c.Uploads, 0755); err != nil {
		return nil, fmt.Errorf("uploads: %w", err)
	}
	return &Server{DB: db, Cfg: c, WX: &wechat.Client{AppID: c.AppID, Secret: c.Secret, Version: c.WXVersion, HTTP: &http.Client{Timeout: 10 * time.Second}}, Log: log}, nil
}

func (s *Server) db(r *gin.Context) *gorm.DB { return s.DB.WithContext(r.Request.Context()) }

func scoped(shop string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB { return db.Where("shop = ?", shop) }
}
