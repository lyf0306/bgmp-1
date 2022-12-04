package model

import (
	"fmt"
	"github.com/bgmp/config"
	"gorm.io/gorm"
	"testing"
)

func init() {
	config.InitForTest()
}

func TestUser_Create(t *testing.T) {
	type fields struct {
		Model    gorm.Model
		Username string
		Avatar   string
		WechatId string
		Role     int
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr bool
	}{
		{
			name: "test_add_eric",
			fields: fields{
				WechatId: "Eric",
				Role:     0,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := &User{
				Model:    tt.fields.Model,
				Username: tt.fields.Username,
				Avatar:   tt.fields.Avatar,
				Role:     tt.fields.Role,
			}
			if err := u.Create(); (err != nil) != tt.wantErr {
				t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetUserByWechatId(t *testing.T) {
	type args struct {
		wechatId string
	}
	tests := []struct {
		name     string
		args     args
		wantUser uint
		wantErr  bool
	}{
		{
			name: "find_test",
			args: args{
				wechatId: "test",
			},
			wantUser: 1,
			wantErr:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotUser, err := GetUserByOpenId(tt.args.wechatId)
			fmt.Println()
			fmt.Println(err)
			fmt.Println()
			if (err != nil) != tt.wantErr {
				t.Errorf("GetUserByOpenId() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotUser.ID != tt.wantUser {
				t.Errorf("GetUserByOpenId() gotUser = %v, want %v", gotUser, tt.wantUser)
			}
		})
	}
}
