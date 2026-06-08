package initialize

import (
	"flag"
	"fmt"

	"github.com/cngamesdk/shortlink/global"
	"github.com/spf13/viper"
)

func Config() {
	var configFile string
	flag.StringVar(&configFile, "c", "config.yaml", "配置文件路径")
	flag.Parse()

	v := viper.New()
	v.SetConfigFile(configFile)

	if err := v.ReadInConfig(); err != nil {
		panic(any(fmt.Sprintf("读取配置文件失败: %v", err)))
	}

	if err := v.Unmarshal(&global.CONFIG); err != nil {
		panic(any(fmt.Sprintf("解析配置文件失败: %v", err)))
	}
}
