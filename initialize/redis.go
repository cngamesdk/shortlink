package initialize

import (
	"context"
	"fmt"

	"github.com/cngamesdk/shortlink/global"
	"github.com/redis/go-redis/v9"
)

func Redis() {
	client := redis.NewClient(&redis.Options{
		Addr:     global.CONFIG.Redis.Addr,
		Password: global.CONFIG.Redis.Password,
		DB:       global.CONFIG.Redis.DB,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		panic(any(fmt.Sprintf("连接Redis失败: %v", err)))
	}

	global.REDIS = client
}
