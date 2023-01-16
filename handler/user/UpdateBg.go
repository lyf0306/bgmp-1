package user

import (
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func (b Base) UpdateBg(c *gin.Context, req *UpdateBgRequest) *UpdateBgResponse {
	bg := &model.Bg{}
	bg.ID = req.Id
	err := bg.Get(config.DB)
	if err != nil {
		handler.Errorf(c, "记录不存在")
		return nil
	}
	if req.Time.Unix() != 0 {
		bg.Time = req.Time.Time
	}
	if req.Value != 0 {
		bg.Value = req.Value
	}
	if req.Type != model.MalBgType {
		bg.Type = req.Type
	}
	err = bg.Save(config.DB)
	if err != nil {
		handler.Errorf(c, "更新记录失败")
		log.Error(err)
		return nil
	}
	return &UpdateBgResponse{}
}

type UpdateBgRequest struct {
	Id    uint         `json:"id"`
	Time  model.Time   `json:"time"`
	Value float64      `json:"value"`
	Type  model.BgType `json:"type"`
}

type UpdateBgResponse struct {
}
