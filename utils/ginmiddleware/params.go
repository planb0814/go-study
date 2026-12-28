package ginmiddleware

import (
	"github.com/bwmarrin/snowflake"
	"gorm.io/gorm/logger"
)

type GinMiddlewareParamsProvider interface {
	GetRouterPrefix() string
	GetSnowflakeNode() *snowflake.Node
	GetLogger() logger.Interface
	GetVersion() string
}
