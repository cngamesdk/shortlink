package initialize

import (
	"fmt"

	coreConfig "github.com/cngamesdk/go-core/config"
	"github.com/cngamesdk/shortlink/global"
)

func Mysql() {
	db, err := coreConfig.OpenMysql(global.CONFIG.Mysql)
	if err != nil {
		panic(any(fmt.Sprintf("连接MySQL失败: %v", err)))
	}
	global.DB = db
}
