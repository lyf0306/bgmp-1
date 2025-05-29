package model

import (
	"github.com/bgmp/config"
	"testing"
	"time"
)

func TestInsulinTherapy_GetById(t1 *testing.T) {
	config.Init()
	t := InsulinTherapy{
		UserId: 6,
	}
	tim := Time{
		Time: time.Now(),
	}
	err := t.GetBefore(config.DB, tim)
	if err != nil {
		t1.Error(err)
		return
	}
	t1.Log(t.BasalTdi)
}
