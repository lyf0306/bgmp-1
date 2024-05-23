package service

import (
	"github.com/bgmp/config"
	"github.com/bgmp/model"
	log "github.com/sirupsen/logrus"
	"time"
)

func TrySavePredict(userId uint, t model.Time) {
	bgs := model.GetBgBefore(config.DB, userId, t, 96)
	if len(bgs) < 96 {
		return
	}
	tmpTime := bgs[0].Time
	upTime := 33 * time.Minute
	for _, bg := range bgs {
		tmp2 := bg.Time
		diff := -1 * tmp2.Sub(tmpTime)
		if diff > upTime {
			return
		}
		tmpTime = tmp2
	}
	result := BgPredict(bgs)
	predict := model.PredictData{
		UserId:    userId,
		Value:     result[0].Value,
		PredictAt: time.Unix(result[0].Time, 0),
	}
	predict.Value /= MG_L_TO_MMOL_L
	err := predict.Create(config.DB)
	if err != nil {
		log.Error(err.Error())
		return
	}
}
