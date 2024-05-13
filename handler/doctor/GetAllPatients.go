package doctor

import (
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
)

func (b Base) GetAllPatients(c *gin.Context, req *GetAllPatientsRequest) *GetAllPatientsResponse {
	users, err := model.GetUserByRole(config.DB, model.Patient)
	if err != nil {
		handler.Errorf(c, err.Error())
		return nil
	}
	var res GetAllPatientsResponse
	for _, user := range users {
		res.Patients = append(res.Patients, user.GetUserVO())
	}
	return &res
}

type GetAllPatientsRequest struct {
}

type GetAllPatientsResponse struct {
	Patients []*model.UserVO `json:"patients"`
}
