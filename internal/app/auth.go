package app

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/g6r-car/demo/internal/storage"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func randomID(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func digest(text string) []byte {
	sum := sha256.Sum256([]byte(text))
	return sum[:]
}

func bearer(r *gin.Context) string {
	t, ok := strings.CutPrefix(r.GetHeader("Authorization"), "Bearer ")
	if !ok {
		return ""
	}
	return t
}

func (s *Server) identity(r *gin.Context) (identity, error) {
	var u identity
	err := s.db(r).Table("sessions").
		Select("users.id, users.provider").
		Joins("JOIN users ON users.id=sessions.user_id").
		Where("sessions.digest=? AND expires>?", digest(bearer(r)), time.Now().UTC()).
		Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || (!s.Cfg.DemoLogin && u.Provider == "demo") {
		return u, problem{status: http.StatusUnauthorized, message: "请重新登录"}
	}
	return u, err
}

// session 给客户端签发应用令牌，数据库只保存摘要。后续请求由 identity 校验摘要和有效期。
func (s *Server) session(r *gin.Context, id int64) (any, error) {
	token := randomID(32)
	err := s.db(r).Create(&storage.Session{Digest: digest(token), UserID: id, Expires: time.Now().UTC().Add(7 * 24 * time.Hour)}).Error
	return map[string]string{"token": token}, err
}

func (s *Server) adminLogin(r *gin.Context) (any, error) {
	var i struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := body(r, &i); err != nil {
		return nil, err
	}
	if s.Cfg.Environment != "development" && i.Password == "GarageDemo2026!" {
		return nil, problem{status: http.StatusUnauthorized, message: "账号或密码有误"}
	}
	var user storage.User
	err := s.db(r).Where("provider=? AND subject=?", "admin", i.Username).Take(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(i.Password)) != nil {
		return nil, problem{status: http.StatusUnauthorized, message: "账号或密码有误"}
	}
	return s.session(r, user.ID)
}

func (s *Server) loginSubject(r *gin.Context, provider, subject string) (any, error) {
	user := storage.User{Provider: provider, Subject: subject}
	db := s.db(r)
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&user).Error; err != nil {
		return nil, err
	}
	if err := db.Where("provider=? AND subject=?", provider, subject).Take(&user).Error; err != nil {
		return nil, err
	}
	return s.session(r, user.ID)
}

// wxLogin 用一次性登录码换取 openid，再由 loginSubject 按 AppID 和 openid 找到或创建本地账号。
func (s *Server) wxLogin(r *gin.Context) (any, error) {
	var i struct {
		Code string `json:"code"`
	}
	if err := body(r, &i); err != nil {
		return nil, err
	}
	if i.Code == "" {
		return nil, bad("缺少微信登录凭证")
	}
	open, err := s.WX.Login(r.Request.Context(), i.Code)
	if err != nil {
		return nil, problem{status: http.StatusBadGateway, message: err.Error()}
	}
	return s.loginSubject(r, "wx:"+s.Cfg.AppID, open)
}

func (s *Server) demoLogin(r *gin.Context) (any, error) {
	var i struct {
		Persona string `json:"persona"`
	}
	if err := body(r, &i); err != nil {
		return nil, err
	}
	if i.Persona != "buyer" && i.Persona != "employee" {
		return nil, bad("未知演示账号")
	}
	return s.loginSubject(r, "demo", i.Persona)
}

func (s *Server) logout(r *gin.Context, u identity) (any, error) {
	err := s.db(r).Where("digest=?", digest(bearer(r))).Delete(&storage.Session{}).Error
	return nil, err
}

type Shop = storage.Shop

func (s *Server) shop(r *gin.Context) (any, error) {
	var out Shop
	err := s.db(r).Where("slug=?", r.Param("shop")).Take(&out).Error
	return out, err
}

// me 返回当前账号已绑定的车行，供电脑后台恢复工作台、小程序展示商家入口。
func (s *Server) me(r *gin.Context, u identity) (any, error) {
	shops := []Shop{}
	err := s.db(r).Model(&Shop{}).
		Select("shops.*").
		Joins("JOIN members ON members.shop=shops.slug").
		Where("members.user_id=?", u.ID).
		Order("shops.slug").
		Find(&shops).Error
	return map[string]any{"shops": shops, "demo": u.Provider == "demo"}, err
}

func (s *Server) phone(r *gin.Context, u identity) (any, error) {
	var i struct {
		Code string `json:"code"`
	}
	if err := body(r, &i); err != nil {
		return nil, err
	}
	if i.Code == "" || u.Provider != "wx:"+s.Cfg.AppID {
		return nil, bad("请使用微信登录后授权，或手动填写手机号")
	}
	n, err := s.WX.Phone(r.Request.Context(), i.Code)
	if err != nil {
		return nil, problem{status: http.StatusBadGateway, message: err.Error()}
	}
	return map[string]string{"phone": n}, nil
}

func (s *Server) invite(r *gin.Context, u identity) (any, error) {
	code := strings.ToUpper(randomID(6))
	err := s.db(r).Create(&storage.Invite{Digest: digest(code), Shop: r.Param("shop"), Expires: time.Now().UTC().Add(10 * time.Minute)}).Error
	return map[string]string{"code": code}, err
}

func (s *Server) bind(r *gin.Context, u identity) (any, error) {
	var i struct {
		Code string `json:"code"`
	}
	if err := body(r, &i); err != nil {
		return nil, err
	}
	hash := digest(strings.ToUpper(strings.TrimSpace(i.Code)))
	// 绑定码只允许成功使用一次。授予成员权限与消费绑定码必须一起提交或回滚。
	var invite storage.Invite
	err := s.db(r).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("digest=? AND expires>?", hash, time.Now().UTC()).
			Take(&invite).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return bad("绑定码无效或已过期")
		}
		if err != nil {
			return err
		}
		if err = tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&storage.Member{UserID: u.ID, Shop: invite.Shop, Role: "staff"}).Error; err != nil {
			return err
		}
		return tx.Where("digest=?", hash).Delete(&storage.Invite{}).Error
	})
	return map[string]string{"shop": invite.Shop}, err
}

func (s *Server) shopCode(r *gin.Context, u identity) (any, error) {
	data, err := s.WX.ShopCode(r.Request.Context(), r.Param("shop"))
	if err != nil {
		return nil, problem{status: http.StatusBadGateway, message: err.Error()}
	}
	return data, nil
}
