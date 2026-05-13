# C2C Token 转售平台 — 会话交接文档

**日期：** 2026-05-11
**状态：** 后端 + 前端 MVP 已实现，待编译验证和细节完善

---

## 项目概述

将现有 AI API 网关（new-api）改造为 C2C token 转售平台。个人卖家提交上游 API key（OpenAI/Claude/Gemini 等），平台自动验证后创建 Channel 纳入统一路由，买家无感知。卖家按使用量获得分成（平台统一定价，卖家 70%），可提现。

## 设计文档

- 完整设计文档：`docs/superpowers/specs/2026-05-11-c2c-seller-marketplace-design.md`
- 实施计划：`docs/superpowers/plans/2026-05-11-c2c-seller-marketplace.md`（注意：此文件未实际创建到该路径，计划内容在 `.claude/plans/elegant-snuggling-umbrella.md`）

## 方案选型

**方案 B：新增 SellerKey 模型，验证通过后自动生成 Channel**
- SellerKey 记录卖家信息；Channel 只负责路由
- 现有 Channel、路由、计费逻辑尽量不动

## 已完成的工作（8 个 Task）

### Task 1: 数据模型与数据库迁移 ✅

**新增文件：**
- `model/seller_key.go` — SellerKey 模型（status: 0=pending, 1=approved, 2=rejected, 3=disabled, 4=banned）
- `model/seller_earning.go` — SellerEarning 收益明细
- `model/seller_withdrawal.go` — SellerWithdrawal 提现记录

**修改文件：**
- `model/user.go` — 新增字段：SellerEarnings, SellerWithdrawn, SellerBalance, SellerFrozen, SellerStatus
- `model/channel.go` — 新增字段：SellerId (int, index, default:0)
- `model/main.go` — AutoMigrate 中新增 &SellerKey{}, &SellerEarning{}, &SellerWithdrawal{}

### Task 2: 系统设置与 AES 加密 ✅

**新增文件：**
- `setting/operation_setting/seller_setting.go` — SellerSetting（Enabled, RevenueRatio=0.7, MinWithdrawal, MaxKeys=10, AllowedTypes）

**修改文件：**
- `common/crypto.go` — 新增 AesGcmEncrypt() / AesGcmDecrypt()，使用 CryptoSecret 作为密钥

### Task 3: 卖家服务层 ✅

**新增文件：**
- `service/seller.go` — 核心函数：
  - `ValidateAndCreateSellerKey()` — 异步验证 key + 创建 Channel + 生成 Ability
  - `testSellerKey()` — 简化版 HTTP 连通性测试（支持 OpenAI/Anthropic/Gemini + 自定义 base URL）
  - `SettleSellerEarning()` — 计算分成（实际消耗 × RevenueRatio）并写入 SellerEarning + 累加 User 收益
  - `rejectSellerKey()` — 拒绝并记录原因

### Task 4: 卖家控制器与路由注册 ✅

**新增文件：**
- `controller/seller.go` — 9 个接口：
  - SubmitSellerKey (POST) — 异步验证，不阻塞
  - GetSellerKeys (GET)
  - DisableSellerKey / EnableSellerKey (PUT)
  - DeleteSellerKey (DELETE) — 同时删除对应 Channel
  - GetSellerEarnings / GetSellerEarningsSummary (GET)
  - SubmitWithdrawal (POST) — 原子操作冻结余额
  - GetSellerWithdrawals (GET)
- `controller/admin_seller.go` — 7 个接口：
  - AdminGetSellerKeys / AdminBanSellerKey
  - AdminGetSellerWithdrawals / AdminApproveWithdrawal / AdminRejectWithdrawal
  - AdminGetSellerSettings / AdminUpdateSellerSettings

**修改文件：**
- `router/api-router.go` — 注册 /api/seller/* 和 /api/admin/seller/* 路由组

### Task 5: 计费集成 ✅

**修改文件：**
- `service/billing.go` — 在 SettleBilling() 中，Settle 成功后调用 `go SettleSellerEarning()`

### Task 6: 前端卖家页面 ✅

**新增文件：**
- `web/default/src/features/seller-keys/` — 提交 key + key 列表页面
  - index.tsx, api.ts, types.ts
- `web/default/src/features/seller-earnings/` — 收益中心 + 提现页面
  - index.tsx, api.ts, types.ts
- `web/default/src/routes/_authenticated/seller-keys/index.tsx`
- `web/default/src/routes/_authenticated/seller-earnings/index.tsx`

### Task 7: 前端管理员页面 ✅

**新增文件：**
- `web/default/src/features/admin-seller/` — 管理员卖家管理（key 列表、提现审核、卖家设置）
  - index.tsx, api.ts, types.ts
- `web/default/src/routes/_authenticated/admin-seller/index.tsx` — 带 ROLE.ADMIN 角色守卫

### Task 8: i18n 翻译 ✅

**修改文件：**
- `web/default/src/i18n/locales/en.json` — 新增 ~50 条英文翻译
- `web/default/src/i18n/locales/zh.json` — 新增 ~50 条中文翻译

### 侧边栏入口 ✅

**修改文件：**
- `web/default/src/hooks/use-sidebar-data.ts` — personal 组新增「Seller Keys」「Earnings Center」；admin 组新增「Seller Management」

---

## 待完善事项

### 编译与验证
1. **go.mod 版本问题**：项目已有的 `go 1.25.1` 不兼容当前 Go 版本，导致 `go build` 无法运行。这是项目已有问题，非本次改动引入
2. **前端路由树**：需运行 `bun run dev` 重新生成 `routeTree.gen.ts`
3. **编译验证**：需解决 go.mod 问题后执行 `go build ./...`

### 代码细节
4. **testSellerKey() 验证逻辑**：当前是简化版 HTTP 请求，仅支持 OpenAI 兼容 / Anthropic / Gemini。其他 provider 类型（Azure、AWS Bedrock、百度等）可能需要适配
5. **RelayInfo token 传递**：SettleBilling 中传给 SettleSellerEarning 的 promptTokens/completionTokens 当前为 0，需要确认 RelayInfo 中对应的字段名并正确传递
6. **反作弊逻辑**：设计文档要求"卖家不能路由到自己的 Channel"，但实际的路由分发逻辑（middleware/distributor.go）中尚未实现此过滤

### 前端
7. **其他语言翻译**：fr/ru/ja/vi 尚未添加卖家相关翻译，需运行 `cd web/default && bun run i18n:sync`
8. **前端 UI 完善**：当前页面使用基础组件，表格未使用 DataTablePage 高级功能（排序、筛选、分页等）

### 功能扩展（MVP 之后）
- 完整卖家后台（独立管理面板）
- 卖家自定义价格 + 平台抽成模式
- 买家可选特定卖家 / 查看卖家评分
- 卖家 key 健康监控与自动告警
- 多级提现渠道

---

## 关键代码位置速查

| 功能 | 文件 |
|------|------|
| SellerKey 模型 | `model/seller_key.go` |
| SellerEarning 模型 | `model/seller_earning.go` |
| SellerWithdrawal 模型 | `model/seller_withdrawal.go` |
| User 卖家字段 | `model/user.go` (SellerEarnings 等 5 个字段) |
| Channel SellerId | `model/channel.go` |
| AES 加密 | `common/crypto.go` (AesGcmEncrypt/Decrypt) |
| 卖家设置 | `setting/operation_setting/seller_setting.go` |
| 验证 + 分成服务 | `service/seller.go` |
| 计费集成钩子 | `service/billing.go` (SettleBilling 函数) |
| 卖家 API | `controller/seller.go` |
| 管理员卖家 API | `controller/admin_seller.go` |
| 路由注册 | `router/api-router.go` |
| 前端卖家 key 页面 | `web/default/src/features/seller-keys/index.tsx` |
| 前端收益页面 | `web/default/src/features/seller-earnings/index.tsx` |
| 前端管理员页面 | `web/default/src/features/admin-seller/index.tsx` |
| 侧边栏配置 | `web/default/src/hooks/use-sidebar-data.ts` |

## 用户偏好

- 所有对话使用中文
- 设计方案确认：方案 B（新增 SellerKey 模型）
- 卖家 key 提交页面全部手动输入（无下拉选择）
- 自动验证（无管理员审核）
- 平台统一定价 + 卖家分成 70%
- 提现需管理员审核
