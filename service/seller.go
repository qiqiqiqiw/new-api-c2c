package service

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"gorm.io/gorm"
)

// ValidateAndCreateSellerKey 自动验证卖家 API key，通过后创建 Channel
func ValidateAndCreateSellerKey(sellerKeyId int, rawKey string) {
	sellerKey, err := model.GetSellerKeyByIdOnly(sellerKeyId)
	if err != nil {
		return
	}
	rawKey = strings.TrimSpace(rawKey)
	if rawKey == "" {
		rawKey, err = common.AesGcmDecrypt(sellerKey.Key)
		if err != nil {
			rejectSellerKey(sellerKey, fmt.Sprintf("解密 key 失败: %v", err))
			return
		}
	}

	// 1. 连通性验证：用第一个模型做最小化请求
	models := normalizeSellerModels(sellerKey.Models)
	if len(models) == 0 {
		rejectSellerKey(sellerKey, "未提供任何模型")
		return
	}

	testModel := models[0]
	if err := testSellerKey(sellerKey.Type, rawKey, sellerKey.BaseURL, testModel); err != nil {
		rejectSellerKey(sellerKey, fmt.Sprintf("API key 验证失败: %v", err))
		return
	}

	// 2. 验证各个模型（跳过已验证的第一个）
	var validModels []string
	validModels = append(validModels, testModel)
	for _, m := range models[1:] {
		if err := testSellerKey(sellerKey.Type, rawKey, sellerKey.BaseURL, m); err == nil {
			validModels = append(validModels, m)
		}
	}

	latestSellerKey, err := model.GetSellerKeyByIdOnly(sellerKey.Id)
	if err != nil || latestSellerKey.Status != model.SellerKeyStatusPending {
		return
	}
	sellerKey = latestSellerKey

	// 3. 创建 Channel。卖家渠道的 key 继续以密文落库，路由转发前再解密。
	baseURL := sellerKey.BaseURL
	channel := &model.Channel{
		Type:     sellerKey.Type,
		Key:      sellerKey.Key,
		Models:   strings.Join(validModels, ","),
		Group:    sellerKey.Groups,
		Status:   common.ChannelStatusEnabled,
		Name:     fmt.Sprintf("seller-%d", sellerKey.UserId),
		SellerId: sellerKey.UserId,
	}
	if baseURL != "" {
		channel.BaseURL = &baseURL
	}
	if err := channel.Insert(); err != nil {
		rejectSellerKey(sellerKey, fmt.Sprintf("创建 Channel 失败: %v", err))
		return
	}
	model.InitChannelCache()

	// 4. 更新 SellerKey 状态
	now := common.GetTimestamp()
	result := model.DB.Model(&model.SellerKey{}).
		Where("id = ? AND status = ?", sellerKey.Id, model.SellerKeyStatusPending).
		Updates(map[string]interface{}{
			"status":      model.SellerKeyStatusApproved,
			"channel_id":  channel.Id,
			"models":      strings.Join(validModels, ","),
			"reviewed_at": now,
			"updated_at":  now,
		})
	if result.Error != nil || result.RowsAffected == 0 {
		model.BatchDeleteChannels([]int{channel.Id})
		model.InitChannelCache()
		return
	}

	// 5. 更新用户卖家状态
	model.DB.Model(&model.User{}).Where("id = ?", sellerKey.UserId).
		Update("seller_status", 1)
}

func normalizeSellerModels(models string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, modelName := range strings.Split(models, ",") {
		modelName = strings.TrimSpace(modelName)
		if modelName == "" || seen[modelName] {
			continue
		}
		seen[modelName] = true
		result = append(result, modelName)
	}
	return result
}

func rejectSellerKey(sellerKey *model.SellerKey, reason string) {
	now := common.GetTimestamp()
	model.DB.Model(&model.SellerKey{}).
		Where("id = ? AND status = ?", sellerKey.Id, model.SellerKeyStatusPending).
		Updates(map[string]interface{}{
			"status":        model.SellerKeyStatusRejected,
			"reject_reason": reason,
			"reviewed_at":   now,
			"updated_at":    now,
		})
}

// testSellerKey 对单个模型做最小化连通性测试
func testSellerKey(channelType int, key string, baseURL string, testModel string) error {
	apiURL := buildTestURL(channelType, baseURL, testModel)
	if apiURL == "" {
		return fmt.Errorf("该渠道类型 (%d) 需要填写自定义 Base URL", channelType)
	}

	requestBody, err := buildTestRequestBody(channelType, testModel)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(requestBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	setTestAuthHeader(req, channelType, key)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		return nil
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return fmt.Errorf("上游返回错误 (status=%d): %s", resp.StatusCode, string(body))
}

func buildTestRequestBody(channelType int, testModel string) ([]byte, error) {
	var payload any
	switch channelType {
	case constant.ChannelTypeGemini:
		payload = map[string]any{
			"contents": []map[string]any{
				{
					"parts": []map[string]string{
						{"text": "hi"},
					},
				},
			},
			"generationConfig": map[string]int{
				"maxOutputTokens": 1,
			},
		}
	default:
		payload = map[string]any{
			"model":      testModel,
			"max_tokens": 1,
			"messages": []map[string]string{
				{"role": "user", "content": "hi"},
			},
		}
	}
	return common.Marshal(payload)
}

func buildTestURL(channelType int, baseURL string, model string) string {
	// 确定 base URL：优先使用卖家自定义，其次使用系统默认
	base := strings.TrimRight(baseURL, "/")
	if base == "" {
		if channelType >= 0 && channelType < len(constant.ChannelBaseURLs) {
			base = constant.ChannelBaseURLs[channelType]
		}
		if base == "" {
			return ""
		}
	}

	switch channelType {
	case constant.ChannelTypeAnthropic:
		return base + "/v1/messages"
	case constant.ChannelTypeGemini:
		return fmt.Sprintf("%s/v1beta/models/%s:generateContent", base, model)
	default: // OpenAI 兼容（覆盖 DeepSeek/OpenRouter/Mistral/Xai/SiliconFlow 等）
		return base + "/v1/chat/completions"
	}
}

func setTestAuthHeader(req *http.Request, channelType int, key string) {
	switch channelType {
	case constant.ChannelTypeAnthropic:
		req.Header.Set("x-api-key", key)
		req.Header.Set("anthropic-version", "2023-06-01")
	case constant.ChannelTypeGemini:
		req.Header.Set("x-goog-api-key", key)
	default: // OpenAI 兼容
		req.Header.Set("Authorization", "Bearer "+key)
	}
}

// SettleSellerEarning 请求结算后计算卖家分成
func SettleSellerEarning(channelId int, actualQuota int, logId int64, modelName string, promptTokens, completionTokens int) {
	channel, err := model.GetChannelById(channelId, false)
	if err != nil || channel.SellerId == 0 {
		return
	}

	ratio := operation_setting.GetSellerRevenueRatio()
	earned := int64(float64(actualQuota) * ratio)
	if earned <= 0 {
		return
	}

	sellerKeyId := 0
	if sellerKey, err := model.GetSellerKeyByChannelId(channelId, channel.SellerId); err == nil {
		sellerKeyId = sellerKey.Id
	}

	earning := &model.SellerEarning{
		SellerId:         channel.SellerId,
		SellerKeyId:      sellerKeyId,
		LogId:            logId,
		EarnedQuota:      earned,
		Model:            modelName,
		PromptTokens:     promptTokens,
		CompletionTokens: completionTokens,
	}
	_ = model.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(earning).Error; err != nil {
			return err
		}
		return tx.Model(&model.User{}).Where("id = ?", channel.SellerId).
			Updates(map[string]interface{}{
				"seller_earnings": gorm.Expr("seller_earnings + ?", earned),
				"seller_balance":  gorm.Expr("seller_balance + ?", earned),
			}).Error
	})
}
