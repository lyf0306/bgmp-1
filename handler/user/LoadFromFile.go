package user

import (
	"github.com/bgmp/config"
	"github.com/bgmp/handler"
	"github.com/bgmp/handler/file"
	"github.com/bgmp/middleware"
	"github.com/bgmp/model"
	"github.com/bgmp/service"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"net/http"
	"strconv"
	"time"
)

func (b Base) SelectCols(c *gin.Context, req *ColsRequest) []string {
	i := req.Sid
	sid, err := model.ParseSid(i)
	if err != nil || sid == 0 {
		handler.ReplyError(c, http.StatusBadRequest, "arg[Sid] is invalid")
		c.Abort()
		return nil
	}
	f := &model.File{}
	f.Sid = sid
	err = f.Get(config.DB)
	if err != nil {
		handler.ReplyError(c, http.StatusBadRequest, "file is not found")
		c.Abort()
		return nil
	}
	excel, err := service.OpenExcel(f.Link)
	if err != nil {
		log.Error(err)
		handler.ReplyError(c, http.StatusInternalServerError, "failed to download file")
		c.Abort()
		return nil
	}
	defer excel.Close()

	sheet := excel.GetSheetList()[0]

	rows, err := excel.GetRows(sheet)
	if err != nil {
		handler.ReplyError(c, http.StatusInternalServerError, "failed to read excel")
		c.Abort()
		return nil
	}
	return rows[0]
}

type ColsRequest struct {
	Sid string `json:"sid"`
}

func (b Base) LoadData(c *gin.Context, req *FileDataRequest) string {
	i := req.Sid
	sid, err := model.ParseSid(i)
	if err != nil || sid == 0 {
		handler.ReplyError(c, http.StatusBadRequest, "arg[Sid] is invalid")
		return "false"
	}
	f := &model.File{}
	f.Sid = sid
	err = f.Get(config.DB)
	if err != nil {
		handler.ReplyError(c, http.StatusBadRequest, "file is not found")
		return "false"
	}
	excel, err := service.OpenExcel(f.Link)
	if err != nil {
		log.Error(err)
		handler.ReplyError(c, http.StatusInternalServerError, "failed to download file")
		return "false"
	}
	defer excel.Close()

	sheet := excel.GetSheetList()[0]

	t := req.Time
	value := req.Value
	times := make([]string, 0)
	values := make([]string, 0)
	cols, err := excel.Cols(sheet)
	for cols.Next() {
		col, _ := cols.Rows()
		if col[0] == t {
			times = col[1:]
		} else if col[0] == value {
			values = col[1:]
		}
	}
	//fmt.Println(times)
	//fmt.Println(values)

	bgs := make([]*model.Bg, 0)
	length := len(times)
	for index := 0; index < length; index++ {
		v, err := strconv.ParseFloat(values[index], 64)
		if err != nil {
			continue
		}

		actualTime, err := time.ParseInLocation(`2006/01/02 15:04:05`, times[index]+":00", time.Local)
		if err != nil {
			continue
		}
		bgs = append(bgs, &model.Bg{
			// 元数据
			BgMeta: model.BgMeta{
				// 从中间件中取到 id
				UserId: middleware.GetUserId(c),
			},
			BgField: model.BgField{
				Time:  actualTime,
				Value: v,
				Type:  1,
			},
		})
	}

	err = model.SaveBgsFromFile(bgs)
	if err != nil {
		handler.ReplyError(c, http.StatusInternalServerError, "failed to save file")
		return "false"
	}

	err = file.DeleteFile(sid)
	if err != nil {
		handler.ReplyError(c, http.StatusInternalServerError, "failed to delete file")
		return "false"
	}
	return "success"
}

type FileDataRequest struct {
	Sid   string `json:"sid"`
	Time  string `json:"time"`
	Value string `json:"value"`
}
