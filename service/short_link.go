package service

import (
	"context"
	"fmt"
	"time"

	"github.com/cngamesdk/shortlink/global"
	"github.com/cngamesdk/shortlink/model"
	"go.uber.org/zap"
)

var snow *Snowflake

func InitSnowflake(machineID int64) {
	var err error
	snow, err = NewSnowflake(machineID)
	if err != nil {
		panic(any(fmt.Sprintf("初始化雪花算法失败: %v", err)))
	}
}

func GenerateShortCode() string {
	id := snow.Generate()
	code := Base62Encode(id)
	codeLen := global.CONFIG.ShortLink.CodeLength
	if codeLen > 0 && len(code) > codeLen {
		code = code[len(code)-codeLen:]
	}
	return code
}

type CreateShortLinkReq struct {
	OriginalUrl string `json:"original_url" binding:"required"`
	Title       string `json:"title"`
	ExpireDays  int    `json:"expire_days"`
}

type CreateShortLinkResp struct {
	ShortCode string `json:"short_code"`
	ShortUrl  string `json:"short_url"`
}

func CreateShortLink(ctx context.Context, req *CreateShortLinkReq, creator string) (*CreateShortLinkResp, error) {
	shortCode := GenerateShortCode()

	record := model.DimShortLink{
		ShortCode:   shortCode,
		OriginalUrl: req.OriginalUrl,
		Domain:      global.CONFIG.ShortLink.Domain,
		Title:       req.Title,
		Status:      1,
		Creator:     creator,
	}

	if req.ExpireDays > 0 {
		expire := time.Now().AddDate(0, 0, req.ExpireDays)
		record.ExpireAt = &expire
	} else if global.CONFIG.ShortLink.DefaultExpireDays > 0 {
		expire := time.Now().AddDate(0, 0, global.CONFIG.ShortLink.DefaultExpireDays)
		record.ExpireAt = &expire
	}

	if err := global.DB.WithContext(ctx).Create(&record).Error; err != nil {
		global.LOG.ErrorCtx(ctx, "创建短链接失败", zap.Error(err))
		return nil, err
	}

	// 写入Redis缓存
	cacheKey := fmt.Sprintf("%s:%s", global.CONFIG.Redis.Prefix, shortCode)
	var ttl time.Duration
	if record.ExpireAt != nil {
		ttl = time.Until(*record.ExpireAt)
	}
	if ttl > 0 {
		global.REDIS.Set(ctx, cacheKey, req.OriginalUrl, ttl)
	} else {
		global.REDIS.Set(ctx, cacheKey, req.OriginalUrl, 0)
	}

	return &CreateShortLinkResp{
		ShortCode: shortCode,
		ShortUrl:  fmt.Sprintf("%s/%s", global.CONFIG.ShortLink.Domain, shortCode),
	}, nil
}

type ShortLinkListReq struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	Title    string `json:"title"`
	Status   *int8  `json:"status"`
}

type ShortLinkListResp struct {
	List  []model.DimShortLink `json:"list"`
	Total int64                `json:"total"`
}

func ShortLinkList(ctx context.Context, req *ShortLinkListReq) (*ShortLinkListResp, error) {
	var list []model.DimShortLink
	var total int64

	db := global.DB.WithContext(ctx).Model(&model.DimShortLink{})
	if req.Title != "" {
		db = db.Where("title LIKE ?", "%"+req.Title+"%")
	}
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}

	if err := db.Count(&total).Error; err != nil {
		global.LOG.ErrorCtx(ctx, "查询短链接总数失败", zap.Error(err))
		return nil, err
	}

	if err := db.Order("id DESC").
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Find(&list).Error; err != nil {
		global.LOG.ErrorCtx(ctx, "查询短链接列表失败", zap.Error(err))
		return nil, err
	}

	return &ShortLinkListResp{List: list, Total: total}, nil
}

type UpdateShortLinkReq struct {
	Id     int64  `json:"id" binding:"required"`
	Title  string `json:"title"`
	Status *int8  `json:"status"`
}

func UpdateShortLink(ctx context.Context, req *UpdateShortLinkReq) error {
	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}

	if err := global.DB.WithContext(ctx).Model(&model.DimShortLink{}).
		Where("id = ?", req.Id).Updates(updates).Error; err != nil {
		global.LOG.ErrorCtx(ctx, "更新短链接失败", zap.Error(err))
		return err
	}

	// 如果禁用，删除缓存
	if req.Status != nil && *req.Status == 0 {
		var record model.DimShortLink
		global.DB.WithContext(ctx).Where("id = ?", req.Id).First(&record)
		if record.ShortCode != "" {
			cacheKey := fmt.Sprintf("%s:%s", global.CONFIG.Redis.Prefix, record.ShortCode)
			global.REDIS.Del(ctx, cacheKey)
		}
	}

	return nil
}

type ShortLinkDetailReq struct {
	Id int64 `json:"id" binding:"required"`
}

func ShortLinkDetail(ctx context.Context, id int64) (*model.DimShortLink, error) {
	var record model.DimShortLink
	if err := global.DB.WithContext(ctx).Where("id = ?", id).First(&record).Error; err != nil {
		global.LOG.ErrorCtx(ctx, "查询短链接详情失败", zap.Error(err))
		return nil, err
	}
	return &record, nil
}

func DeleteShortLink(ctx context.Context, id int64) error {
	var record model.DimShortLink
	if err := global.DB.WithContext(ctx).Where("id = ?", id).First(&record).Error; err != nil {
		global.LOG.ErrorCtx(ctx, "查询短链接失败", zap.Error(err))
		return err
	}

	if err := global.DB.WithContext(ctx).Delete(&model.DimShortLink{}, "id = ?", id).Error; err != nil {
		global.LOG.ErrorCtx(ctx, "删除短链接失败", zap.Error(err))
		return err
	}

	// 删除缓存
	cacheKey := fmt.Sprintf("%s:%s", global.CONFIG.Redis.Prefix, record.ShortCode)
	global.REDIS.Del(ctx, cacheKey)

	return nil
}
