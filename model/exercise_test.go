package model

import (
	"github.com/bgmp/config"
	"testing"
	"time"
)

func TestGetTotalCalorie(t *testing.T) {
	config.Init()
	db := config.DB
	end := time.Now()
	delta := -24 * 7 * time.Hour
	start := end.Add(delta)
	t.Log(start)
	t.Log(end)
	res := GetDataDaysCount(db, start, end)
	t.Log(res)
}
