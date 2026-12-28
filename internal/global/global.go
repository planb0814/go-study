package global

import (
	"go-study/config"

	"github.com/bwmarrin/snowflake"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	GIN_DB                  *gorm.DB
	GIN_DBList              map[string]*gorm.DB
	GIN_REDIS               *redis.Client
	GIN_CONFIG              config.Server
	GIN_VP                  *viper.Viper
	GIN_LOG                 logger.Interface
	GIN_Snowflake_Node      *snowflake.Node
	GIN_VERSION             string
	GIN_MIDDLEWARE_PROVIDER = &MiddlewareProvider{}
)

func InitSnowflakeNode() {
	node, err := snowflake.NewNode(1)
	if err != nil {
		panic(err)
	}
	GIN_Snowflake_Node = node
}

func InitGlobal() {
	if GIN_DBList == nil {
		return
	}
	if db, ok := GIN_DBList["system"]; ok && db != nil {
		GIN_DB = db
	}
}

type MiddlewareProvider struct{}

func (m *MiddlewareProvider) GetRouterPrefix() string {
	return GIN_CONFIG.System.RouterPrefix
}

func (m *MiddlewareProvider) GetSnowflakeNode() *snowflake.Node {
	return GIN_Snowflake_Node
}

func (m *MiddlewareProvider) GetLogger() logger.Interface {
	return GIN_LOG
}

func (m *MiddlewareProvider) GetVersion() string {
	return GIN_VERSION
}
