package config

import coreConfig "github.com/cngamesdk/go-core/config"

type Config struct {
	Server    Server                  `mapstructure:"server" json:"server" yaml:"server"`
	ShortLink ShortLink               `mapstructure:"shortlink" json:"shortlink" yaml:"shortlink"`
	Snowflake Snowflake               `mapstructure:"snowflake" json:"snowflake" yaml:"snowflake"`
	Mysql     coreConfig.MySql        `mapstructure:"mysql" json:"mysql" yaml:"mysql"`
	Redis     Redis                   `mapstructure:"redis" json:"redis" yaml:"redis"`
	Log       coreConfig.FileLog      `mapstructure:"log" json:"log" yaml:"log"`
	Common    coreConfig.CommonConfig `mapstructure:"common" json:"common" yaml:"common"`
}

type Server struct {
	Host string `mapstructure:"host" json:"host" yaml:"host"`
}

type ShortLink struct {
	Domain            string `mapstructure:"domain" json:"domain" yaml:"domain"`
	CodeLength        int    `mapstructure:"code-length" json:"code-length" yaml:"code-length"`
	DefaultExpireDays int    `mapstructure:"default-expire-days" json:"default-expire-days" yaml:"default-expire-days"`
}

type Snowflake struct {
	MachineID int64 `mapstructure:"machine-id" json:"machine-id" yaml:"machine-id"`
}

type Redis struct {
	Addr     string `mapstructure:"addr" json:"addr" yaml:"addr"`
	Password string `mapstructure:"password" json:"password" yaml:"password"`
	DB       int    `mapstructure:"db" json:"db" yaml:"db"`
	Prefix   string `mapstructure:"prefix" json:"prefix" yaml:"prefix"`
}
