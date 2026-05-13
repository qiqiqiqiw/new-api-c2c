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
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AdminGetSellerKeys(c *gin.Context) {
	p, _ := strconv.Atoi(c.DefaultQuery("p", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	status, _ := strconv.Atoi(c.DefaultQuery("status", "-1"))

	keys, total, err := model.GetAllSellerKeys(status, p, size)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"items": keys,
			"total": total,
		},
	})
}

func AdminBanSellerKey(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	sellerKey, err := model.GetSellerKeyByIdOnly(id)
	if err != nil {
		common.ApiError(c, fmt.Errorf("key 不存在"))
		return
	}

	// 禁用对应 Channel
	if sellerKey.ChannelId > 0 {
		model.UpdateChannelStatus(sellerKey.ChannelId, "", common.ChannelStatusManuallyDisabled, "seller key banned")
	}

	if err := model.BanSellerKey(id); err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": ""})
}

func AdminGetSellerWithdrawals(c *gin.Context) {
	p, _ := strconv.Atoi(c.DefaultQuery("p", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	status, _ := strconv.Atoi(c.DefaultQuery("status", "-1"))

	withdrawals, total, err := model.GetAllSellerWithdrawals(status, p, size)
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

func AdminApproveWithdrawal(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var withdrawal model.SellerWithdrawal
	if err := model.DB.Where("id = ?", id).First(&withdrawal).Error; err != nil {
		common.ApiError(c, fmt.Errorf("提现记录不存在"))
		return
	}

	if withdrawal.Status != model.SellerWithdrawalStatusPending {
		common.ApiError(c, fmt.Errorf("该提现记录不在待审核状态"))
		return
	}

	err := model.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.User{}).
			Where("id = ? AND seller_frozen >= ?", withdrawal.UserId, withdrawal.Amount).
			Updates(map[string]interface{}{
				"seller_frozen":    gorm.Expr("seller_frozen - ?", withdrawal.Amount),
				"seller_withdrawn": gorm.Expr("seller_withdrawn + ?", withdrawal.Amount),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("卖家冻结余额不足")
		}

		result = tx.Model(&model.SellerWithdrawal{}).
			Where("id = ? AND status = ?", withdrawal.Id, model.SellerWithdrawalStatusPending).
			Updates(map[string]interface{}{
				"status":       model.SellerWithdrawalStatusCompleted,
				"processed_at": common.GetTimestamp(),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("该提现记录不在待审核状态")
		}
		return nil
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": ""})
}

func AdminRejectWithdrawal(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if req.Reason == "" {
		common.ApiError(c, fmt.Errorf("拒绝原因不能为空"))
		return
	}

	var withdrawal model.SellerWithdrawal
	if err := model.DB.Where("id = ?", id).First(&withdrawal).Error; err != nil {
		common.ApiError(c, fmt.Errorf("提现记录不存在"))
		return
	}

	if withdrawal.Status != model.SellerWithdrawalStatusPending {
		common.ApiError(c, fmt.Errorf("该提现记录不在待审核状态"))
		return
	}

	err := model.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.User{}).
			Where("id = ? AND seller_frozen >= ?", withdrawal.UserId, withdrawal.Amount).
			Updates(map[string]interface{}{
				"seller_frozen":  gorm.Expr("seller_frozen - ?", withdrawal.Amount),
				"seller_balance": gorm.Expr("seller_balance + ?", withdrawal.Amount),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("卖家冻结余额不足")
		}

		result = tx.Model(&model.SellerWithdrawal{}).
			Where("id = ? AND status = ?", withdrawal.Id, model.SellerWithdrawalStatusPending).
			Updates(map[string]interface{}{
				"status":        model.SellerWithdrawalStatusRejected,
				"reject_reason": req.Reason,
				"processed_at":  common.GetTimestamp(),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("该提现记录不在待审核状态")
		}
		return nil
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": ""})
}

func AdminGetSellerSettings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    operation_setting.GetSellerSetting(),
	})
}

func AdminUpdateSellerSettings(c *gin.Context) {
	var req operation_setting.SellerSetting
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	req.AllowedTypes = strings.TrimSpace(req.AllowedTypes)

	setting := operation_setting.GetSellerSetting()
	setting.Enabled = req.Enabled
	if req.RevenueRatio < 0 {
		req.RevenueRatio = 0
	}
	if req.RevenueRatio > 1 {
		req.RevenueRatio = 1
	}
	if req.MinWithdrawal < 0 {
		req.MinWithdrawal = 0
	}
	if req.MaxKeys < 1 {
		req.MaxKeys = 1
	}
	if req.AllowedTypes != "" {
		for _, t := range strings.Split(req.AllowedTypes, ",") {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			typeID, parseErr := strconv.Atoi(t)
			if parseErr != nil || typeID <= 0 || typeID >= constant.ChannelTypeDummy {
				common.ApiError(c, fmt.Errorf("无效的 provider 类型: %s", t))
				return
			}
		}
	}
	setting.RevenueRatio = req.RevenueRatio
	setting.MinWithdrawal = req.MinWithdrawal
	setting.MaxKeys = req.MaxKeys
	setting.AllowedTypes = req.AllowedTypes

	if err := model.UpdateOption("seller_setting.enabled", strconv.FormatBool(setting.Enabled)); err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.UpdateOption("seller_setting.revenue_ratio", strconv.FormatFloat(setting.RevenueRatio, 'f', -1, 64)); err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.UpdateOption("seller_setting.min_withdrawal", strconv.FormatInt(setting.MinWithdrawal, 10)); err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.UpdateOption("seller_setting.max_keys", strconv.Itoa(setting.MaxKeys)); err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.UpdateOption("seller_setting.allowed_types", setting.AllowedTypes); err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": ""})
}
