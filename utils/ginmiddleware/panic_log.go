package ginmiddleware

import (
	"go-study/utils/logger"

	"github.com/gin-gonic/gin"
)

func PanicLog(provider GinMiddlewareParamsProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logger.PanicLog(c.Request.Context(), provider.GetLogger(), r)
			}
		}()
		c.Next()
	}
}
