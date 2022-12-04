package model

import (
	"errors"
	"fmt"
	"github.com/bgmp/config"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const (
	Patient = 1
	Doctor
)

type User struct {
	gorm.Model
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
	OpenId   string `json:"openId"`
	Role     int    `json:"role"`
}

func (u *User) Create() error {
	return config.DB.Create(u).Error
}

func GetUserById(id uint) (user *User, err error) {
	var users []User
	config.DB.Where("id = ?", id).Find(&users)
	if len(users) != 1 {
		log.Info("the number of matched users is not 1")
		err = errors.New("the number of matched users is not 1")
		return
	}
	user = &users[0]
	return
}

func GetUserByOpenId(openid string) (user *User, err error) {
	log.Info("openid " + openid)
	var users []User
	config.DB.Where("open_id = ?", openid).Find(&users)
	if len(users) == 0 {
		log.Info(fmt.Sprintf("用户 %s 不存在", openid))
		err = errors.New("用户不存在")
		return
	}
	user = &users[0]
	return
}
