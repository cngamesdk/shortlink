package initialize

import (
	coreLog "github.com/cngamesdk/go-core/log"
	"github.com/cngamesdk/shortlink/global"
)

func Logger() {
	zapLogger := coreLog.NewFileZapLogger(global.CONFIG.Log)
	global.LOG = coreLog.MyLogger{
		Logger:          zapLogger,
		CtxRequestIdKey: global.CONFIG.Common.CtxRequestIdKey,
	}
}
