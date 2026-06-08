package model

import "time"

type DimShortLink struct {
	Id          int64      `json:"id" gorm:"primaryKey;autoIncrement:true"`
	ShortCode   string     `json:"short_code" gorm:"type:varchar(16);uniqueIndex;not null"`
	OriginalUrl string     `json:"original_url" gorm:"type:text;not null"`
	Domain      string     `json:"domain" gorm:"type:varchar(255);not null"`
	Title       string     `json:"title" gorm:"type:varchar(255)"`
	Status      int8       `json:"status" gorm:"type:tinyint;default:1;not null;index"`
	ExpireAt    *time.Time `json:"expire_at" gorm:"type:datetime"`
	TotalClicks int64      `json:"total_clicks" gorm:"type:bigint;default:0"`
	Creator     string     `json:"creator" gorm:"type:varchar(64)"`
	CreatedAt   time.Time  `json:"created_at" gorm:"type:datetime;autoCreateTime"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"type:datetime;autoUpdateTime"`
}

func (DimShortLink) TableName() string {
	return "dim_short_link"
}
