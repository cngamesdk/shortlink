package global

import (
	"github.com/cngamesdk/go-core/log"
	"github.com/cngamesdk/shortlink/config"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	CONFIG config.Config
	LOG    log.MyLogger
	DB     *gorm.DB
	REDIS  *redis.Client
)
