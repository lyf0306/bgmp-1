package file

import (
	"encoding/json"
	"fmt"
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/model"
	"github.com/bgmp/service"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func SegRec(c *gin.Context) {
	i := c.Request.URL.Query().Get("Sid")
	num := c.Request.URL.Query().Get("Num")
	sid, err := model.ParseSid(i)
	if err != nil || sid == 0 {
		handler.ReplyError(c, http.StatusBadRequest, "arg[Sid] is invalid")
		return
	}
	f := &model.File{}
	f.Sid = sid
	err = f.Get(config.DB)
	content, err := service.DownloadFile(f.Link)
	if err != nil {
		log.Error(err)
		handler.ReplyError(c, http.StatusInternalServerError, "failed to download file")
		return
	}
	ext := ""
	if f.Type == "image/png" {
		ext = ".png"
	} else {
		ext = ".jpg"
	}
	path := viper.GetString("segpath")
	name := f.Name+ext
	err = os.WriteFile(filepath.Join(path, name), content, 0666)
	if err != nil {
		log.Error(err)
		handler.ReplyError(c, http.StatusInternalServerError, "failed to prepare image")
		return
	}

	url := fmt.Sprintf(viper.GetString("segback"), name, num)
	log.Info(url)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		handler.ReplyError(c, http.StatusInternalServerError, "failed to seg rec")
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	rsp := SegResp{}
	err = json.Unmarshal(body, &rsp)
	if err != nil {
		return
	}

	c.JSON(http.StatusOK, rsp)
}

type SegResp struct {
	Results [][]string `json:"results"`
}
