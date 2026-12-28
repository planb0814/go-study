package config

type Middleware struct {
	CloseNotify bool `mapstructure:"close_notify" json:"close_notify" yaml:"close_notify"`
}
