# 微信支付 v3 接入说明

当前后端支付抽象支持：

- 本地 `mock` 支付。
- 内部 `signed json` 测试协议。
- 微信支付 v3 JSAPI 下单与通知 resource 解密。
- 管理端发起微信支付 v3 原路全额退款。

## 配置

`admin-server/config.yaml`：

```yaml
payment:
  wechat:
    enabled: true
    protocol: "wechat_v3"
    app_id: "微信小程序AppID"
    mch_id: "微信支付商户号"
    merchant: "微信支付商户号"
    notify_url: "https://api.example.com/api/v1/pay/wechat/notify"
    certificate_serial_no: "商户API证书序列号"
    private_key_path: "/etc/ai-xcx/wechatpay/apiclient_key.pem"
    api_v3_key: "32字节APIv3密钥"
    platform_serial_no: "微信支付平台证书序列号"
    platform_cert_path: "/etc/ai-xcx/wechatpay/platform_cert.pem"
    notify_tolerance_seconds: 300
```

`merchant` 保留兼容旧字段；微信 v3 优先使用 `mch_id`。
`secret` 仅用于旧 `signed json` 测试协议，微信 v3 使用 `api_v3_key`。

## JSAPI 下单

微信小程序端创建 VIP 订单时传 `payChannel: "wechat"`，后端会：

1. 读取当前登录用户 `openid`。
2. 请求微信 `/v3/pay/transactions/jsapi`。
3. 返回小程序拉起支付所需字段：
   - `appId`
   - `timeStamp`
   - `nonceStr`
   - `package`
   - `signType`
   - `paySign`

`client-app` 在微信小程序环境会调用 `uni.requestPayment`；H5/本地预览环境继续使用 `mock` 支付，方便开发验证。

## 支付通知

通知入口：

```text
POST /api/v1/pay/wechat/notify
```

当前实现会校验通知头中的 `Wechatpay-Timestamp`、`Wechatpay-Nonce`、`Wechatpay-Serial`、`Wechatpay-Signature`，使用配置的平台证书/公钥验证签名，并用 `api_v3_key` 解密 `resource`，解析：

- `out_trade_no`
- `transaction_id`
- `trade_state`
- `success_time`
- `amount.total`

订单发放仍走原有事务逻辑，重复通知不会重复发会员和算力。

## 退款

管理端 VIP 订单列表的“退款”会调用：

```text
POST /admin/vip/orders/:orderNo/refund
```

微信支付 v3 会请求 `/v3/refund/domestic/refunds`，使用订单号和稳定的 `out_refund_no` 发起全额退款。后端会记录退款状态、退款单号、平台退款号、退款金额、退款原因和退款时间；同一订单重试会复用原退款单号。

如果退款处于处理中或需要复核平台结果，管理端“同步退款”会调用 `/v3/refund/domestic/refunds/{out_refund_no}` 主动查询并更新订单退款状态。

退款动作只处理支付资金链路，不会自动回收会员权益或扣回支付赠送算力，相关运营策略需要单独处理。

## 上线注意

- 必须在微信商户平台配置与 `notify_url` 一致的公网 HTTPS 回调地址。
- 必须保存并保护 `apiclient_key.pem` 和 `api_v3_key`。
- 必须配置微信支付平台证书或平台公钥；未配置时生产环境配置校验会失败。
- 平台证书轮换时，需要同步更新 `platform_serial_no` 和证书/公钥文件。
- 上线前必须使用真实商户小额订单验收退款到账和商户平台退款记录。

## 平台证书刷新

后端提供独立命令下载微信支付平台证书：

```sh
cd admin-server
go run ./cmd/wechatcert -config config.yaml -out /etc/ai-xcx/wechatpay/platform_cert.pem
```

命令会：

1. 使用 `payment.wechat.mch_id`、`certificate_serial_no`、`private_key_path/private_key_pem` 生成微信支付 v3 Authorization。
2. 请求 `/v3/certificates`。
3. 使用 `payment.wechat.api_v3_key` 解密 `encrypt_certificate`。
4. 将最新过期时间的平台证书写入 `-out`，文件权限为 `0600`。

如果希望保存全部平台证书：

```sh
go run ./cmd/wechatcert -config config.yaml -out /etc/ai-xcx/wechatpay/platform_cert.pem -all
```

`-all` 会按证书序列号追加文件名，例如 `platform_cert.<serial>.pem`。命令输出新证书序列号后，需要同步更新 `payment.wechat.platform_serial_no`，再重启后端。
