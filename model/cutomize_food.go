package model

import "gorm.io/gorm"

type CustomizeFood struct {
	ID     uint    `json:"id"`
	Name   string  `json:"name"`
	Weight float32 `json:"weight"`
	UserId uint    `json:"user_id"`
}

func (d *CustomizeFood) Create(db *gorm.DB) error {
	return db.Create(d).Error
}

func (d *CustomizeFood) Get(db *gorm.DB) error {
	return db.First(d).Error
}

func (d *CustomizeFood) Delete(db *gorm.DB) error {
	return db.Delete(d).Error
}
