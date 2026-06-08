package initialize

import (
	"github.com/cngamesdk/shortlink/global"
	"github.com/cngamesdk/shortlink/model"
	"go.uber.org/zap"
)

func Tables() {
	err := global.DB.AutoMigrate(
		&model.DimShortLink{},
		&model.OdsClickLog{},
	)
	if err != nil {
		global.LOG.Error("自动迁移表失败", zap.Error(err))
		panic(any(err))
	}
}
