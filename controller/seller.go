package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SellerKeyRequest struct {
	Type    int    `json:"type" binding:"required"`
	Key     string `json:"key" binding:"required"`
	BaseURL string `json:"base_url"`
	Models  string `json:"models" binding:"required"`
}

func SubmitSellerKey(c *gin.Context) {
	if !operation_setting.IsSellerEnabled() {
		common.ApiError(c, fmt.Errorf("卖家功能暂未开放"))
		return
	}

	var req SellerKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	req.Key = strings.TrimSpace(req.Key)
	req.BaseURL = strings.TrimSpace(req.BaseURL)
	req.Models = strings.TrimSpace(req.Models)
	if req.Type <= constant.ChannelTypeUnknown || req.Type >= constant.ChannelTypeDummy {
		common.ApiError(c, fmt.Errorf("无效的 provider 类型: %d", req.Type))
		return
	}
	if req.Key == "" || req.Models == "" {
		common.ApiError(c, fmt.Errorf("key 和 models 不能为空"))
		return
	}

	userId := c.GetInt("id")

	// 检查 key 数量限制
	count, err := model.CountUserSellerKeys(userId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if int(count) >= operation_setting.GetSellerMaxKeys() {
		common.ApiError(c, fmt.Errorf("已达最大 key 数量限制 (%d)", operation_setting.GetSellerMaxKeys()))
		return
	}

	// 检查 provider 类型限制
	allowedTypes := operation_setting.GetSellerAllowedTypes()
	if allowedTypes != "" {
		allowed := false
		for _, t := range strings.Split(allowedTypes, ",") {
			t = strings.TrimSpace(t)
			if t != "" {
				if v, _ := strconv.Atoi(t); v == req.Type {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			common.ApiError(c, fmt.Errorf("不允许的 provider 类型: %d", req.Type))
			return
		}
	}

	encryptedKey, err := common.AesGcmEncrypt(req.Key)
	if err != nil {
		common.ApiError(c, fmt.Errorf("加密 key 失败: %v", err))
		return
	}

	sellerKey := &model.SellerKey{
		UserId:  userId,
		Key:     encryptedKey,
		BaseURL: req.BaseURL,
		Type:    req.Type,
		Models:  req.Models,
		Groups:  "default",
		Status:  model.SellerKeyStatusPending,
	}
	if err := sellerKey.Insert(); err != nil {
		common.ApiError(c, err)
		return
	}

	// 异步验证，不阻塞响应
	go service.ValidateAndCreateSellerKey(sellerKey.Id, req.Key)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "已提交，正在验证中，请稍后查看结果",
		"data":    sellerKey,
	})
}

func GetSellerKeys(c *gin.Context) {
	userId := c.GetInt("id")
	keys, err := model.GetSellerKeysByUserId(userId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    keys,
	})
}

func DisableSellerKey(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userId := c.GetInt("id")

	sellerKey, err := model.GetSellerKeyById(id, userId)
	if err != nil {
		common.ApiError(c, fmt.Errorf("key 不存在"))
		return
	}

	if sellerKey.Status != model.SellerKeyStatusApproved {
		common.ApiError(c, fmt.Errorf("只能禁用已通过验证的 key"))
		return
	}

	// 禁用对应 Channel
	if sellerKey.ChannelId > 0 {
		model.UpdateChannelStatus(sellerKey.ChannelId, "", common.ChannelStatusManuallyDisabled, "seller disabled")
	}

	sellerKey.Status = model.SellerKeyStatusDisabled
	sellerKey.Update()

	c.JSON(http.StatusOK, gin.H{"success": true, "message": ""})
}

func EnableSellerKey(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userId := c.GetInt("id")

	sellerKey, err := model.GetSellerKeyById(id, userId)
	if err != nil {
		common.ApiError(c, fmt.Errorf("key 不存在"))
		return
	}

	if sellerKey.Status != model.SellerKeyStatusDisabled {
		common.ApiError(c, fmt.Errorf("只能启用已禁用的 key"))
		return
	}

	// 启用对应 Channel
	if sellerKey.ChannelId > 0 {
		model.UpdateChannelStatus(sellerKey.ChannelId, "", common.ChannelStatusEnabled, "")
	}

	sellerKey.Status = model.SellerKeyStatusApproved
	sellerKey.Update()

	c.JSON(http.StatusOK, gin.H{"success": true, "message": ""})
}

func DeleteSellerKey(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userId := c.GetInt("id")

	sellerKey, err := model.GetSellerKeyById(id, userId)
	if err != nil {
		common.ApiError(c, fmt.Errorf("key 不存在"))
		return
	}

	// 删除对应 Channel
	if sellerKey.ChannelId > 0 {
		if err := model.BatchDeleteChannels([]int{sellerKey.ChannelId}); err != nil {
			common.ApiError(c, err)
			return
		}
		model.InitChannelCache()
	}

	if err := model.DeleteSellerKeyById(id, userId); err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": ""})
}

func GetSellerEarnings(c *gin.Context) {
	userId := c.GetInt("id")
	p, _ := strconv.Atoi(c.DefaultQuery("p", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if p < 1 {
		p = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	earnings, total, err := model.GetSellerEarnings(userId, p, size)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"items": earnings,
			"total": total,
		},
	})
}

func GetSellerEarningsSummary(c *gin.Context) {
	userId := c.GetInt("id")
	var user model.User
	if err := model.DB.Where("id = ?", userId).First(&user).Error; err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"seller_earnings":  user.SellerEarnings,
			"seller_balance":   user.SellerBalance,
			"seller_withdrawn": user.SellerWithdrawn,
			"seller_frozen":    user.SellerFrozen,
		},
	})
}

type WithdrawalRequest struct {
	Amount         int64   `json:"amount" binding:"required,min=1"`
	Currency       string  `json:"currency" binding:"required"`
	RealAmount     float64 `json:"real_amount"`
	PaymentMethod  string  `json:"payment_method" binding:"required"`
	PaymentAccount string  `json:"payment_account" binding:"required"`
}

var errInsufficientSellerBalance = errors.New("可提现余额不足")

func SubmitWithdrawal(c *gin.Context) {
	var req WithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}

	userId := c.GetInt("id")
	minWithdrawal := operation_setting.GetSellerMinWithdrawal()
	if req.Amount < minWithdrawal {
		common.ApiError(c, fmt.Errorf("最低提现额度为 %d", minWithdrawal))
		return
	}

	err := model.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.User{}).
			Where("id = ? AND seller_balance >= ?", userId, req.Amount).
			Updates(map[string]interface{}{
				"seller_balance": gorm.Expr("seller_balance - ?", req.Amount),
				"seller_frozen":  gorm.Expr("seller_frozen + ?", req.Amount),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errInsufficientSellerBalance
		}

		withdrawal := &model.SellerWithdrawal{
			UserId:         userId,
			Amount:         req.Amount,
			Currency:       req.Currency,
			RealAmount:     req.RealAmount,
			PaymentMethod:  req.PaymentMethod,
			PaymentAccount: req.PaymentAccount,
			Status:         model.SellerWithdrawalStatusPending,
		}
		if err := tx.Create(withdrawal).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errInsufficientSellerBalance) {
			common.ApiError(c, fmt.Errorf("可提现余额不足"))
			return
		}
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "提现申请已提交，等待审核",
	})
}

func GetSellerWithdrawals(c *gin.Context) {
	userId := c.GetInt("id")
	p, _ := strconv.Atoi(c.DefaultQuery("p", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if p < 1 {
		p = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	withdrawals, total, err := model.GetSellerWithdrawals(userId, p, size)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"items": withdrawals,
			"total": total,
		},
	})
}
