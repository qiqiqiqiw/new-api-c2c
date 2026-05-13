package model

import (
	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

const (
	SellerWithdrawalStatusPending   = 0
	SellerWithdrawalStatusApproved  = 1
	SellerWithdrawalStatusRejected  = 2
	SellerWithdrawalStatusCompleted = 3
)

type SellerWithdrawal struct {
	Id             int64   `json:"id" gorm:"primaryKey"`
	UserId         int     `json:"user_id" gorm:"index"`
	Amount         int64   `json:"amount"`
	Currency       string  `json:"currency" gorm:"type:varchar(16)"`
	RealAmount     float64 `json:"real_amount"`
	PaymentMethod  string  `json:"payment_method" gorm:"type:varchar(32)"`
	PaymentAccount string  `json:"payment_account" gorm:"type:varchar(256)"`
	Status         int     `json:"status" gorm:"index;default:0"`
	RejectReason   string  `json:"reject_reason" gorm:"type:text"`
	CreatedAt      int64   `json:"created_at" gorm:"bigint"`
	ProcessedAt    int64   `json:"processed_at" gorm:"bigint"`
}

func (w *SellerWithdrawal) BeforeCreate(tx *gorm.DB) error {
	w.CreatedAt = common.GetTimestamp()
	return nil
}

func (w *SellerWithdrawal) Insert() error {
	return DB.Create(w).Error
}

func (w *SellerWithdrawal) Update() error {
	return DB.Save(w).Error
}

func GetSellerWithdrawals(userId int, p, size int) ([]SellerWithdrawal, int64, error) {
	var withdrawals []SellerWithdrawal
	var total int64
	query := DB.Model(&SellerWithdrawal{}).Where("user_id = ?", userId)
	query.Count(&total)
	err := query.Order("id DESC").Offset((p - 1) * size).Limit(size).Find(&withdrawals).Error
	return withdrawals, total, err
}

func GetAllSellerWithdrawals(status int, p, size int) ([]SellerWithdrawal, int64, error) {
	var withdrawals []SellerWithdrawal
	var total int64
	query := DB.Model(&SellerWithdrawal{})
	if status >= 0 {
		query = query.Where("status = ?", status)
	}
	query.Count(&total)
	err := query.Order("id DESC").Offset((p - 1) * size).Limit(size).Find(&withdrawals).Error
	return withdrawals, total, err
}
