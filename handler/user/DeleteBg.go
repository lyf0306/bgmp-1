package user

import (
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func (b Base) DeleteBg(c *gin.Context, req *DeleteBgRequest) *DeleteBgResponse {
	tx := config.DB.Begin()
	defer tx.Commit()
	var err error
	for _, id := range req.Ids {
		bg := &model.Bg{}
		bg.ID = id
		err = bg.Delete(tx)
		if err != nil {
			tx.Rollback()
			handler.Errorf(c, "删除记录失败")
			log.Error(err)
			break
		}
	}
	return &DeleteBgResponse{}
}

type DeleteBgRequest struct {
	Ids []uint `json:"ids"`
}

type DeleteBgResponse struct {
}
