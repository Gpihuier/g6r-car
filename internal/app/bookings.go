package app

import (
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/g6r-car/demo/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Booking struct {
	ID      string    `json:"id"`
	Vehicle int64     `json:"vehicle"`
	Model   string    `json:"model"`
	Contact string    `json:"contact"`
	Phone   string    `json:"phone"`
	Arrival time.Time `json:"arrival"`
	Status  string    `json:"status"`
	Address string    `json:"address"`
}
type requestBooking struct {
	Vehicle int64     `json:"vehicle"`
	Key     string    `json:"key"`
	Contact string    `json:"contact"`
	Phone   string    `json:"phone"`
	Arrival time.Time `json:"arrival"`
}

var _phonePattern = regexp.MustCompile("^[+]?[0-9][0-9 -]{5,21}[0-9]$")
var _keyPattern = regexp.MustCompile("^[A-Za-z0-9_-]{12,80}$")

// createBooking 为当前买家在指定车行创建待确认的看车预约。同一辆在售车可接受多笔预约。
func (s *Server) createBooking(r *gin.Context, u identity) (any, error) {
	var i requestBooking
	if err := body(r, &i); err != nil {
		return nil, err
	}
	i.Contact = strings.TrimSpace(i.Contact)
	i.Phone = strings.TrimSpace(i.Phone)
	i.Arrival = i.Arrival.UTC().Truncate(time.Second)
	if i.Contact == "" || utf8.RuneCountInString(i.Contact) > 40 || !_phonePattern.MatchString(i.Phone) || !_keyPattern.MatchString(i.Key) || i.Vehicle <= 0 {
		return nil, bad("请检查联系人、联系电话和车辆信息")
	}
	shop := r.Param("shop")
	var id string
	err := s.db(r).Transaction(func(tx *gorm.DB) error {
		// 预约和下架锁定同一辆车，使可预约状态的检查与写单处于同一个事务。
		var car Vehicle
		err := tx.Select("id", "status").Clauses(clause.Locking{Strength: "UPDATE"}).
			Scopes(scoped(shop)).
			Where("id=?", i.Vehicle).
			Take(&car).Error
		if err != nil {
			return err
		}
		// 客户可能在提交成功后丢失响应。即使车辆随后下架，重试仍应返回原预约号。
		var existing storage.Booking
		err = tx.Scopes(scoped(shop)).Where("buyer=? AND request_key=?", u.ID, i.Key).Take(&existing).Error
		if err == nil {
			if existing.Vehicle != i.Vehicle || existing.Contact != i.Contact || existing.Phone != i.Phone || !existing.Arrival.Equal(i.Arrival) {
				return problem{status: http.StatusConflict, message: "预约内容已变更，请重新提交"}
			}
			id = existing.ID
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if car.Status != "published" {
			return problem{status: http.StatusConflict, message: "该车当前不可预约"}
		}
		if !i.Arrival.After(time.Now()) || i.Arrival.Year() > 9999 {
			return bad("请选择未来的到店时间")
		}
		id = strings.ToUpper(randomID(12))
		err = tx.Create(&storage.Booking{ID: id, Shop: shop, Vehicle: car.ID, Buyer: u.ID, RequestKey: i.Key, Contact: i.Contact, Phone: i.Phone, Arrival: i.Arrival, Status: "pending"}).Error
		var duplicate *mysql.MySQLError
		if errors.As(err, &duplicate) && duplicate.Number == 1062 {
			return problem{status: http.StatusConflict, message: "请求编号已被使用"}
		}
		return err
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	return map[string]string{"id": id}, err
}

func (s *Server) bookings(r *gin.Context, u identity, mine bool) (any, error) {
	q := s.db(r).Table("bookings b").
		Select("b.id,b.vehicle,v.model,b.contact,b.phone,b.arrival,b.status,s.address").
		Joins("JOIN vehicles v ON v.shop=b.shop AND v.id=b.vehicle").
		Joins("JOIN shops s ON s.slug=b.shop").
		Where("b.shop=?", r.Param("shop"))
	// 商家按本店接单；买家查看「我的预约」时还要限定登录用户，避免同店客户互见。
	if mine {
		q = q.Where("b.buyer=?", u.ID)
	}
	out := []Booking{}
	err := q.Order("b.created DESC").Scan(&out).Error
	return out, err
}

func (s *Server) myBookings(r *gin.Context, u identity) (any, error) { return s.bookings(r, u, true) }

func (s *Server) allBookings(r *gin.Context, u identity) (any, error) {
	return s.bookings(r, u, false)
}

func (s *Server) moveBooking(r *gin.Context, u identity) (any, error) {
	var i struct {
		Status string `json:"status"`
	}
	if err := body(r, &i); err != nil {
		return nil, err
	}
	from := map[string][]string{"confirmed": {"pending"}, "arrived": {"confirmed"}, "cancelled": {"pending", "confirmed"}}[i.Status]
	if from == nil {
		return nil, bad("未知预约状态")
	}
	// 将允许的原状态放进 UPDATE 条件。例如电脑端已取消预约，手机端再点确认会更新零行，提示刷新。
	res := s.db(r).Model(&storage.Booking{}).
		Scopes(scoped(r.Param("shop"))).
		Where("id=? AND status IN ?", r.Param("id"), from).
		Update("status", i.Status)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, problem{status: http.StatusConflict, message: "预约不存在或状态已变化，请刷新"}
	}
	return nil, nil
}
