package response

import (
	"net/http"

	"github.com/cngamesdk/shortlink/global"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
)

const (
	CodeSuccess  = 1
	CodeError    = 100000
	CodeParamErr = 100003
	CodeNotFound = 100004
)

type Response struct {
	Code      int         `json:"code"`
	Msg       string      `json:"msg"`
	Data      interface{} `json:"data"`
	RequestId string      `json:"request_id"`
}

func getRequestId(c *gin.Context) string {
	return cast.ToString(c.Value(global.CONFIG.Common.CtxRequestIdKey))
}

func OkWithData(data interface{}, c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code:      CodeSuccess,
		Msg:       "success",
		Data:      data,
		RequestId: getRequestId(c),
	})
}

func Ok(c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code:      CodeSuccess,
		Msg:       "success",
		RequestId: getRequestId(c),
	})
}

func FailWithMessage(msg string, c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code:      CodeError,
		Msg:       msg,
		RequestId: getRequestId(c),
	})
}

func FailWithCode(code int, msg string, c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code:      code,
		Msg:       msg,
		RequestId: getRequestId(c),
	})
}
