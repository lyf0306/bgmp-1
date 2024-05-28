package model

import (
	"gorm.io/gorm"
	"time"
)

type Heart struct {
	gorm.Model
	UserId   uint      `json:"user_id"`
	Heart    int       `json:"heart"`
	TimeDate time.Time `json:"time_date"`
}

func (h *Heart) Create(db *gorm.DB) error {
	return db.Create(h).Error
}

func (h *Heart) Get(db gorm.DB) error {
	return db.First(h).Error
}

func (h *Heart) GetBefore(db *gorm.DB, before Time) error {
	return db.Where(Eq("user_id", h.UserId)).Where(LtEq("time_date", before.Time)).Order("time_date desc").Find(h).Error
}
