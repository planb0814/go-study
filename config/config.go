package config

type Server struct {
	Zap        Zap             `mapstructure:"zap" json:"zap" yaml:"zap"`
	Redis      Redis           `mapstructure:"redis" json:"redis" yaml:"redis"`
	System     System          `mapstructure:"system" json:"system" yaml:"system"`
	Version    Version         `mapstructure:"version" json:"version" yaml:"version"`
	Mysql      Mysql           `mapstructure:"mysql" json:"mysql" yaml:"mysql"`
	DBList     []SpecializedDB `mapstructure:"db-list" json:"db-list" yaml:"db-list"`
	Cors       CORS            `mapstructure:"cors" json:"cors" yaml:"cors"`
	Middleware Middleware      `mapstructure:"middleware" json:"middleware" yaml:"middleware"`
}
