package handler

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
	"reflect"
)

type Response struct {
	RequestId string `json:"RequestId"`
	Code      int    `json:"Code"`
	Message   any    `json:"Message"`
}

func Dispatch(c *gin.Context, base any) {
	queries := c.Request.URL.Query()
	body := c.GetStringMapString("RequestBody")

	method := reflect.ValueOf(base).MethodByName(c.GetString("Action"))
	if !method.IsValid() {
		ReplyString(c, http.StatusNotFound, "request action does not exist")
	} else {
		Type := method.Type()
		param := Type.In(0).Elem()
		ptr := reflect.New(param)
		for i := param.NumField() - 1; i >= 0; i-- {
			fieldTag := param.Field(i).Tag.Get("json")
			str := ""
			if v, ok := body[fieldTag]; ok {
				str = v
			} else {
				if len(queries[fieldTag]) != 0 {
					str = queries[fieldTag][0]
				}
			}
			field := ptr.Elem().FieldByName(param.Field(i).Name)
			if str != "" {
				if ptr.Elem().FieldByName(param.Field(i).Name).Kind() == reflect.String {
					field.SetString(str)
				} else {
					err := json.Unmarshal([]byte(str), field.Interface())
					if err != nil {
						ReplyString(c, http.StatusBadRequest, "failed to parse request body")
						return
					}
				}
			}
			//ptr.Elem().FieldByName(param.Field(i).Name).Set(reflect.ValueOf("xxx"))
		}
		rst := method.Call([]reflect.Value{ptr})[0]
		c.JSON(http.StatusOK, Response{
			RequestId: c.GetString("RequestId"),
			Code:      http.StatusOK,
			Message:   rst.Interface(),
		})
	}
}

func ReplyString(c *gin.Context, code int, msg string) {
	c.JSON(code, Response{
		RequestId: c.GetString("RequestId"),
		Code:      code,
		Message:   msg,
	})
}
