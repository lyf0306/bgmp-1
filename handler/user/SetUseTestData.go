package user

import (
	"github.com/bgmp/config"
	"github.com/gin-gonic/gin"
)

func (b Base) SetUseTestData(c *gin.Context, req *SetUseTestDataRequest) *SetUseTestDataResponse {
	enable := req.Enable
	config.SetUseTestData(enable)
	return &SetUseTestDataResponse{}
}

type SetUseTestDataRequest struct {
	Enable bool
}

type SetUseTestDataResponse struct {
}
