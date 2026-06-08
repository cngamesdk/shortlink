package model

import "time"

type OdsClickLog struct {
	Id        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	ShortCode string    `json:"short_code" gorm:"type:varchar(16);index;not null"`
	Ip        string    `json:"ip" gorm:"type:varchar(64)"`
	UserAgent string    `json:"user_agent" gorm:"type:varchar(512)"`
	Referer   string    `json:"referer" gorm:"type:varchar(1024)"`
	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;autoCreateTime"`
}

func (OdsClickLog) TableName() string {
	return "ods_click_log"
}
