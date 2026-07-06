# 支付宝 App 支付接入说明

当前后端支持支付宝 App 支付 2.0 的服务端能力：

- 根据 VIP 订单生成 `orderString`，由客户端传给支付宝 SDK。
- 异步通知按支付宝 `RSA2` 规则验签。
- 管理端可主动调用支付宝交易查询，同步已支付但未收到回调的 VIP 订单。
- 管理端可发起支付宝原路全额退款。
- 仅 `TRADE_SUCCESS`、`TRADE_FINISHED` 会被视为支付成功。
- 处理成功后返回纯文本 `success`，让支付宝停止重试。

## 配置

```yaml
payment:
  alipay:
    enabled: true
    protocol: "alipay_app"
    app_id: "支付宝应用APPID"
    merchant: "支付宝商户PID"
    secret: "" # alipay_app 不使用该字段，保留用于旧 signed-json 测试协议
    notify_url: "https://api.example.com/api/v1/pay/alipay/notify"
    allow_unsigned_dev_notify: false
    notify_tolerance_seconds: 300
    private_key_path: "/etc/ai-xcx/alipay/app_private_key.pem"
    private_key_pem: ""
    base_url: "https://openapi.alipay.com/gateway.do"
    platform_public_key_path: "/etc/ai-xcx/alipay/alipay_public_key.pem"
    platform_public_key_pem: ""
```

生产环境启用 `protocol: "alipay_app"` 时，配置校验会要求应用私钥和支付宝公钥。`private_key_pem`、`platform_public_key_pem` 可用于容器环境直接注入 PEM 内容；与 `*_path` 同时存在时优先使用 PEM 内容。

## 客户端

创建 VIP 订单时传：

```json
{ "planId": 1, "payChannel": "alipay" }
```

后端返回的 `payParams.orderString` 是支付宝 SDK 需要的完整订单字符串。当前客户端策略：

- 微信小程序：继续使用微信支付。
- App：创建订单时传 `payChannel: "alipay"`，并调用 `uni.requestPayment({ provider: "alipay", orderInfo })`。
- H5/本地预览：继续使用 mock 支付，方便开发验证。

## 通知

支付宝异步通知地址为：

```text
POST /api/v1/pay/alipay/notify
```

后端会校验：

- `sign_type` 必须为空或 `RSA2`。
- `sign` 必须能被支付宝公钥验签。
- `out_trade_no`、`trade_no`、`total_amount` 必须存在。
- `trade_status` 必须是 `TRADE_SUCCESS` 或 `TRADE_FINISHED`。

验签和订单发放成功后，后端返回 `success`。

## 主动查询

管理端 VIP 订单列表的“同步支付”会调用：

```text
POST /admin/vip/orders/:orderNo/sync-payment
```

支付宝 App 支付会通过 `alipay.trade.query` 查询商户订单号。后端会校验支付宝响应签名、AppID、商户号和订单金额；仅当状态为 `TRADE_SUCCESS` 或 `TRADE_FINISHED` 时才会将 pending 订单同步为已支付并开通会员权益。

## 退款

管理端 VIP 订单列表的“退款”会调用：

```text
POST /admin/vip/orders/:orderNo/refund
```

支付宝 App 支付会通过 `alipay.trade.refund` 发起原路全额退款，使用稳定的 `out_request_no` 防止重复退款。后端会校验支付宝退款响应签名，并记录退款状态、退款单号、平台退款号、退款金额、原因和退款时间。

如果需要复核平台退款结果，管理端“同步退款”会通过 `alipay.trade.fastpay.refund.query` 查询商户订单号和 `out_request_no`，校验支付宝响应签名后更新订单退款状态。

退款动作只处理支付资金链路，不会自动回收会员权益或扣回支付赠送算力；上线前必须使用真实商户小额订单验收退款到账和商户平台退款记录。
