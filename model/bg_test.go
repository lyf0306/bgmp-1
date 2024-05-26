package model

import (
	"github.com/bgmp/config"
	"testing"
)

func TestGetFilters(t *testing.T) {
	config.Init()
	filters, err := GetFilters(config.DB, 2024, 2, 6)
	if err != nil {
		t.Error(err.Error())
		return
	}
	t.Log(filters)
}
