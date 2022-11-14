package main

import (
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
	"net/http"
)

func main() {
	// gin
	g := gin.New()
	Load(g)

	// log rotation
	log.SetOutput(&lumberjack.Logger{
		Filename:   "log/bgmp.log",
		MaxSize:    10, // megabytes
		MaxBackups: 3,
		MaxAge:     28, //days
	})

	// TODO viper.GetString("addr")
	addr := ":8765"

	log.Infof("Start to listening the incoming requests on http address: %s", addr)
	log.Info(http.ListenAndServe(addr, g).Error())
}
