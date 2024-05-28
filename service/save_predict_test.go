package service

import (
	"github.com/bgmp/config"
	"github.com/bgmp/model"
	log "github.com/sirupsen/logrus"
	"testing"
	"time"
)

func TestGetBgs(t *testing.T) {
	config.Init()
	//bgs, err := GetBgs(6, model.Time{Time: time.Now()}, 5)
	//if err != nil {
	//	t.Error(err)
	//}
	//t.Log(len(bgs))
	//t.Log(bgs)
	//ids, err := model.GetUserIds(config.DB)
	//if err == nil {
	//	for _, id := range ids {
	var id uint
	id = 6
	TrySavePredict(id, model.Time{Time: time.Unix(1716653700, 0)})
	log.Infof("更新 %d 信息", id)
	//}
	//}
}
