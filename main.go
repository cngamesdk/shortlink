package main

import (
	"github.com/cngamesdk/shortlink/global"
	"github.com/cngamesdk/shortlink/initialize"
	"github.com/cngamesdk/shortlink/router"
	"github.com/cngamesdk/shortlink/service"
	"go.uber.org/zap"
)

func main() {
	// 加载配置
	initialize.Config()

	// 初始化日志
	initialize.Logger()
	global.LOG.Info("配置加载完成")

	// 初始化MySQL
	initialize.Mysql()
	global.LOG.Info("MySQL连接成功")

	// 自动迁移表
	initialize.Tables()
	global.LOG.Info("数据表迁移完成")

	// 初始化Redis
	initialize.Redis()
	global.LOG.Info("Redis连接成功")

	// 初始化雪花算法
	service.InitSnowflake(global.CONFIG.Snowflake.MachineID)
	global.LOG.Info("雪花算法初始化完成")

	// 启动异步点击日志写入
	service.InitClickLogger()

	// 启动点击数同步
	go service.SyncClickCounts()

	// 启动HTTP服务
	r := router.Setup()
	global.LOG.Info("服务启动", zap.String("addr", global.CONFIG.Server.Host))
	if err := r.Run(global.CONFIG.Server.Host); err != nil {
		global.LOG.Error("服务启动失败", zap.Error(err))
		panic(any(err))
	}
}
