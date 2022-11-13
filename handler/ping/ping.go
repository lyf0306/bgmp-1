package ping

import (
	"github.com/bgmp/handler"
	"github.com/gin-gonic/gin"
)

type Base struct{}

func DefaultHandler(c *gin.Context) {
	handler.Dispatch(c, Base{})
}

func (b Base) Ping(req *PingRequest) PingResponse {
	return PingResponse{
		Value: "Pong",
		Echo:  req.Echo,
	}
}

type PingRequest struct {
	Echo string `json:"Echo"`
}

type PingResponse struct {
	Value string `json:"Value"`
	Echo  string `json:"Echo"`
}
