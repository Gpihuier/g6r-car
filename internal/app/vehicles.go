package app

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/g6r-car/demo/internal/storage"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Vehicle = storage.Vehicle

func (s *Server) carList(r *gin.Context, public bool) (any, error) {
	var out []Vehicle
	q := s.db(r).Scopes(scoped(r.Param("shop")))
	if public {
		q = q.Where("status=?", "published")
	}
	err := q.Order("id desc").Find(&out).Error
	return out, err
}

func (s *Server) publicList(r *gin.Context) (any, error) { return s.carList(r, true) }

func (s *Server) stock(r *gin.Context, u identity) (any, error) { return s.carList(r, false) }

// publicDetail 保留下架车的详情，便于旧分享卡片展示下架状态；草稿仅在商家后台可见。
func (s *Server) publicDetail(r *gin.Context) (any, error) {
	var v Vehicle
	err := s.db(r).
		Scopes(scoped(r.Param("shop"))).
		Where("id=? AND status IN ?", r.Param("id"), []string{"published", "offline"}).
		Take(&v).Error
	return v, err
}

var _photoName = regexp.MustCompile("^[0-9a-f]{32}[.](jpg|png)$")

func (s *Server) validateCar(v Vehicle, shop string) error {
	if v.Model == "" || utf8.RuneCountInString(v.Model) > 100 {
		return bad("请填写品牌车型（100 字以内）")
	}
	if _, err := time.Parse("2006-01", v.Registered); err != nil {
		return bad("上牌年月格式应为 YYYY-MM")
	}
	if v.KM < 0 || v.KM > 3000000 || v.Price <= 0 || v.Price > 100000000 || utf8.RuneCountInString(v.Notes) > 1200 {
		return bad("请检查里程、售价和车况（1200 字以内）")
	}
	if v.Status != "draft" && v.Status != "offline" && v.Status != "published" {
		return bad("车源状态有误")
	}
	if len(v.Photos) > 9 || (v.Status == "published" && (len(v.Photos) == 0 || strings.TrimSpace(v.Notes) == "")) {
		return bad("发布前请上传照片并填写车况，最多 9 张")
	}
	for _, p := range v.Photos {
		if shop == "qinghe" && p == "/demo/golf.jpg" || shop == "yuanshan" && p == "/demo/camry.jpg" {
			continue
		}
		name, ok := strings.CutPrefix(p, "/media/"+shop+"/")
		if !ok || !_photoName.MatchString(name) {
			return bad("照片不属于本店")
		}
		if _, err := os.Stat(filepath.Join(s.Cfg.Uploads, shop, name)); err != nil {
			return bad("照片不存在")
		}
	}
	return nil
}

// saveCar 处理电脑和手机的车源表单。POST 新建车源，PUT 根据库中当前状态判断能否发布或下架。
func (s *Server) saveCar(r *gin.Context, u identity) (any, error) {
	var v Vehicle
	if err := body(r, &v); err != nil {
		return nil, err
	}
	shop := r.Param("shop")
	v.Model = strings.TrimSpace(v.Model)
	if err := s.validateCar(v, shop); err != nil {
		return nil, err
	}
	if v.Photos == nil {
		v.Photos = []string{}
	}
	// 路由中已鉴权的店铺决定车源归属；编辑目标由该店铺和 URL 中的车辆 ID 共同确定。
	v.Shop = shop
	v.ID = 0
	if r.Request.Method == http.MethodPost {
		if v.Status == "offline" {
			return nil, bad("请先发布车源再下架")
		}
		err := s.db(r).Create(&v).Error
		return v, err
	}
	err := s.db(r).Transaction(func(tx *gorm.DB) error {
		var old Vehicle
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Scopes(scoped(shop)).
			Where("id=?", r.Param("id")).
			Take(&old).Error
		if err != nil {
			return err
		}
		if old.Status == "draft" && v.Status == "offline" || old.Status != "draft" && v.Status == "draft" {
			return bad("已发布车辆请使用上架或下架操作")
		}
		v.ID = old.ID
		return tx.Model(&old).
			Scopes(scoped(shop)).
			Select("model", "registered", "km", "price", "notes", "photos", "status").
			Updates(&v).Error
	})
	return v, err
}

// upload 将照片写入本店目录，完整落盘后返回图片路径。车商保存表单时，saveCar 才把路径关联到车辆。
func (s *Server) upload(r *gin.Context, u identity) (any, error) {
	f, _, err := r.Request.FormFile("photo")
	if err != nil {
		return nil, bad("请选择小于 8 MB 的照片")
	}
	defer f.Close()
	cfg, kind, err := image.DecodeConfig(f)
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 40000000 {
		return nil, bad("请选择 JPEG 或 PNG 照片（最多 4000 万像素）")
	}
	ext := map[string]string{"jpeg": "jpg", "png": "png"}[kind]
	if ext == "" {
		return nil, bad("仅支持 JPEG 和 PNG")
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	shop := r.Param("shop")
	dir := filepath.Join(s.Cfg.Uploads, shop)
	if err = os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	temp, err := os.CreateTemp(dir, ".upload-")
	if err != nil {
		return nil, err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	n, err := io.Copy(temp, io.LimitReader(f, (8<<20)+1))
	if err != nil {
		return nil, err
	}
	if n > 8<<20 {
		return nil, bad("照片超过 8 MB")
	}
	if err = temp.Close(); err != nil {
		return nil, err
	}
	name := randomID(16) + "." + ext
	if err = os.Rename(temp.Name(), filepath.Join(dir, name)); err != nil {
		return nil, err
	}
	return map[string]string{"url": fmt.Sprintf("/media/%s/%s", shop, name)}, nil
}
