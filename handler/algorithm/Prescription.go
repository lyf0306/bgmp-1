package algorithm

import (
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/middleware"
	"github.com/bgmp/model"
	"github.com/bgmp/service"
	"github.com/gin-gonic/gin"
)

func (b Base) Prescription(c *gin.Context, req *PrescriptionRequest) *PrescriptionResponse {
	userId := middleware.GetUserId(c)
	bgs := model.GetBgBefore(config.DB, userId, req.Time, 96)

	detail := &model.UserDetail{}
	detail.UserId = userId
	if err := detail.GetByUserId(config.DB); err != nil {
		handler.Errorf(c, err.Error())
		return nil
	}

	extra := transformExtra(detail)
	result, err := service.Prescription(bgs, extra)
	if err != nil {
		handler.Errorf(c, err.Error())
		return nil
	}
	return &PrescriptionResponse{
		PrescriptionResult: *result,
	}
}

type PrescriptionRequest struct {
	Time model.Time `json:"time"`
}

type PrescriptionResponse struct {
	service.PrescriptionResult
}
