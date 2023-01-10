package user

import (
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/middleware"
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"time"
)

func (b Base) AddBg(c *gin.Context, req *AddBgRequest) *AddBgResponse {
	bg := model.Bg{
		BgMeta: model.BgMeta{
			UserId: middleware.GetUserId(c),
		},
		BgField: model.BgField{
			Time:  time.Unix(req.Time, 0),
			Value: req.Value,
			Type:  req.Type,
		},
	}
	err := bg.Create(config.DB)
	if err != nil {
		handler.Errorf(c, "添加记录失败")
		log.Error(err)
		return nil
	}
	return &AddBgResponse{
		Id: bg.ID,
	}
}

type AddBgRequest struct {
	Time  int64        `json:"time"`
	Value float64      `json:"value"`
	Type  model.BgType `json:"type"`
}

type AddBgResponse struct {
	Id uint `json:"id"`
}
