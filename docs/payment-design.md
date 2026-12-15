# 支付流程与模块边界

## 当前流程概览

用户端公开收银台统一由 [`PaymentView.vue`](../www/src/views/payment/PaymentView.vue) 展示，前端路由为 `/pay/:token`。页面负责展示支付摘要、引导登录和发起余额支付；实际校验、扣款及支付状态更新由后端完成。

```text
业务侧创建支付意图，取得 token
        ↓
浏览器打开 /pay/{token}
        ↓
PaymentView.vue 请求支付摘要
        ↓
未登录 ──→ 登录后返回原支付页
        ↓
登录用户确认余额支付
        ↓
后端原子执行 token 占用、资产扣款、交易落库和支付意图更新
        ↓
前端跳转到支付意图的站内 returnUrl
```

**当前接入状态：**公开支付页、支付摘要和余额支付接口已接通；但仓库内尚无业务订单代码调用 `PaymentService.CreateIntent` 并把支付链接交给用户。因此，订单创建到支付链接下发这一段仍需业务模块接入。支付页是用户打开支付链接后的统一入口，不负责创建订单或支付意图。

## 用户端页面与接口

| 用途 | 页面 / 接口 | 认证 |
| --- | --- | --- |
| 打开收银台 | `/pay/:token` → `PaymentView.vue` | 无需登录 |
| 查询脱敏支付摘要 | `GET /api/v1/pay/{token}` | 无需登录，按 IP 限流 |
| 余额支付 | `POST /api/v1/user/pay/{token}/balance` | 需要用户登录，按用户限流 |

前端请求封装位于 [`www/src/api/payment.ts`](../www/src/api/payment.ts)，页面实现位于 [`www/src/views/payment/PaymentView.vue`](../www/src/views/payment/PaymentView.vue)。

页面行为：

1. 加载支付摘要并展示支付金额、状态和截止时间。
2. 未登录时跳转登录页，登录成功后回到原支付页。
3. 已登录且支付单仍可支付时，用户确认后调用余额支付接口。
4. 支付成功后，页面只接受站内 `returnUrl`，无效时回退到 `/user`。
5. 当前页面只接入余额支付；其他支付渠道尚未接入。

## 后端职责与调用关系

支付服务由 [`ServiceContext`](../svc/context.go) 初始化并持有，路由及 Handler 从服务上下文获取，不在路由中创建服务。核心实现位于 [`core/repository/payment`](../core/repository/payment)：

- `payment.go`：创建支付意图、支付摘要、余额支付及业务关联查询。
- `intent.go`：后台支付意图、交易和退款列表及详情查询。
- `refund.go`：记录退款并更新退款汇总。
- `errors.go`：支付错误与付款人类型。

`ServiceContext` 创建共享的 [`asset.Ledger`](../core/repository/asset/ledger.go)，并在初始化时注入 `PaymentService`。`PayBalance` 直接使用该依赖，Handler 不需要在每次请求时传递资产账本；支付仓储不依赖用户或后台 Logic。

### 创建支付意图

业务模块应在确认订单金额和付款人后调用 `PaymentService.CreateIntent`。服务返回支付意图及一次性 token，业务侧再将用户引导至 `/pay/{token}`：

```go
created, err := core.PaymentService.CreateIntent(ctx, payment.PaymentIntentRequest{
    BizType:   "order",
    BizID:     order.ID,
    BizNo:     order.OrderNo,
    PayerType: payment.PayerTypeUser,
    PayerID:   order.UserID,
    Amount:    order.PayAmount, // 单位：分
    BizTitle:  "订单支付",
    Subject:   "订单支付：" + order.OrderNo,
    ReturnURL: "/user/orders/" + order.OrderNo,
})
if err != nil {
    return err
}
// 将 created.Token 对应的 /pay/{token} 链接返回或展示给用户。
```

当前没有公开的“创建支付意图”HTTP 接口；该操作由可信的业务后端调用支付服务完成。相同业务单存在金额、币种和付款人一致的待支付意图时会复用；`ClientToken` 可用于创建请求幂等，参数不一致时返回冲突。

业务模块仍负责订单状态。支付服务不会自动修改具体订单；取消订单时，业务侧可调用 `CloseByBiz` 关闭关联的待支付意图。`MarkPaidByBiz` 可供渠道支付接入时标记支付意图，但当前没有已接通的渠道回调处理流程。

### 余额支付事务

`POST /api/v1/user/pay/{token}/balance` 经过用户认证和限流后调用 `PaymentService.PayBalance`。服务校验 token、付款人、金额和支付意图状态，然后在同一数据库事务中：

1. 原子占用未使用的支付 token。
2. 通过共享资产账本扣除用户余额并写资产流水。
3. 写入余额支付交易。
4. 将支付意图更新为已支付。

其中任一步骤失败都会回滚上述事务。支付成功审计事件在事务提交后尽力写入，不影响已经完成的支付结果。

支付摘要使用脱敏 DTO 返回，不暴露 token 哈希或内部敏感字段。token 载荷绑定支付意图、业务、付款人和金额；数据库只保存 token 哈希。已支付的链接可继续查看结果，但不能再次支付。

## 后台支付管理

后台接口使用账号认证和权限控制，不经过用户端 `PaymentView.vue`：

| 用途 | 接口 |
| --- | --- |
| 支付意图列表 | `GET /api/v1/payments/intents` |
| 支付意图详情 | `GET /api/v1/payments/intents/{id}` |
| 记录退款 | `POST /api/v1/payments/intents/{id}/refund` |
| 交易列表 | `GET /api/v1/payments/transactions` |
| 退款列表 | `GET /api/v1/payments/refunds` |

当前退款接口调用 `PaymentService.Refund` 记录已成功的退款并更新支付汇总；它不调用外部支付渠道，也不执行实际资金退回。接入渠道退款时，应由业务/渠道层先完成实际退款，再通过 `RecordRefund` 记录结果。`RequestID` 用于幂等，累计退款金额不能超过已支付金额。

## 数据与状态

支付模型位于 `model` 包，涉及以下表：

```text
ten_payment_intents
ten_payment_tokens
ten_payment_transactions
ten_payment_refunds
ten_payment_events
ten_payment_callbacks
```

其中 `ten_payment_callbacks` 是回调数据模型；当前尚无对应的渠道回调路由和处理流程。审计事件表记录支付关键操作，审计写入失败不回滚已完成的主流程。

金额使用 `int64`，单位为分。支付意图状态：

```text
pending
paying
paid
partially_refunded
refunded
closed
expired
```

## 约束

- 支付仓储只管理通用支付数据和流程，不维护具体订单状态、库存或优惠规则。
- 用户端收银台统一由 `PaymentView.vue` 呈现；后台管理是独立入口。
- 支付金额以数据库中的支付意图为准，不能信任前端提交金额。
- 余额扣款、支付交易和意图状态必须在同一事务内完成。
- 退款请求必须幂等，且不得超过剩余可退金额。
- 当前仅完整接通余额支付；第三方渠道及回调流程尚未实现。
