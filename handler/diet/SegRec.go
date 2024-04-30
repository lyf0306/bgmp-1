package diet

import (
	"encoding/json"
	"fmt"
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/middleware"
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"io"
	"net/http"
)

func (b Base) SegRec(c *gin.Context, req *SegRecRequest) *SegRecResponse {
	num := req.Num
	sid := req.Sid

	// 请求 python
	url := fmt.Sprintf(viper.GetString("segback"), sid.String(), num)
	log.Info(url)
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		handler.Errorf(c, err.Error())
		return nil
	}
	client := &http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		handler.Errorf(c, err.Error())
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		handler.Errorf(c, "failed to seg rec")
		log.Error("resp error is ", resp)
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		handler.Errorf(c, err.Error())
		return nil
	}
	rsp := SegBackResponse{}
	err = json.Unmarshal(body, &rsp)
	if err != nil {
		handler.Errorf(c, err.Error())
		return nil
	}

	foods := model.Foods{
		MaskSid:  int64(rsp.MaskSid),
		FoodList: nil,
	}
	//bytes, _ := json.Marshal(foods)
	diet := model.Diet{
		DietMeta: model.DietMeta{
			UserId: middleware.GetUserId(c),
		},
		DietField: model.DietField{
			PicId: sid,
			Foods: foods,
		},
	}
	err = diet.Create(config.DB)
	if err != nil {
		log.Error(err)
		handler.Errorf(c, "failed to create diet")
		return nil
	}

	return &SegRecResponse{
		DietId:  diet.ID,
		Results: rsp.Results,
	}
}

type Result struct {
	Food   int      `json:"food"`
	Region string   `json:"region"`
	Top5   []string `json:"top5"`
}

type SegBackResponse struct {
	MaskSid model.Sid `json:"maskSid"`
	Results []Result  `json:"results"`
}

type SegRecResponse struct {
	DietId  uint     `json:"dietId"`
	Results []Result `json:"results"`
}

type SegRecRequest struct {
	Sid model.Sid `json:"sid"`
	Num int       `json:"num"`
}
