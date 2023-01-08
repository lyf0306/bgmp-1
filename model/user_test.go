package model

import (
	"fmt"
	"github.com/bgmp/config"
	"testing"
	"time"
)

func init() {
	config.InitForTest()
}

func TestUser_Create(t *testing.T) {
	now := time.Now().Unix()
	fmt.Println(now)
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
