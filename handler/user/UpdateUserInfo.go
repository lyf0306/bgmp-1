package user

import (
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/middleware"
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func (b Base) UpdateUserInfo(c *gin.Context, req *UpdateUserInfoRequest) *UpdateUserInfoResponse {
	u := &model.User{}
	u.ID = middleware.GetUserId(c)
	err := u.Get(config.DB)
	if err != nil {
		handler.Errorf(c, "用户不存在")
		return nil
	}
	if req.Username != "" {
		u.Username = req.Username
	}
	if req.Avatar != "" {
		u.Avatar = req.Avatar
	}
	err = u.Save(config.DB)
	if err != nil {
		handler.Errorf(c, "更新用户信息失败")
		log.Error(err)
		return nil
	}

	return &UpdateUserInfoResponse{}
}

type UpdateUserInfoRequest struct {
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
}

type UpdateUserInfoResponse struct {
}
