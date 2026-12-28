package ginmiddleware

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"time"

	"go-study/internal/constant"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func RequestLog(provider GinMiddlewareParamsProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			bodyBytes, _ := io.ReadAll(c.Request.Body)
			defer c.Request.Body.Close()
			if len(bodyBytes) > 0 {
				bodyStr := string(bodyBytes)
				bodyStr = strings.ReplaceAll(bodyStr, " ", "")
				bodyStr = strings.ReplaceAll(bodyStr, "\n", "")
				bodyStr = strings.ReplaceAll(bodyStr, "\t", "")
				bodyStr = strings.ReplaceAll(bodyStr, "\r", "")
				now := time.Now().UnixMilli()
				duration := int64(0)
				requestStartTime := c.GetHeader(constant.HEADER_KEY_REQUEST_START_TIME)
				if requestStartTime != "" {
					startTime, _ := strconv.ParseInt(requestStartTime, 10, 64)
					duration = now - startTime
				}
				provider.GetLogger().Info(c.Request.Context(), "", zap.String("request", bodyStr), zap.Int64(constant.CONTEXT_KEY_NETWORK_DURATION, duration))
			}
			c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		}
		if c.Request.Header != nil {
			header := c.Request.Header
			marshal, err := json.Marshal(header)
			if err == nil {
				now := time.Now().UnixMilli()
				duration := int64(0)
				requestStartTime := c.GetHeader(constant.HEADER_KEY_REQUEST_START_TIME)
				if requestStartTime != "" {
					startTime, _ := strconv.ParseInt(requestStartTime, 10, 64)
					duration = now - startTime
				}
				provider.GetLogger().Info(c.Request.Context(), "", zap.String("header", string(marshal)), zap.Int64(constant.CONTEXT_KEY_NETWORK_DURATION, duration))
			}
		}
		c.Next()
	}
}
