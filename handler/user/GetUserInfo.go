package user

import (
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/middleware"
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
)

func (b Base) GetUserInfo(c *gin.Context, req *GetUserInfoRequest) *GetUserInfoResponse {
	u := &model.User{}
	u.ID = middleware.GetUserId(c)
	err := u.Get(config.DB)
	if err != nil {
		handler.Errorf(c, "用户不存在")
		return nil
	}
	return &GetUserInfoResponse{
		Username: u.Username,
		Avatar:   u.Avatar,
	}
}

type GetUserInfoRequest struct {
}

type GetUserInfoResponse struct {
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
}
