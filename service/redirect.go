package service

import (
	"context"
	"fmt"
	"time"

	"github.com/cngamesdk/shortlink/global"
	"github.com/cngamesdk/shortlink/model"
	"go.uber.org/zap"
)

var clickChan chan model.OdsClickLog

func InitClickLogger() {
	clickChan = make(chan model.OdsClickLog, 10000)
	go batchInsertClickLogs()
}

func batchInsertClickLogs() {
	batch := make([]model.OdsClickLog, 0, 100)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case log := <-clickChan:
			batch = append(batch, log)
			if len(batch) >= 100 {
				flushClickLogs(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				flushClickLogs(batch)
				batch = batch[:0]
			}
		}
	}
}

func flushClickLogs(logs []model.OdsClickLog) {
	if err := global.DB.Create(&logs).Error; err != nil {
		global.LOG.Error("批量写入点击日志失败", zap.Error(err))
	}
}

func Redirect(ctx context.Context, shortCode string) (string, error) {
	// 先查Redis
	cacheKey := fmt.Sprintf("%s:%s", global.CONFIG.Redis.Prefix, shortCode)
	url, err := global.REDIS.Get(ctx, cacheKey).Result()
	if err == nil && url != "" {
		return url, nil
	}

	// 缓存未命中，查MySQL
	var record model.DimShortLink
	if err := global.DB.WithContext(ctx).
		Where("short_code = ? AND status = 1", shortCode).
		First(&record).Error; err != nil {
		global.LOG.WarnCtx(ctx, "短链接不存在或已禁用", zap.String("short_code", shortCode))
		return "", fmt.Errorf("短链接不存在")
	}

	// 过期检查
	if record.ExpireAt != nil && record.ExpireAt.Before(time.Now()) {
		global.LOG.InfoCtx(ctx, "短链接已过期", zap.String("short_code", shortCode))
		return "", fmt.Errorf("短链接已过期")
	}

	// 回写Redis
	var ttl time.Duration
	if record.ExpireAt != nil {
		ttl = time.Until(*record.ExpireAt)
	}
	if ttl > 0 {
		global.REDIS.Set(ctx, cacheKey, record.OriginalUrl, ttl)
	} else {
		global.REDIS.Set(ctx, cacheKey, record.OriginalUrl, 24*time.Hour)
	}

	return record.OriginalUrl, nil
}

func RecordClick(shortCode, ip, userAgent, referer string) {
	clickChan <- model.OdsClickLog{
		ShortCode: shortCode,
		Ip:        ip,
		UserAgent: userAgent,
		Referer:   referer,
	}

	// 异步递增点击数
	cacheKey := fmt.Sprintf("%s:clicks:%s", global.CONFIG.Redis.Prefix, shortCode)
	global.REDIS.Incr(context.Background(), cacheKey)
}

func SyncClickCounts() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		ctx := context.Background()
		iter := global.REDIS.Scan(ctx, 0, fmt.Sprintf("%s:clicks:*", global.CONFIG.Redis.Prefix), 100).Iterator()
		for iter.Next(ctx) {
			key := iter.Val()
			shortCode := key[len(fmt.Sprintf("%s:clicks:", global.CONFIG.Redis.Prefix)):]
			count, err := global.REDIS.GetDel(ctx, key).Int64()
			if err != nil || count == 0 {
				continue
			}
			global.DB.Model(&model.DimShortLink{}).
				Where("short_code = ?", shortCode).
				UpdateColumn("total_clicks", global.DB.Raw("total_clicks + ?", count))
		}
	}
}
