package ping

import (
	"github.com/bgmp/handler"
	"github.com/gin-gonic/gin"
)

type Base struct{}

func DefaultHandler(c *gin.Context) {
	handler.Dispatch(c, Base{})
}

// Ping godoc
//
//	@Summary ping test
//	@Description ping pong echo
//	@Tags Ping
//	@Accept json
//	@Produce json
//	@Param  Action  query string true "Ping"
//	@Param  Echo    query string false "返回与输入的 Echo 一致的内容"
//	@Success 200 {object} ping.PingResponse
//	@Router /ping [get]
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
