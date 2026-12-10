# 支付模块设计

支付是平台能力，不绑定具体业务。

业务模块通过 `userlogic.PaymentLogic` 直接发起支付，不注册适配器、不实现额外接口。

## 1. 边界

支付模块负责：

```text
创建支付意图
签发和校验支付 token
公开支付页
支付状态
余额支付
交易流水
退款记录
支付审计事件
```

支付模块不负责：

```text
具体订单状态
商品库存
优惠券
业务退款规则
```

业务状态由业务模块自己维护。

## 2. 数据模型

```text
ten_payment_intents
ten_payment_transactions
ten_payment_tokens
ten_payment_refunds
ten_payment_callbacks
ten_payment_events
```

### PaymentIntent

```text
intent_no
biz_type
biz_id
biz_no
biz_title
payer_type
payer_id
amount
paid_amount
refunded_amount
currency
subject
status
expires_at
paid_at
return_url
metadata
```

金额统一使用 `int64`，单位分。

### PaymentToken

保存：

```text
token hash
intent_id
used_at
expires_at
```

数据库只保存 hash，不保存 token 明文。

### PaymentTransaction

记录支付交易：

```text
transaction_no
intent_id
channel
amount
status
paid_at
```

### PaymentRefund

记录退款结果：

```text
refund_no
intent_id
transaction_id
amount
reason
request_id
status
succeeded_at
```

`request_id` 用于幂等。

## 3. 支付 token

token 使用 `core/crypt.TokenCodec` 加密，包含：

```text
intentID
bizType
bizID
payerID
amount
```

校验：

```text
token 解密
token hash 匹配
token 未使用
业务字段与 intent 一致
payer 一致
未过期
```

token 一次性使用。

## 4. 业务直接调用

业务模块直接依赖：

```go
payment *userlogic.PaymentLogic
```

创建支付意图：

```go
created, err := payment.CreateIntent(ctx, userlogic.PaymentIntentRequest{
    BizType:   "order",
    BizID:     order.ID,
    BizNo:     order.OrderNo,
    PayerType: commonlogic.PayerTypeUser,
    PayerID:   order.UserID,
    Amount:    order.PayAmount,
    BizTitle:  "订单支付",
    Subject:   "订单支付：" + order.OrderNo,
    ReturnURL: "/user/orders/" + order.OrderNo,
})
```

返回：

```go
created.Intent
created.Token
```

业务返回给前端：

```json
{
  "paymentToken": "...",
  "paymentUrl": "/pay/..."
}
```

重复支付：

```go
intent, err := payment.FindIntentByBiz(ctx, "order", order.ID)
```

支付关闭：

```go
payment.CloseByBiz(ctx, "order", order.ID)
```

业务侧不需要注册任何支付适配器。

## 5. 余额支付

接口：

```text
POST /api/v1/user/pay/{token}/balance
```

流程：

```text
校验 token
校验支付意图
原子占用 token
扣除用户余额
写交易
更新支付意图为 paid
写支付事件
```

余额扣款由：

```go
UserAssetLogic.DeductAssetTx
```

完成，和支付状态更新在同一个事务中。

业务模块负责在支付成功后更新自己的订单状态。

## 6. 退款

公开/后台退款只记录支付退款流水：

```go
payment, err := adminlogic.NewPaymentLogic(core)
if err != nil {
    return err
}

refund, err := payment.Refund(ctx, adminlogic.PaymentRefundRequest{
    IntentID:  intent.ID,
    Amount:    amount,
    Reason:    reason,
    RequestID: requestID,
    OperatorType: model.OperatorTypeAccount,
    OperatorID:   operatorID,
})
```

实际资金退款和业务状态由业务模块负责。

`RecordRefund` 用于业务已经完成退款后记录流水。

规则：

```text
request_id 幂等
退款金额不能超过剩余金额
退款成功后更新 refunded_amount
全部退款后支付意图状态为 refunded
```

## 7. 接口

公开：

```text
GET  /api/v1/pay/{token}
POST /api/v1/user/pay/{token}/balance
```

后台：

```text
GET  /api/v1/payments/intents
GET  /api/v1/payments/intents/{id}
POST /api/v1/payments/intents/{id}/refund
GET  /api/v1/payments/transactions
GET  /api/v1/payments/refunds
```

## 8. 状态

```text
pending
paying
paid
partially_refunded
refunded
closed
expired
```

## 9. 审计

支付事件：

```text
created
paid
pay_failed
closed
expired
refund_created
refund_succeeded
refund_failed
```

事件只记录摘要，不记录敏感明文。

## 10. 约束

- 支付核心不依赖具体业务。
- 业务模块按调用方直接调用 `adminlogic.PaymentLogic` / `userlogic.PaymentLogic`，不注册适配器。
- 金额以数据库支付意图为准。
- token 只能使用一次。
- 余额支付必须登录。
- 退款必须幂等。
- 支付成功事件不能依赖 HTTP 请求生命周期。
