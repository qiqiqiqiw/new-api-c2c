package model

import (
	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

const (
	SellerKeyStatusPending  = 0
	SellerKeyStatusApproved = 1
	SellerKeyStatusRejected = 2
	SellerKeyStatusDisabled = 3
	SellerKeyStatusBanned   = 4
)

type SellerKey struct {
	Id           int            `json:"id" gorm:"primaryKey"`
	UserId       int            `json:"user_id" gorm:"index"`
	Key          string         `json:"-" gorm:"type:text;not null"`
	BaseURL      string         `json:"base_url" gorm:"type:varchar(512)"`
	Type         int            `json:"type" gorm:"index;default:0"`
	Models       string         `json:"models" gorm:"type:text"`
	Groups       string         `json:"groups" gorm:"type:varchar(256);default:'default'"`
	Status       int            `json:"status" gorm:"index;default:0"`
	ChannelId    int            `json:"channel_id" gorm:"default:0"`
	RejectReason string         `json:"reject_reason" gorm:"type:text"`
	CreatedAt    int64          `json:"created_at" gorm:"bigint"`
	UpdatedAt    int64          `json:"updated_at" gorm:"bigint"`
	ReviewedAt   int64          `json:"reviewed_at" gorm:"bigint"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

func (s *SellerKey) BeforeCreate(tx *gorm.DB) error {
	now := common.GetTimestamp()
	s.CreatedAt = now
	s.UpdatedAt = now
	return nil
}

func (s *SellerKey) BeforeUpdate(tx *gorm.DB) error {
	s.UpdatedAt = common.GetTimestamp()
	return nil
}

func (s *SellerKey) Insert() error {
	return DB.Create(s).Error
}

func (s *SellerKey) Update() error {
	return DB.Save(s).Error
}

func GetSellerKeyById(id, userId int) (*SellerKey, error) {
	var key SellerKey
	err := DB.Where("id = ? AND user_id = ?", id, userId).First(&key).Error
	return &key, err
}

func GetSellerKeyByIdOnly(id int) (*SellerKey, error) {
	var key SellerKey
	err := DB.Where("id = ?", id).First(&key).Error
	return &key, err
}

func GetSellerKeyByChannelId(channelId, sellerId int) (*SellerKey, error) {
	var key SellerKey
	err := DB.Where("channel_id = ? AND user_id = ?", channelId, sellerId).First(&key).Error
	return &key, err
}

func GetSellerKeysByUserId(userId int) ([]SellerKey, error) {
	var keys []SellerKey
	err := DB.Where("user_id = ?", userId).Order("id DESC").Find(&keys).Error
	return keys, err
}

func CountUserSellerKeys(userId int) (int64, error) {
	var count int64
	err := DB.Model(&SellerKey{}).Where("user_id = ? AND status != ?", userId, SellerKeyStatusRejected).Count(&count).Error
	return count, err
}

func DeleteSellerKeyById(id, userId int) error {
	return DB.Where("id = ? AND user_id = ?", id, userId).Delete(&SellerKey{}).Error
}

func GetAllSellerKeys(status int, p, size int) ([]SellerKey, int64, error) {
	var keys []SellerKey
	var total int64
	query := DB.Model(&SellerKey{})
	if status >= 0 {
		query = query.Where("status = ?", status)
	}
	query.Count(&total)
	err := query.Order("id DESC").Offset((p - 1) * size).Limit(size).Find(&keys).Error
	return keys, total, err
}

func BanSellerKey(id int) error {
	return DB.Model(&SellerKey{}).Where("id = ?", id).Update("status", SellerKeyStatusBanned).Error
}
