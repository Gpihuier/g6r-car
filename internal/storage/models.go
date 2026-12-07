package storage

import "time"

type Shop struct {
	Slug    string `gorm:"primaryKey" json:"slug"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
}
type User struct {
	ID                int64
	Provider, Subject string
	PasswordHash      string
}
type Member struct {
	UserID int64  `gorm:"primaryKey;autoIncrement:false"`
	Shop   string `gorm:"primaryKey"`
	Role   string
}
type Session struct {
	Digest  []byte `gorm:"primaryKey"`
	UserID  int64
	Expires time.Time
}
type Invite struct {
	Digest  []byte `gorm:"primaryKey"`
	Shop    string
	Expires time.Time
}
type Vehicle struct {
	ID         int64    `json:"id"`
	Shop       string   `json:"-"`
	Model      string   `json:"model"`
	Registered string   `json:"registered"`
	KM         int      `gorm:"column:km" json:"km"`
	Price      int      `json:"price"`
	Notes      string   `json:"notes"`
	Photos     []string `gorm:"serializer:json;type:json" json:"photos"`
	Status     string   `json:"status"`
}
type Booking struct {
	ID         string    `gorm:"primaryKey" json:"id"`
	Shop       string    `json:"-"`
	Vehicle    int64     `json:"vehicle"`
	Buyer      int64     `json:"-"`
	RequestKey string    `json:"-"`
	Contact    string    `json:"contact"`
	Phone      string    `json:"phone"`
	Arrival    time.Time `json:"arrival"`
	Status     string    `json:"status"`
}
