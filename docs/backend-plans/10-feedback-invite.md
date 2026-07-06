# 10 反馈与邀请有礼开发计划

## 当前状态

- 已完成反馈、邀请关系、邀请奖励规则模型：`user_feedback`、`invite_relation`、`invite_reward_rule`。
- 已完成小程序反馈提交、反馈历史与客服回复查看、邀请码获取、绑定邀请码、邀请摘要接口。
- 已完成邀请奖励按规则发放算力，并写入算力流水。
- 已完成邀请奖励防刷：同手机号、同支付账号、注册窗口、邀请人每日奖励上限、绑定 IP 每日奖励上限、设备指纹每日奖励上限、支付账号每日奖励上限、IP 黑名单、用户 ID 黑名单、手机号黑名单、设备指纹黑名单、支付账号黑名单、邀请人已支付 VIP 订单门槛可拦截奖励发放并记录原因。
- 已完成管理端反馈处理、邀请列表、邀请奖励规则页面和接口。
- 已完成反馈客服回复本地闭环：管理端处理反馈后，C 端用户可在反馈页查看自己的历史反馈、处理状态和回复内容。
- 已完成站内信基础触达：管理端处理反馈会生成 C 端消息，用户可在消息中心查看未读消息、跳转反馈页并标记已读。
- 已完成反馈回复微信订阅消息配置、生产自检、代码发送链路、失败补偿和管理端可视化：小程序配置页可维护订阅消息开关和反馈回复模板 ID，生产自检会识别开启后缺模板 ID 的配置风险；管理端处理反馈后会在站内信闭环之外尝试发送微信订阅消息，并记录发送、失败或跳过状态；后台会定时重试失败或未投递的反馈订阅消息，反馈列表可查看投递状态并手动触发补偿。
- 已完成管理端邀请奖励风控配置：奖励算力、绑定窗口、每日上限、IP 每日上限、设备每日上限、支付账号每日上限、IP 黑名单、用户 ID 黑名单、手机号黑名单、设备指纹黑名单、支付账号黑名单、同手机号拦截、同支付账号拦截和邀请人付费门槛。
- 已完成生产自检反馈处理积压检查：待处理超过 48 小时或待处理总量超过 50 条会提示，生产环境作为阻断项。
- 已完成生产自检邀请奖励配置检查：启用规则缺失、阈值过宽、同手机号或同支付账号拦截关闭会提示，生产环境作为阻断项。

## 剩余项

- 反馈微信订阅消息代码链路已补齐：已包含用户订阅授权请求、微信 access_token 管理、发送 API、失败状态记录和失败补偿任务；仍缺真实小程序模板字段验收和用户授权真机验收。
- 邀请防刷仍可继续结合收货/实名等更多外部运营信号加强。
- 已有邀请关系后台列表和 CSV 导出。
- 运营活动配置还比较简单，缺少多档奖励、活动有效期和黑名单管理。

## 目标

补齐反馈闭环和邀请增长功能，为后续运营活动预留接口。

## 功能范围

- 用户提交反馈。
- 上传反馈图片。
- 管理端处理反馈。
- 邀请码/邀请链接。
- 邀请关系绑定。
- 邀请奖励发放。

## 数据模型

新增表：`user_feedback`

- `id`
- `user_id`
- `content`
- `images`
- `contact`
- `status`
- `reply`
- `handled_by`
- `handled_at`
- `created_at`

新增表：`invite_relation`

- `id`
- `inviter_id`
- `invitee_id`
- `invite_code`
- `bind_ip`
- `reward_status`
- `reward_block_reason`
- `created_at`

新增表：`invite_reward_rule`

- `id`
- `name`
- `reward_points`
- `bind_window_days`
- `daily_reward_limit`
- `daily_ip_reward_limit`
- `daily_device_reward_limit`
- `daily_payer_account_limit`
- `blocked_ips`
- `blocked_user_ids`
- `blocked_phones`
- `blocked_device_fingerprints`
- `blocked_payer_accounts`
- `block_same_phone`
- `block_same_payer_account`
- `require_inviter_paid_vip_order`
- `enabled`
- `created_at`
- `updated_at`

新增表：`user_notification`

- `id`
- `user_id`
- `type`
- `title`
- `content`
- `link`
- `source_type`
- `source_id`
- `read_at`
- `created_at`
- `updated_at`

## API 设计

小程序端：

- `POST /api/v1/feedback`
- `GET /api/v1/feedback`
- `GET /api/v1/notifications`
- `PUT /api/v1/notifications/:id/read`
- `PUT /api/v1/notifications/read-all`
- `GET /api/v1/invite/code`
- `POST /api/v1/invite/bind`
- `GET /api/v1/invite/summary`

管理端：

- `GET /admin/feedback`
- `PUT /admin/feedback/:id/handle`
- `GET /admin/invites`
- `GET /admin/invite-reward-rules`
- `PUT /admin/invite-reward-rules/:id`

## 开发步骤

1. 新增反馈表和 handler。
2. 反馈图片复用资产上传。
3. 管理端支持反馈处理和回复。
4. 用户注册时生成邀请码。
5. 新用户首次登录/绑定手机号时可绑定邀请人。
6. 邀请奖励通过算力账户流水发放。
7. 管理端配置邀请奖励风控阈值、IP/设备/支付账号/用户/手机号黑名单和支付门槛。

## 验收标准

- 用户能提交反馈，后台能处理。
- 用户能在小程序反馈页查看自己的反馈历史、处理状态和客服回复。
- 用户提交反馈前会按后台模板配置请求反馈回复订阅授权；后台处理反馈后，能记录微信订阅消息发送成功、失败或跳过状态。
- 用户能获取邀请码。
- 邀请关系只能绑定一次。
- 邀请奖励发放有算力流水。
- 触发风控规则时邀请关系保留，但奖励状态为 blocked 并记录拦截原因。
- 命中 IP、用户 ID、手机号、设备指纹或支付账号黑名单时，邀请关系保留但不会发放奖励。
- 生产自检能识别长期待处理或大量待处理反馈，避免上线时客服处理闭环失效。
- 生产自检能识别邀请奖励基础风控配置缺失或过宽，避免生产环境裸发邀请奖励。

## 风险点

- 收货/实名等更多运营信号依赖外部业务数据，需要后续结合真实业务形态继续补。
