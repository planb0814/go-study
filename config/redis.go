package config

type Redis struct {
	Addr         string `mapstructure:"addr" json:"addr" yaml:"addr"`                             // 服务器地址:端口
	Password     string `mapstructure:"password" json:"password" yaml:"password"`                 // 密码
	DB           int    `mapstructure:"db" json:"db" yaml:"db"`                                   // redis的哪个数据库
	PoolSize     int    `mapstructure:"pool-size" json:"poolSize" yaml:"pool-size"`               // 连接池大小
	MinIdleConns int    `mapstructure:"min-idle-conns" json:"minIdleConns" yaml:"min-idle-conns"` // 最小空闲连接数
	MaxConnAge   int    `mapstructure:"max-conn-age" json:"maxConnAge" yaml:"max-conn-age"`       // 连接的最大空闲时间,0 表示不限制
}
