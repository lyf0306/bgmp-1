package doctor

import (
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
)

func (b Base) CreatePatient(c *gin.Context, req *CreatePatientRequest) *CreatePatientResponse {
	user := &model.User{
		Username: req.Name,
		Phone:    req.Phone,
	}
	err := user.Create(config.DB)
	if err != nil {
		handler.Errorf(c, err.Error())
		return nil
	}
	return &CreatePatientResponse{ID: user.ID}
}

type CreatePatientRequest struct {
	Name  string
	Phone string
}

type CreatePatientResponse struct {
	ID uint
}
