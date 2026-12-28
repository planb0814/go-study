package ginmiddleware

import (
	"context"
	"time"

	"go-study/internal/constant"

	"github.com/gin-gonic/gin"
)

func CommTrace(provider GinMiddlewareParamsProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId := c.GetHeader("tenant_id")
		if tenantId == "" {
			tenantId = "000000"
		}
		c.Set("tenant_id", tenantId)
		traceId := c.GetHeader(constant.HEADER_KEY_TRACE)
		snowflakeNode := provider.GetSnowflakeNode()
		if snowflakeNode == nil {
			panic("snowflake node is nil")
		}
		spanId := provider.GetRouterPrefix() + " " + snowflakeNode.Generate().String()
		c.Set("requestId", spanId)
		parentSpanId := c.GetHeader(constant.HEADER_KEY_PARENT_SPAN)
		c.Header(constant.HEADER_KEY_SPAN, spanId)
		c.Set(constant.CONTEXT_KEY_CUSTOMLOGGER, provider.GetLogger())
		oldCtx := c.Request.Context()

		now := time.Now().UnixMilli()
		newCtx := context.WithValue(oldCtx, constant.CONTEXT_KEY_TRACE, traceId)
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_SPAN, spanId)
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_REQUEST_ID, spanId)
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_PARENT_SPAN, parentSpanId)
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_METHOD, c.Request.Method)
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_PATH, c.Request.URL.Path)
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_VERSION, provider.GetVersion())
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_PROJECT, c.GetHeader(constant.HEADER_KEY_PROJECT))
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_CALLER_SERVICE_NAME, c.GetHeader(constant.HEADER_KEY_CALLER_SERVICE_NAME))
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_CALLER_IP, c.ClientIP())
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_EXECUTE_START_TIME, now)
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_SPAN_START_TIME, now)
		newCtx = context.WithValue(newCtx, constant.CONTEXT_KEY_TENANT_ID, tenantId)
		c.Request = c.Request.WithContext(newCtx)

		c.Next()
	}
}
