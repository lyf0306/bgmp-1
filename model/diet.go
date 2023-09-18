package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"gorm.io/gorm"
)

type DietMeta struct {
	gorm.Model
	UserId uint `json:"user_id"`
}

type Diet struct {
	DietMeta
	DietField
}

const (
	Diet_Table  = "diets"
	Diet_Foods  = "foods"
	Diet_UserId = "user_id"
)

type DietField struct {
	PicId Sid   `json:"picId"`
	Foods Foods `json:"foods"`
}

func (d *Diet) Create(db *gorm.DB) error {
	return db.Create(d).Error
}

func (d *Diet) Get(db *gorm.DB) error {
	return db.First(d).Error
}

func (d *Diet) Delete(db *gorm.DB) error {
	return db.Delete(d).Error
}

func (d *Diet) Save(db *gorm.DB) error {
	return db.Save(d).Error
}

type Food struct {
	Name      string `json:"name"`
	Nutrition []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	} `json:"nutrition"`
}

type Foods struct {
	MaskSid  int64  `json:"maskSid"`
	FoodList []Food `json:"foodList"`
}

func (j *Foods) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal JSONB value:", value))
	}
	err := json.Unmarshal(bytes, &j)
	return err
}

func (j Foods) Value() (driver.Value, error) {
	return json.Marshal(j)
}

type DietView struct {
	ID    uint   `json:"id"`
	PicId Sid    `json:"picId"`
	Foods []Food `json:"foods"`
}

func FormatDietView(field *Diet) DietView {
	//var foods Foods
	//json.Unmarshal(field.Foods, &foods)
	return DietView{
		ID:    field.ID,
		PicId: field.PicId,
		Foods: field.Foods.FoodList,
	}
}
