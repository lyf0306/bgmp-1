package model

import (
	"github.com/bgmp/config"
	"testing"
)

func TestUserDetail_GetByUserId(t *testing.T) {
	config.Init()
	//userd := UserDetail{UserId: 6}
	//err := userd.GetByUserId(config.DB)
	//if err != nil {
	//	t.Errorf(err.Error())
	//}
	//t.Log(userd)
	var details []UserDetail
	config.DB.Scan(&details)

	_ = config.DB.Table("user_details").Find(&details).Error
	for index, detail := range details {
		config.DB.Model(&detail).Where(Eq("patient_number", detail.PatientNumber)).Update("user_id", index+1)
	}

}
