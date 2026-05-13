# C2C Token 转售平台设计文档

## 概述

将现有 AI API 网关改造为 C2C token 转售平台，允许个人卖家将自己的上游 API key（OpenAI、Claude、Gemini 等）挂到平台上，平台统一定价，买家无感知地使用卖家的 key，卖家按使用量获得分成收益。

### 核心原则

- **买家无感知：** 卖家的 Channel 与管理员的 Channel 混合路由，买家完全不感知来源
- **平台统一定价：** 价格由平台控制，卖家无定价权
- **自动验证：** 卖家提交 key 后由程序自动验证有效性，无需管理员审核
- **最小改动：** 现有的 Channel、路由、计费、Relay 层尽量不动，卖家功能作为独立模块叠加

## 方案选型

**方案 B：新增 SellerKey 模型，验证通过后自动生成 Channel**

- 新增 `SellerKey` 模型，代表卖家提交的 API key
- 验证通过后自动创建对应的 `Channel` 并纳入路由
- SellerKey 记录卖家信息、收益、状态；Channel 只负责路由
- 现有 Channel、路由、计费逻辑基本不用动

## 数据模型

### SellerKey（卖家提交的 API key）

```go
type SellerKey struct {
    Id            int       `json:"id" gorm:"primaryKey"`
    UserId        int       `json:"user_id" gorm:"index"`
    Key           string    `json:"-" gorm:"type:varchar(512)"`       // 上游 API key，加密存储
    BaseURL       string    `json:"base_url" gorm:"type:varchar(512)"`
    Type          int       `json:"type" gorm:"index"`                // provider 类型，复用现有 channel type 常量
    Models        string    `json:"models" gorm:"type:text"`          // 支持的模型列表，逗号分隔
    Groups        string    `json:"groups" gorm:"type:varchar(256);default:'default'"`
    Status        int       `json:"status" gorm:"index;default:0"`    // 0=pending, 1=approved, 2=rejected, 3=disabled(卖家主动), 4=banned
    ChannelId     int       `json:"channel_id"`                       // 审核通过后自动创建的 Channel ID
    RejectReason  string    `json:"reject_reason" gorm:"type:text"`   // 验证失败原因
    CreatedAt     int64     `json:"created_at"`
    UpdatedAt     int64     `json:"updated_at"`
    ReviewedAt    int64     `json:"reviewed_at"`                      // 验证完成时间
}
```

### SellerEarning（卖家收益明细）

```go
type SellerEarning struct {
    Id               int64  `json:"id" gorm:"primaryKey"`
    SellerId         int    `json:"seller_id" gorm:"index"`
    SellerKeyId      int    `json:"seller_key_id" gorm:"index"`
    LogId            int64  `json:"log_id"`              // 关联的 consume log ID
    EarnedQuota      int64  `json:"earned_quota"`        // 本次获得的分成（quota 单位）
    Model            string `json:"model"`
    PromptTokens     int    `json:"prompt_tokens"`
    CompletionTokens int    `json:"completion_tokens"`
    CreatedAt        int64  `json:"created_at"`
}
```

### SellerWithdrawal（提现记录）

```go
type SellerWithdrawal struct {
    Id             int64   `json:"id" gorm:"primaryKey"`
    UserId         int     `json:"user_id" gorm:"index"`
    Amount         int64   `json:"amount"`             // 提现金额（quota 单位）
    Currency       string  `json:"currency"`            // 目标货币（USD、CNY 等）
    RealAmount     float64 `json:"real_amount"`         // 实际到账金额
    PaymentMethod  string  `json:"payment_method"`      // 支付方式（alipay、paypal、usdt 等）
    PaymentAccount string  `json:"payment_account"`     // 支付账号
    Status         int     `json:"status" gorm:"index;default:0"` // 0=pending, 1=approved, 2=rejected, 3=completed
    RejectReason   string  `json:"reject_reason" gorm:"type:text"`
    CreatedAt      int64   `json:"created_at"`
    ProcessedAt    int64   `json:"processed_at"`
}
```

### User 模型新增字段

```go
SellerEarnings    int64 `json:"seller_earnings"`    // 累计收益（quota 单位）
SellerWithdrawn   int64 `json:"seller_withdrawn"`   // 累计已提现
SellerBalance     int64 `json:"seller_balance"`     // 可提现余额
SellerFrozen      int64 `json:"seller_frozen"`      // 提现申请中冻结的金额
SellerStatus      int   `json:"seller_status"`      // 是否为卖家：0=否, 1=是
```

### Channel 模型新增字段

```go
SellerId int `json:"seller_id" gorm:"index;default:0"`  // 关联的卖家用户 ID，0 表示管理员 channel
```

### 实体关系

```
User (seller)
  ├── 1:N ── SellerKey
  │            └── 1:1 ── Channel（验证通过后自动生成）
  ├── 1:N ── SellerEarning（每次请求产生一条）
  └── 1:N ── SellerWithdrawal
```

## 核心业务流程

### 流程一：卖家提交 API key（自动验证）

```
卖家提交 → 创建 SellerKey(status=pending) → 自动验证
                                             ├─ 通过 → 创建 Channel → 生成 Ability → status=approved
                                             └─ 失败 → status=rejected，记录原因
```

**自动验证逻辑：**

1. **连通性测试** — 用卖家的 key 向上游发起轻量请求（`max_tokens=1`），确认 key 有效且能连通。自动使用 `constant.ChannelBaseURLs` 查找默认 base URL，支持 OpenAI/Anthropic/Gemini/DeepSeek/OpenRouter/Mistral/Xai/SiliconFlow 等所有有默认 URL 的 provider，无需卖家手动填写 Base URL（Azure/AWS Bedrock 等特殊 provider 仍需自定义 URL）
2. **模型验证** — 对卖家声称支持的每个模型，发起最小化测试请求（`max_tokens=1`），确认模型真实可用
3. **结果处理：**
   - 全部通过 → 自动 approved，创建 Channel，调用 `FixChannelsAbilities` 生成路由
   - 部分模型失败 → approved，但只保留验证通过的模型写入 Channel
   - key 本身无效 → rejected，返回具体错误信息

**卖家禁用/启用 key：** 禁用时禁用对应 Channel，启用时重新启用 Channel

**卖家删除 key：** 软删除 SellerKey，同时删除对应 Channel

**Key 加密存储：** 卖家提交的上游 API key 使用 AES 加密后存入数据库，仅在路由转发时解密使用，明文不暴露给任何前端接口。

**反作弊：** 卖家不能使用自己贡献的 Channel，即卖家自己的 Token 请求不会路由到 SellerId 等于自己 UserId 的 Channel。

> **已实现：** 在 `model/channel_cache.go` 的 `GetRandomSatisfiedChannel` 中新增 `excludeSellerId` 参数，在缓存层过滤掉卖家自己的渠道。`service/channel_select.go` 的 `CacheGetRandomSatisfiedChannel` 从 Gin context 获取当前用户 ID 传入。

### 流程二：请求路由（无改动）

现有路由逻辑完全不变。卖家的 Channel 和管理员的 Channel 混在 Ability 表中，按 priority/weight 统一选择，买家无感知。

### 流程三：计费与分成

在现有 `SettleBilling` 完成后，增加分成步骤：

```
请求完成 → SettleBilling（现有逻辑：扣买家额度）
         → 新增：检查当前 Channel 的 SellerId
                  ├─ 有 SellerId → 计算分成 = 实际消耗 quota × SellerRevenueRatio
                  │                → 写入 SellerEarning 记录
                  │                → 累加 User.SellerEarnings 和 SellerBalance
                  └─ 无 SellerId → 不做任何事
```

**分成比例：** 通过系统设置 `SellerRevenueRatio` 配置（如 0.7 表示卖家拿 70%）

> **已实现：** `service/billing.go` 的 `SettleBilling` 新增 `promptTokens`、`completionTokens` 参数，各调用方（text_quota.go、quota.go）传入真实 token 计数，卖家收益记录中可正确记录 prompt/completion token 数量。

**示例：**
- 买家请求消耗 1000 quota
- 平台设置卖家分成 70%
- 卖家获得 700 quota 的收益（SellerEarnings += 700, SellerBalance += 700）
- 平台保留 300 quota

### 流程四：提现

```
卖家发起提现 → 创建 SellerWithdrawal(status=pending)
             → 检查 SellerBalance >= 提现金额
             → 冻结金额（SellerBalance -= amount, SellerFrozen += amount）
             → 管理员审核
                ├─ 批准 → status=completed，SellerFrozen -= amount，SellerWithdrawn += amount
                └─ 拒绝 → 退回金额（SellerBalance += amount, SellerFrozen -= amount），记录原因
```

提现涉及真实资金流出，需要管理员审核。

## API 接口

### 卖家接口（需登录）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/seller/keys` | 提交 API key（触发自动验证） |
| GET | `/api/seller/keys` | 查看自己提交的所有 key |
| PUT | `/api/seller/keys/:id/disable` | 主动禁用自己的 key |
| PUT | `/api/seller/keys/:id/enable` | 重新启用自己的 key |
| DELETE | `/api/seller/keys/:id` | 删除自己的 key |
| GET | `/api/seller/earnings` | 收益明细（分页、按时间筛选） |
| GET | `/api/seller/earnings/summary` | 收益汇总 |
| POST | `/api/seller/withdrawals` | 发起提现申请 |
| GET | `/api/seller/withdrawals` | 提现记录 |

### 管理员接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/admin/seller/keys` | 查看所有卖家 key（可按状态筛选） |
| PUT | `/api/admin/seller/keys/:id/ban` | 封禁卖家 key |
| GET | `/api/admin/seller/withdrawals` | 查看所有提现申请 |
| PUT | `/api/admin/seller/withdrawals/:id/approve` | 批准提现 |
| PUT | `/api/admin/seller/withdrawals/:id/reject` | 拒绝提现 |
| GET | `/api/admin/seller/settings` | 获取卖家相关配置 |
| PUT | `/api/admin/seller/settings` | 更新卖家相关配置 |

### 提交 API key 请求体

```json
{
  "type": 1,
  "key": "sk-xxx",
  "base_url": "https://api.openai.com",
  "models": "gpt-4o,gpt-4o-mini,gpt-3.5-turbo"
}
```

全部手动输入，不提供下拉选择或自动检测。

## 系统设置

| 设置项 | 说明 | 默认值 |
|--------|------|--------|
| `SellerEnabled` | 是否开启卖家功能 | `false` |
| `SellerRevenueRatio` | 卖家分成比例（0.0-1.0） | `0.7` |
| `SellerMinWithdrawal` | 最低提现额度（quota 单位） | `1000000` |
| `SellerMaxKeys` | 每个卖家最多提交的 key 数量 | `10` |
| `SellerAllowedTypes` | 允许卖家提交的 provider 类型（空=全部） | `""` |

## 前端页面

### 卖家端

**1. 提交 API key 页面**
- Provider 类型（手动输入数字）
- API key（手动输入）
- Base URL（手动输入）
- 支持的模型（手动输入，逗号分隔）
- 提交后显示验证状态（loading → 成功/失败）

**2. 我的 key 列表**
- 表格：provider、模型列表、状态、Channel ID、创建时间
- 操作：启用/禁用、删除
- 状态标签：验证中、正常运行、已禁用、已封禁

**3. 收益中心**
- 顶部卡片：累计收益、可提现余额、已提现金额
- 收益明细表格：时间、模型、消耗 token、本次收益
- 筛选：按时间范围、按模型

**4. 提现页面**
- 输入提现金额
- 选择支付方式、填写收款账号
- 提现记录表格：金额、状态、时间

### 管理员端

**1. 卖家管理页面**（管理后台新增入口）
- 所有卖家 key 列表，按状态筛选
- 操作：封禁
- 可查看 key 的用量详情

**2. 提现审核页面**
- 待处理提现列表
- 操作：批准/拒绝（拒绝需填写原因）

**3. 卖家设置页面**
- 分成比例
- 最低提现额度
- 最大 key 数量
- 允许的 provider 类型

## 改造影响范围

### 新增文件

| 目录 | 文件 | 说明 |
|------|------|------|
| `model/` | `seller_key.go` | SellerKey 模型 |
| `model/` | `seller_earning.go` | SellerEarning 模型 |
| `model/` | `seller_withdrawal.go` | SellerWithdrawal 模型 |
| `controller/` | `seller.go` | 卖家接口 |
| `controller/` | `admin_seller.go` | 管理员卖家接口 |
| `service/` | `seller.go` | 卖家业务逻辑（验证、分成计算） |
| `web/default/src/` | 卖家相关页面组件 | 前端页面 |

### 需要修改的现有文件

| 文件 | 改动 |
|------|------|
| `model/user.go` | 新增 SellerEarnings、SellerWithdrawn、SellerBalance、SellerFrozen、SellerStatus 字段 |
| `model/channel.go` | 新增 SellerId 字段 |
| `model/main.go` | 新增三张表的 AutoMigrate |
| `model/channel_cache.go` | `GetRandomSatisfiedChannel` 新增 `excludeSellerId` 参数（反作弊） |
| `service/billing.go` | SettleBilling 新增 promptTokens/completionTokens 参数，调用 SettleSellerEarning 传入真实值 |
| `service/text_quota.go` | 调用 SettleBilling 传入 summary.PromptTokens/CompletionTokens |
| `service/quota.go` | PostWssConsumeQuota/PostAudioConsumeQuota 调用 SettleBilling 传入真实 token 计数 |
| `service/channel_select.go` | CacheGetRandomSatisfiedChannel 传入 excludeSellerId |
| `setting/operation_setting.go` | 新增卖家相关配置项 |
| `router/api-router.go` | 注册新的卖家和管理员路由 |
| `controller/relay.go` | SettleBilling 调用新增参数 |
| `web/default/src/i18n/locales/*.json` | 新增相关翻译文案 |
| `web/default/src/routeTree.gen.ts` | 手动添加 seller 路由（构建时会被自动覆盖） |

### 不需要改动的部分

- **Channel 模型** — 仅新增 SellerId 字段，其余结构不变
- **路由/分发逻辑** — 基本不变，卖家 Channel 走现有 Ability 路由；仅在 `model/channel_cache.go` 的渠道选择中增加了 `excludeSellerId` 过滤（反作弊）
- **Token 模型** — 不变，买家使用的 token 机制不变
- **Relay/Adaptor 层** — 不变，请求转发逻辑不变

## 实施状态

### 已完成（MVP，2026-05-11 ~ 05-12）

| 任务 | 状态 | 关键文件 |
|------|------|----------|
| 数据模型与迁移 | ✅ | `model/seller_key.go`, `seller_earning.go`, `seller_withdrawal.go` |
| 系统设置与 AES 加密 | ✅ | `setting/operation_setting/seller_setting.go`, `common/crypto.go` |
| 卖家服务层 | ✅ | `service/seller.go` |
| 卖家控制器与路由 | ✅ | `controller/seller.go`, `controller/admin_seller.go`, `router/api-router.go` |
| 计费集成 | ✅ | `service/billing.go` |
| 前端卖家页面 | ✅ | `web/default/src/features/seller-keys/`, `seller-earnings/` |
| 前端管理员页面 | ✅ | `web/default/src/features/admin-seller/` |
| i18n 翻译 | ✅ | `web/default/src/i18n/locales/en.json`, `zh.json` + fr/ja/ru/vi 已同步 |
| Token 计数修复 | ✅ | `service/billing.go` 签名扩展，各调用方传入真实值 |
| 反作弊路由过滤 | ✅ | `model/channel_cache.go` + `service/channel_select.go` |
| Provider 扩展 | ✅ | `service/seller.go` 使用 `constant.ChannelBaseURLs` |

### 待排查

- **侧边栏 seller 入口不可见**：通过 `./update.sh`（docker build）部署后 Personal 分组下看不到 Seller Keys/Earnings Center。可能原因是 Docker 构建缓存导致前端未重新构建，建议 `docker build --no-cache`。

### 未来扩展（MVP 之后）

- 完整的卖家后台（独立管理面板）
- 卖家自定义价格 + 平台抽成模式
- 买家可选特定卖家/查看卖家评分
- 卖家 key 健康监控与自动告警
- 多级提现渠道（支付宝、PayPal、USDT）
