# 12 运营看板、统计与审计日志开发计划

## 当前状态

- 已完成运营看板接口：`/admin/dashboard/summary`、`/trends`、`/ai-stats`、`/payment-stats`、`/production-check`。
- 已完成审计日志表 `admin_audit_log` 和管理端写操作审计 middleware。
- 已完成审计日志请求体敏感字段递归脱敏，覆盖密码、token、API key、支付/存储 PEM 和证书类字段。
- 已完成审计日志查询接口和管理端审计日志页面。
- 已完成审计日志 CSV 导出，支持按操作人、动作、资源筛选，并按独立 `export` 按钮权限控制。
- 已完成审计日志手动清理，支持按保留天数删除过期日志，最近 7 天日志不可清理，并按独立 `cleanup` 按钮权限控制。
- 已完成审计日志自动定时清理，服务启动后按系统设置的 `auditRetentionDays` 每日清理过期日志，最低保留 7 天。
- 已完成生产自检审计日志保留检查：超过系统保留天数的审计日志会提示，生产环境作为阻断项。
- 已完成 VIP 订单 CSV 导出，支持按订单号、用户、套餐、支付渠道、状态筛选，并按独立 `export` 按钮权限控制。
- 已完成用户详情内算力流水 CSV 导出，按独立 `export` 按钮权限控制。
- 已完成邀请关系 CSV 导出，按独立 `export` 按钮权限控制。
- 管理端首页已读取专门统计接口，展示用户、会员、订单、收入、AI 任务、成功率、成本、待处理反馈等指标。
- 已完成退款后收入统计口径：看板和支付统计同时返回毛收入、成功退款额和净收入，管理端首页展示净收入、毛收入和退款额。
- 已完成运营看板历史趋势日统计表 `dashboard_daily_stat`、按需缓存和启动后每日刷新最近历史窗口；历史日期读取缓存，今天数据仍实时计算，接口响应结构保持不变。
- 已完成生产自检支付运营风险检查：提示超时待支付订单、待处理退款，生产环境存在退款失败订单时作为阻断项。
- 已完成 Provider 调用日志和成本聚合。

## 剩余项

- 首页概览、AI 统计、支付统计仍以实时 SQL 聚合为主；数据量继续增长后可再补分库归档、更多聚合表或更多报表维度。
- 后续仍可继续补更细的批量对账、财务报表和运营报表。
- 生产检查需要接入真实部署配置后才能作为上线门禁。

## 目标

为管理后台提供真实运营数据：用户、会员、订单、AI 任务、成本、收入、失败率、审计日志。

## 功能范围

- 首页统计卡片。
- 趋势图。
- AI 任务统计。
- 支付收入统计。
- 渠道成本统计。
- 审计日志。
- 导出预留。

## 数据模型

新增表：`admin_audit_log`

- `id`
- `admin_user_id`
- `admin_user_name`
- `action`
- `resource_type`
- `resource_id`
- `request_path`
- `request_method`
- `request_body`
- `ip`
- `user_agent`
- `created_at`

新增表：`dashboard_daily_stat`

- `stat_date`
- `new_users`
- `paid_orders`
- `gross_revenue_cents`
- `refund_cents`
- `revenue_cents`
- `ai_tasks`
- `ai_success_tasks`
- `ai_failed_tasks`
- `provider_cost`
- `avg_latency_ms`
- `feedback_new`
- `calculated_at`

趋势接口的历史日期使用 `dashboard_daily_stat`，缺失日期按需计算并写入；服务启动后后台任务每日刷新最近历史窗口。今天的数据实时计算，不缓存过期结果。

## API 设计

- `GET /admin/dashboard/summary`
- `GET /admin/dashboard/trends`
- `GET /admin/dashboard/ai-stats`
- `GET /admin/dashboard/payment-stats`
- `GET /admin/audit-logs`
- `POST /admin/audit-logs/export`
- `POST /admin/audit-logs/cleanup`
- `POST /admin/vip/orders/export`
- `POST /admin/app-users/:id/points-ledgers/export`
- `POST /admin/invites/export`

## 开发步骤

1. 新增审计日志 middleware，仅管理端写接口记录。
2. 新增 dashboard service，聚合用户、订单、会员、AI 任务数据。
3. 首页改为调用专门统计接口，不再分别拉多个列表。
4. 增加 provider call log 统计。
5. 已引入历史趋势日统计按需生成、缓存和每日后台刷新，减轻趋势图对大表的重复聚合压力。

## 验收标准

- 首页一接口返回完整统计。
- 能查看最近 7/30 天趋势，历史日期使用日统计缓存且会每日刷新，今天仍实时计算。
- 收入口径能区分毛收入、成功退款额和净收入；退款失败或退款中的订单不扣减收入。
- 能查看 AI 成功率、失败率、平均耗时、渠道成本。
- 生产自检能提示支付运营风险，超时待支付订单、待处理退款和退款失败订单不会被忽略。
- 管理端写操作可在审计日志查询。
- 审计日志不能记录明文密码、token、API key、支付/存储密钥或证书 PEM。
- 审计日志可按当前筛选条件导出 CSV 文件。
- 审计日志可按保留天数手动清理，并可按系统设置自动清理，且不能清理最近 7 天。
- 生产自检能识别超过保留期仍未清理的审计日志，避免自动清理链路失效后长期堆积。
- VIP 订单可按当前筛选条件导出 CSV 文件。
- 用户详情内可导出该用户算力流水 CSV 文件。
- 邀请关系可导出 CSV 文件。

## 风险点

- 统计口径要持续对齐真实财务规则，尤其是退款到账时间、部分退款、试用订单和自动续费订单。
- 审计日志脱敏字段需要随新增配置项持续维护。
