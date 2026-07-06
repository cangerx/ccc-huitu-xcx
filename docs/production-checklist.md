# 生产上线检查清单

> 范围：`admin-server`、`admin-web`、`client-app`。上线前必须逐项确认，不能只依赖本地预览通过。

## 1. 后端配置

- [ ] 将 `admin-server/config.production.example.yaml` 复制为部署机上的 `config.yaml`，不要覆盖本地开发配置。
- [ ] `server.mode` 使用 `production`、`prod` 或 `release`。
- [ ] `jwt.secret` 使用 32 位以上随机字符串，不能使用 `change-me-in-production-please`。
- [ ] 部署环境设置 32 位以上随机 `AI_PROVIDER_SECRET`，用于加密 AI 渠道密钥。
- [ ] MySQL 使用独立账号，`mysql.dsn` 非空且包含 `charset=utf8mb4&parseTime=True&loc=Local`。
- [ ] `redis.addr` 非空，Redis 密码、DB 与 Asynq worker 使用同一套配置。
- [ ] 部署前执行 `./ai-xcx-admin-server -config /path/to/config.yaml -check-config`，确认配置校验通过且不会启动服务。
- [ ] 部署前执行 `./ai-xcx-admin-server -config /path/to/config.yaml -production-check`，确认自检结果没有 `fail`。
- [ ] 生产自检中的后台权限没有 `fail`；默认业务菜单、按钮定义，以及已绑定启用账号角色的菜单/按钮授权必须覆盖当前路由权限。
- [ ] 生产自检中的基础内容没有 `fail`；启用工具、模板、VIP 套餐必须具备 key、名称、任务类型/提示词或会员有效期等关键字段。
- [ ] 生产自检中的内容媒体地址没有 `fail`；启用工具封面、模板封面和模板预览图必须迁移到 HTTPS 对象存储/CDN 地址，不能留空、本地地址或非 `storage.public_url` 前缀地址。
- [ ] 生产自检中的支付协议、商户参数、密钥材料、回调验签、回调地址均为 `ok`；启用正式支付时不能继续使用 `signed-json` 测试协议。
- [ ] 生产自检中的支付运营风险没有 `fail`；上线前处理超时待支付订单、待处理退款和退款失败订单。
- [ ] 生产自检中的模拟支付数据没有 `fail`；上线前清理已支付/已退款的 mock VIP 订单，避免收入和对账口径污染。
- [ ] 生产自检中的支付对账字段没有 `fail`；已支付订单应有交易号，已退款订单应有退款单号和平台退款号。
- [ ] 生产自检中的会员订单发放没有 `fail`；已支付 VIP 订单必须能对应会员权益记录，套餐赠送算力必须有 `vip_gift` 流水。
- [ ] 生产自检中的会员到期状态没有 `fail`；上线前执行会员到期同步，确保没有已过期但仍标记 `active` 的会员。
- [ ] 生产自检中的算力账户异常没有 `fail`；上线前核对负余额、余额/最新流水不一致、冻结余额和大额变动。
- [ ] 生产自检中的 C 端账号登录没有 `fail`；上线前清理模拟登录凭证、`mock_` openid，并确认启用用户都有登录凭证。
- [ ] 生产自检中的微信小程序登录没有 `fail`；AppID/Secret、code2session 和 request/upload/download 合法域名必须是 HTTPS 公网地址，socket 域名如配置必须是 WSS 公网地址。
- [ ] 生产自检中的内容安全没有 `fail`；生产环境不能关闭内容安全，HTTP 审核网关必须是 HTTPS 公网地址。
- [ ] 系统设置页“测试审核网关”通过；测试请求能带上配置的 Token，网关返回的通过/拒绝/待人工复核状态能被系统识别。
- [ ] 生产自检中的作品访问地址没有 `fail`；未删除作品不能是空 URL、本地上传 URL、非 HTTPS URL 或非 `storage.public_url` 前缀 URL。
- [ ] 生产自检中的作品审核积压没有 `fail`；上线前处理待审核超过 24 小时或总量超过 100 个的未删除作品。
- [ ] 生产自检中的作品清理积压没有 `fail`；上线前清理已删除超过 30 天的作品记录和本地文件。
- [ ] 生产自检中的反馈处理积压没有 `fail`；上线前处理待处理超过 48 小时或总量超过 50 条的用户反馈。
- [ ] 生产自检中的邀请奖励配置没有 `fail`；启用规则必须配置合理阈值，并开启同手机号、同支付账号拦截。
- [ ] 生产自检中的 AI 任务积压没有 `fail`；上线前处理等待超过 30 分钟或处理超过 2 小时的任务。
- [ ] 生产自检中的 AI 结果沉淀没有 `fail`；成功任务必须有结果，媒体任务必须写入 `output_assets` 并沉淀作品资产。
- [ ] 生产自检中的 AI 调用日志没有 `fail`；成功任务必须有真实 Provider 成功调用日志，不能只留下 mock 或缺渠道身份的成功日志。
- [ ] 生产自检中的审计日志保留没有 `fail`；上线前确认没有超过 `auditRetentionDays` 保留期的审计日志堆积。
- [ ] 启动后确认日志没有 `配置校验失败`、`数据库迁移失败`、`启动worker失败`。

## 2. 对象存储

- [ ] 开发阶段可先使用 `local`，但真实图片 AI 联调前必须确认用户上传素材 URL 能被后端访问；需要厂商直接读取 URL 时必须使用公网 HTTPS。
- [ ] 生产环境 `storage.driver` 使用 `s3`、`minio`、`cos`、`oss` 或 `r2`，不建议继续使用 `local`。
- [ ] `storage.endpoint` 和 `storage.public_url` 使用 HTTPS，`storage.public_url` 指向可访问的 CDN 或对象存储公开域名。
- [ ] 如启用真实图片 AI 渠道，生产自检 `AI图片素材访问` 必须为 `ok`；xAI 参考图 JSON URL 链路不能使用本地地址、内网地址或 HTTP 地址。
- [ ] 已在存储配置页配置 `endpoint`、`bucket`、`region`、`access_key`、`secret_key`、path-style 和签名有效期；保存后再次进入页面确认 AK/SK 只显示脱敏状态。
- [ ] `presign_expires_seconds` 在 `1` 到 `3600` 之间，图片/视频上传大小上限符合生产策略且不超过自检建议范围。
- [ ] `storage.lifecycle_enabled=true` 且 `storage.lifecycle_retention_days>=30`，存储配置页中的对象存储生命周期状态为就绪。
- [ ] 已在云厂商控制台或 API 验证存储桶/CDN 生命周期策略真实生效，保留期和后台配置一致，不会误删未删除用户资产。
- [ ] 存储桶 CORS 允许小程序/H5 域名发起 `PUT`，允许 `Content-Type` 和 `x-amz-content-sha256`。
- [ ] 上传令牌接口返回 `method: PUT`、`uploadUrl` 带 `X-Amz-Signature`、`url` 指向公开域名。
- [ ] 图片/视频上传后调用 `/api/v1/assets/complete` 能写入 `user_asset`。
- [ ] 历史 `user_asset.url` / `thumb_url` 已迁移到 `storage.public_url` 前缀，生产自检 `作品访问地址` 为 `ok`。
- [ ] 系统设置已配置内容安全策略；仅使用本地敏感词时需明确人工复核流程，接入第三方审核时需用真实生产样本验证审核网关返回通过、拒绝和异常三类结果。
- [ ] 管理端作品资产列表没有长期 `pending` 审核记录；如有，先人工通过/拒绝或确认第三方审核网关恢复。
- [ ] 管理端执行已删除作品清理后，确认本地 `uploads` 物理文件清理结果和生产自检状态符合预期。

## 3. 支付

- [ ] 未拿到微信/支付宝正式参数前，生产环境不要开启对应 `payment.*.enabled`。
- [ ] 启用微信/支付宝时必须配置 `app_id`、`merchant`、公网 `notify_url`；旧 `signed json` 测试协议才需要 `secret`。
- [ ] 微信支付 v3 使用 `protocol: wechat_v3`，并配置 `mch_id`、`certificate_serial_no`、`private_key_path`、`api_v3_key`、`platform_serial_no`、`platform_cert_path`。
- [ ] 执行 `go run ./cmd/wechatcert -config config.yaml -out <platform_cert_path>` 刷新微信支付平台证书，并同步 `platform_serial_no`。
- [ ] `private_key_path`、`platform_cert_path` 或平台公钥路径在部署机上可被后端进程读取，且文件非空。
- [ ] `allow_unsigned_dev_notify` 在生产环境必须为 `false`。
- [ ] 支付回调必须带 `signature`、`nonce`、`timestamp`，时间偏差不超过 `notify_tolerance_seconds`。
- [ ] 重复回调同一订单不会重复发放会员权益和算力。
- [ ] 订单支付成功后可在管理端 VIP 订单、会员权益、运营看板中看到数据。
- [ ] 上线前确认生产自检 `会员订单发放` 为 `ok`，正式已支付订单都有会员权益和套餐赠送算力流水。
- [ ] 上线前执行会员到期状态同步，确认管理端会员列表没有过期但仍有效的权益记录。
- [ ] 上线前执行超时待支付订单关闭和退款状态同步，确认生产自检 `支付运营风险` 不存在退款失败阻断项。
- [ ] 上线前确认生产自检 `模拟支付数据` 为 `ok`，正式库中没有已支付或已退款的 mock 订单。
- [ ] 导出 VIP 订单 CSV，确认正式支付订单具备交易号、支付账号、退款单号和平台退款号等基础对账字段。
- [ ] 使用真实商户小额订单验证管理端 VIP 订单退款和“同步退款”状态查询，确认平台退款记录、用户到账和后台 `refund_status` 一致。
- [ ] 明确退款后的会员权益/赠送算力处理规则；当前退款动作不会自动回收权益或扣回赠送算力。

## 4. AI Provider

- [ ] 后台 AI 渠道已配置真实 provider，`channelType`、`endpoint`、`apiKey`、`capabilities` 与供应商一致。
- [ ] 后台 AI 渠道中全部 mock provider 已停用，生产环境不能让成本优先路由候选集包含 mock 渠道。
- [ ] 真实 provider 的 `baseURL` 使用 HTTPS，`timeoutMs` 在 `1000` 到 `120000` 之间，`rateLimitQps` 在 `0` 到 `1000` 之间。
- [ ] 图片 provider 已在后台依次执行 `单图`、`参考图` 和 `探活`；OpenAI/StepFun 参考图链路确认后端可下载并 multipart 转发，xAI 参考图确认 URL 可公网访问。
- [ ] HTTP Provider 的 `configJson` 已按厂商响应配置 `statusPath`、`resultPath`、`errorCodePath`、`errorPath`，失败样本能在 Provider 调用日志中看到真实服务商错误码。
- [ ] 密钥只通过 `apiKey` 加密存储或 `secretRef: env:变量名` 读取；不要把 `apiKey`、`secret`、`token`、`Authorization` 写入 `configJson`。
- [ ] 使用 `secretRef` 的环境变量已在后端进程环境中设置且非空。
- [ ] 每个启用渠道至少执行一次后台“测试调用”和“健康检查”。
- [ ] 生产自检中的 AI 渠道为 `ok`：不能启用 mock 渠道，真实渠道必须有最近测试时间、最近探活时间，且 `healthStatus` 不能是 `down`。
- [ ] 任务提交后 worker 能将任务从 `pending/processing` 推进到 `succeeded` 或可解释的 `failed`。
- [ ] 成功任务在 Provider 调用日志中有 `task_id > 0`、`success=true`、真实 `channel_type` 和 `provider_id`，渠道测试/健康检查的 `task_id=0` 日志不能替代任务调用日志。
- [ ] 管理端 AI 任务列表没有长期 `pending` 或 `processing` 任务；如有，先按详情时间线执行人工重试或退款。
- [ ] Provider 调用日志不暴露明文密钥，审计日志中的 `apiKey`、`secret`、`token` 已脱敏。

## 5. 管理端

- [ ] `admin-web/.env.prod` 的 `VITE_SERVICE_BASE_URL` 已改为真实后端 API 域名。
- [ ] 管理端执行 `pnpm build` 前置生产环境校验通过，`VITE_SERVICE_BASE_URL` 与 `VITE_OTHER_SERVICE_BASE_URL` 内所有域名必须是 HTTPS，且不能指向本地地址或 `example.com` 等占位域名。
- [ ] 执行 `pnpm typecheck` 通过。
- [ ] 构建生产包前确认 `VITE_AUTH_ROUTE_MODE` 使用预期模式。
- [ ] 使用 `admin / admin123` 和初始密码 `123456` 只限本地验证；生产自检 `后台账号安全` 必须为 `ok`。
- [ ] 登录后动态菜单、按钮权限、审计日志、运营看板、订单列表均可访问。
- [ ] 审计日志自动清理配置符合预期，管理端手动清理过期日志后生产自检仍为通过。

## 6. 小程序/H5

- [ ] 小程序/H5 生产环境设置 `VITE_API_BASE_URL` 为真实 HTTPS 后端 API 域名。
- [ ] 小程序/H5 生产环境确认 `VITE_ALLOW_MOCK_LOGIN=false` 且 `VITE_ALLOW_MOCK_PAY=false`，不能使用模拟登录或模拟支付。
- [ ] 小程序/H5 真机购买会员时只能走真实微信/支付宝支付参数，不能返回 `mockPayPath`。
- [ ] 后台生产自检 `C端账号登录` 为 `ok`，没有 mock 登录残留数据或缺失登录凭证的启用用户。
- [ ] 后台生产自检 `微信小程序登录` 为 `ok`，小程序后台已配置相同 request/upload/download/socket 合法域名。
- [ ] 已在真机确认反馈提交时会弹出反馈回复订阅授权；管理端回复后真实用户能收到微信订阅消息，后台通知记录的外部投递状态为 `sent`，拒绝授权或模板不匹配时能记录 `failed` 或 `skipped`。
- [ ] 小程序/H5 执行任意 `npm run build:*` 前置生产环境校验通过，构建产物中没有 `127.0.0.1`、`localhost` 或 `example.com` 等占位域名。
- [ ] 执行 `npm run type-check` 通过。
- [ ] 微信小程序构建前确认后台域名已加入小程序 request/upload/download 合法域名。
- [ ] 管理端反馈列表没有长期 `pending` 记录；如有，先完成处理和必要回复。
- [ ] 生产自检 `订阅消息投递` 为 `ok`；如有 `failed` 或长时间待投递记录，先在反馈列表执行订阅补偿并核对模板、授权和微信接口错误。
- [ ] 管理端邀请奖励规则已复核奖励额度、每日上限、IP/设备/支付账号上限和黑名单策略。
- [ ] 登录、模板/工具列表、AI 生成、画质修复、我的空间、VIP 购买、反馈提交均完成真机验收。

## 7. 上线前命令

```sh
cd admin-server && go test ./...
cd admin-web && pnpm typecheck
cd client-app && npm run type-check
```

后端构建：

```sh
cd admin-server
go build -o ai-xcx-admin-server ./cmd/server
```

## 8. 运行验证

- [ ] 后端公网健康检查或首页探测能访问。
- [ ] `GET /healthz` 返回 200，用于进程存活探测。
- [ ] `GET /readyz` 返回 200，用于数据库与 Redis/Asynq 依赖可用性探测。
- [ ] `lsof -nP -iTCP:<后端端口> -sTCP:LISTEN` 能看到服务监听。
- [ ] 管理端 API 请求没有打到 mock 域名。
- [ ] 登录管理端后访问 `/admin/dashboard/production-check`，确认返回的自检状态符合预期。
- [ ] 小程序/H5 请求没有打到 `127.0.0.1`。
- [ ] Asynq worker 与 HTTP server 在同一进程启动，Redis 中任务能被消费。

## 9. 回滚准备

- [ ] 保留上一版后端二进制、前端静态包和小程序发布版本。
- [ ] 数据库迁移前完成备份。
- [ ] 对象存储生命周期策略不会误删用户资产。
- [ ] 支付回调域名切换前确认旧版本仍能处理未完成订单。
