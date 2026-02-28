package model

import (
	"database/sql"
	"time"
)

// Share 代表一个分享记录
type Share struct {
	ID           uint         `json:"id" gorm:"primaryKey"`
	AccountID    uint         `json:"account_id" gorm:"index"`
	ProviderType string       `json:"provider_type"`
	FileIDs      string       `json:"file_ids" gorm:"type:text"`
	ShareURL     string       `json:"share_url"`
	SharePwd     string       `json:"share_pwd"`
	Expiration   sql.NullTime `json:"expiration"`
	CreatedAt    time.Time    `json:"created_at"`
}

// TableName 指定表名前缀
func (Share) TableName() string {
	return "cl_share"
}
