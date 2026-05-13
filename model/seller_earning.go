package model

import (
	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

type SellerEarning struct {
	Id               int64  `json:"id" gorm:"primaryKey"`
	SellerId         int    `json:"seller_id" gorm:"index"`
	SellerKeyId      int    `json:"seller_key_id" gorm:"index"`
	LogId            int64  `json:"log_id"`
	EarnedQuota      int64  `json:"earned_quota"`
	Model            string `json:"model" gorm:"type:varchar(128)"`
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
	CreatedAt        int64  `json:"created_at" gorm:"bigint"`
}

func (e *SellerEarning) BeforeCreate(tx *gorm.DB) error {
	e.CreatedAt = common.GetTimestamp()
	return nil
}

func InsertSellerEarning(earning *SellerEarning) error {
	return DB.Create(earning).Error
}

func GetSellerEarnings(sellerId int, p, size int) ([]SellerEarning, int64, error) {
	var earnings []SellerEarning
	var total int64
	query := DB.Model(&SellerEarning{}).Where("seller_id = ?", sellerId)
	query.Count(&total)
	err := query.Order("id DESC").Offset((p - 1) * size).Limit(size).Find(&earnings).Error
	return earnings, total, err
}
