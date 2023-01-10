package model

import (
	"gorm.io/gorm"
	"strings"
	"time"
)

const (
	MalBgType = iota
	// 空腹
	EmptyStomach
	// 早餐后
	AfterBreakfast
	// 上午加餐
	MorningExtra
	// 午餐前
	BeforeLunch
	// 午餐后
	AfterLunch
	// 下午加餐
	AfternoonExtra
	// 晚餐前
	BeforeDinner
	// 晚餐后
	AfterDinner
	// 晚间加餐
	NightExtra
	// 睡前
	BeforeSleep
	// 夜间
	Night
)

type BgMeta struct {
	gorm.Model
	UserId uint `json:"user_id"`
}

type Bg struct {
	BgMeta
	BgField
}

const (
	Bg_Table  = "bgs"
	Bg_Time   = "time"
	Bg_Value  = "value"
	Bg_Type   = "type"
	Bg_UserId = "user_id"
)

type BgField struct {
	Time  time.Time `json:"time"`
	Value float64   `json:"value"`
	Type  BgType    `json:"type"`
}

func (b *Bg) Create(db *gorm.DB) error {
	return db.Create(b).Error
}

func (b *Bg) Delete(db *gorm.DB) error {
	return db.Delete(b).Error
}

type BgView struct {
	Type string `json:"type"`
	BgField
}

func ListBgs(db *gorm.DB, where map[string]any) []BgField {
	var bgs []BgField
	db.Table(Bg_Table).Where(where).Order(Bg_Time + " DESC").Find(&bgs)
	return bgs
}

func ListBgViews(db *gorm.DB, where map[string]any) []BgView {
	var bgs []BgView
	rows := ListBgs(db, where)
	for i := range rows {
		if rows[i].Type == MalBgType {
			continue
		}
		bgs = append(bgs, BgView{
			Type:    FormatBgType(rows[i].Type),
			BgField: rows[i],
		})
	}
	return bgs
}

type BgType int

func (id *BgType) UnmarshalJSON(data []byte) error {
	raw := strings.Trim(string(data), "\"")
	*id = ParseBgType(raw)
	return nil
}

func ParseBgType(t string) BgType {
	switch t {
	case "空腹":
		return EmptyStomach
	case "早餐后":
		return AfterBreakfast
	case "上午加餐":
		return MorningExtra
	case "午餐前":
		return BeforeLunch
	case "午餐后":
		return AfterLunch
	case "下午加餐":
		return AfternoonExtra
	case "晚餐前":
		return BeforeDinner
	case "晚餐后":
		return AfterDinner
	case "晚间加餐":
		return NightExtra
	case "睡前":
		return BeforeSleep
	case "夜间":
		return Night
	}

	return MalBgType
}

func FormatBgType(t BgType) string {
	switch t {
	case EmptyStomach:
		return "空腹"
	case AfterBreakfast:
		return "早餐后"
	case MorningExtra:
		return "上午加餐"
	case BeforeLunch:
		return "午餐前"
	case AfterLunch:
		return "午餐后"
	case AfternoonExtra:
		return "下午加餐"
	case BeforeDinner:
		return "晚餐前"
	case AfterDinner:
		return "晚餐后"
	case NightExtra:
		return "晚间加餐"
	case BeforeSleep:
		return "睡前"
	case Night:
		return "夜间"
	}

	return ""
}
