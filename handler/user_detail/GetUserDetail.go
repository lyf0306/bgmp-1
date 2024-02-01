package user_detail

import (
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func (b Base) GetUserDetail(c *gin.Context, req *GetUserDetailRequest) *GetUserDetailResponse {
	detail := &model.UserDetail{}
	detail.PatientNumber = req.PatientNumber
	err := detail.GetByNumber(config.DB)
	if err != nil {
		handler.Errorf(c, "获取记录失败")
		log.Error(err)
		return nil
	}
	detail.BMI = detail.Weight / (detail.Height * detail.Height)
	return &GetUserDetailResponse{
		UserDetail: *detail,
	}
}

type GetUserDetailRequest struct {
	PatientNumber string `json:"patient_number"`
}

type GetUserDetailResponse struct {
	UserDetail model.UserDetail `json:"user_detail"`
}
