package response

import (
	"fmt"
	"net/http"
	"time"

	"go-study/internal/constant"

	"go.uber.org/zap"
	"gorm.io/gorm/logger"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code      int         `json:"code"`
	Data      interface{} `json:"data"`
	Success   bool        `json:"success"`
	Msg       string      `json:"msg"`
	RequestId string      `json:"requestId"`
	SpanId    string      `json:"spanId"`
}

type RR[T interface{}] struct {
	Code      int    `json:"code"`
	Data      T      `json:"data"`
	Success   bool   `json:"success"`
	Msg       string `json:"msg"`
	RequestId string `json:"requestId"`
}

const (
	ERROR   = 10000
	SUCCESS = 0
)

func Result(code int, data interface{}, msg string, requestId string, c *gin.Context) {
	ctx := c.Request.Context()
	spanId, _ := ctx.Value(constant.CONTEXT_KEY_SPAN).(string)
	success := code == SUCCESS
	res := Response{
		code,
		data,
		success,
		msg,
		requestId,
		spanId,
	}
	if log, exist := c.Get("customLogger"); exist {
		if customLog, ok := log.(logger.Interface); ok {
			now := time.Now().UnixMilli()
			duration := int64(0)
			if startTime, exist := ctx.Value(constant.CONTEXT_KEY_EXECUTE_START_TIME).(int64); exist {
				duration = now - startTime
			}
			customLog.Info(c.Request.Context(), "", zap.Any("response", res), zap.Int64(constant.CONTEXT_KEY_SPAN_DURATION, duration))
		}
	}
	c.Header(constant.HEADER_KEY_RESPONSE_TIME, fmt.Sprint(time.Now().UnixMilli()))
	c.JSON(http.StatusOK, res)
}

func NoAuth(code int, data interface{}, msg string, c *gin.Context) {
	ctx := c.Request.Context()
	spanId, _ := ctx.Value(constant.CONTEXT_KEY_SPAN).(string)
	res := Response{
		code,
		data,
		false,
		msg,
		"",
		spanId,
	}
	if log, exist := c.Get("customLogger"); exist {
		if customLog, ok := log.(logger.Interface); ok {
			now := time.Now().UnixMilli()
			duration := int64(0)
			if startTime, exist := ctx.Value(constant.CONTEXT_KEY_EXECUTE_START_TIME).(int64); exist {
				duration = now - startTime
			}
			customLog.Info(c.Request.Context(), "", zap.Any("response", res), zap.Int64(constant.CONTEXT_KEY_SPAN_DURATION, duration))
		}
	}
	c.JSON(http.StatusUnauthorized, res)
}

func Ok(c *gin.Context) {
	requestId := c.GetString("requestId")
	Result(SUCCESS, map[string]interface{}{}, "操作成功", requestId, c)
}

func OkWithMessage(message string, c *gin.Context) {
	requestId := c.GetString("requestId")
	Result(SUCCESS, map[string]interface{}{}, message, requestId, c)
}

func OkWithData(data interface{}, c *gin.Context) {
	requestId := c.GetString("requestId")
	Result(SUCCESS, data, "查询成功", requestId, c)
}

func OkWithDetailed(data interface{}, message string, c *gin.Context) {
	requestId := c.GetString("requestId")
	Result(SUCCESS, data, message, requestId, c)
}

func Fail(c *gin.Context) {
	requestId := c.GetString("requestId")
	Result(ERROR, map[string]interface{}{}, "操作失败", requestId, c)
}

func FailWithMessage(message string, c *gin.Context) {
	requestId := c.GetString("requestId")
	Result(ERROR, map[string]interface{}{}, message, requestId, c)
}

func FailWithDetailed(data interface{}, message string, c *gin.Context) {
	requestId := c.GetString("requestId")
	Result(ERROR, data, message, requestId, c)
}

func FailWithError(err error, errCode int, c *gin.Context) {
	requestId := c.GetString("requestId")
	if errCode == 0 {
		errCode = ERROR
	}
	Result(errCode, map[string]interface{}{}, err.Error(), requestId, c)
}
