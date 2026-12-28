package middleware

import (
	"go-study/internal/global"
	"fmt"
	"github.com/gin-gonic/gin"
)

func CloseNotifyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !global.GIN_CONFIG.Middleware.CloseNotify {
			c.Next()
			return
		}
		closeChan := c.Writer.CloseNotify()
		done := make(chan struct{})

		go func() {
			select {
			case <-closeChan:
				// 客户端断开，取消上下文
				global.GIN_LOG.Info(c.Request.Context(), fmt.Sprintf("Client disconnected; path:%s  ClientIP:%s", c.Request.URL.Path, c.ClientIP()))
			case <-done:
				return
			}
		}()

		c.Next()
		close(done)
	}
}
