package operation_setting

import "github.com/QuantumNous/new-api/setting/config"

type SellerSetting struct {
	Enabled       bool    `json:"enabled"`
	RevenueRatio  float64 `json:"revenue_ratio"`
	MinWithdrawal int64   `json:"min_withdrawal"`
	MaxKeys       int     `json:"max_keys"`
	AllowedTypes  string  `json:"allowed_types"`
}

var sellerSetting = SellerSetting{
	Enabled:       false,
	RevenueRatio:  0.7,
	MinWithdrawal: 1000000,
	MaxKeys:       10,
	AllowedTypes:  "",
}

func init() {
	config.GlobalConfig.Register("seller_setting", &sellerSetting)
}

func GetSellerSetting() *SellerSetting {
	return &sellerSetting
}

func IsSellerEnabled() bool          { return GetSellerSetting().Enabled }
func GetSellerRevenueRatio() float64 { return GetSellerSetting().RevenueRatio }
func GetSellerMinWithdrawal() int64  { return GetSellerSetting().MinWithdrawal }
func GetSellerMaxKeys() int          { return GetSellerSetting().MaxKeys }
func GetSellerAllowedTypes() string  { return GetSellerSetting().AllowedTypes }
