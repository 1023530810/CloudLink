package model

import "time"

// Account 代表一个网盘帐号
type Account struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	ProviderType string    `json:"provider_type" gorm:"index"`
	Name         string    `json:"name"`
	Credentials  []byte    `json:"-" gorm:"type:blob"`
	Status       string    `json:"status" gorm:"default:active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName 指定表名前缀
func (Account) TableName() string {
	return "cl_account"
}
