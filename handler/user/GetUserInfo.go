package user

import (
	"github.com/bgmp/handler"
	"github.com/bgmp/middleware"
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
)

func (b Base) GetUserInfo(c *gin.Context, req *GetUserInfoRequest) *GetUserInfoResponse {
	user, err := model.GetUserById(middleware.GetUserId(c))
	if err != nil {
		handler.Errorf(c, "用户不存在")
		return nil
	}
	return &GetUserInfoResponse{
		Username: user.Username,
		Avatar:   user.Avatar,
	}
}

type GetUserInfoRequest struct {
}

type GetUserInfoResponse struct {
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
}
