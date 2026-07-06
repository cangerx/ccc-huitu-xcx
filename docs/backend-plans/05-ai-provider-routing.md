# 05 AI 渠道与调度管理开发计划

## 当前状态

- 已有 `ai_providers` 表。
- 已有成本优先 Router。
- 已有 HTTP Provider adapter 和 Mock Provider，按 `channel_type`/配置创建 provider。
- 已有渠道 CRUD、密钥加密/脱敏、测试调用、健康检查、调用日志接口。
- 已有管理后台 AI 渠道页面和 Provider 调用日志页面。
- 已有生产自检：真实渠道、禁止启用 mock 渠道、最近测试、最近健康检查、密钥配置、敏感字段风险检查、成功任务调用日志完整性检查。
- 已有启用渠道定时健康检查任务，服务启动后周期性刷新 `health_status` 与 `last_health_check`。
- 已完成基于 Provider 调用日志的 24 小时滚动失败率统计：写入调用日志后自动刷新 `recent_fail_rate` 与健康状态，路由会按成本叠加失败率惩罚排序；管理端失败率改为只读指标，避免人工覆盖调度数据。
- 已完成通用 HTTP Provider 响应字段映射：支持 `resultPath`、`statusPath`、`errorCodePath`、`errorPath`，测试调用、健康检查和真实任务失败时会把服务商错误码写入 Provider 调用日志。
- 已完成基于 `rate_limit_qps` 的路由限流：Router 会用最近 Provider 调用日志跳过达到 QPS 窗口的渠道；若全部候选都被限流，worker 会让队列稍后重试，耗尽重试后才失败退款。

## 剩余项

- 生产环境必须配置至少一个非 mock 的真实 AI provider，停用全部 mock provider，并完成后台测试调用和健康检查。
- 真实服务商异步任务回调、文件上传格式仍需要按具体供应商适配；错误码字段需按厂商配置 `errorCodePath` 并用真实失败样本验收。
- 后续可继续按服务商补更细的熔断、半开恢复、配额重置时间和排队退避策略。

## 目标

支持在后台配置多个 AI 服务商，按能力、成本、健康状态自动选择渠道，失败自动切换。

## 功能范围

- 渠道 CRUD。
- API key 加密存储。
- 渠道启停。
- 健康检查。
- 成本、优先级、失败率配置。
- 调用日志。
- 渠道路由测试。

## 数据模型

已有表：`ai_providers`

建议扩展：

- `model_name`
- `timeout_ms`
- `rate_limit_qps`
- `config_json`
- `secret_ref`

已有表：`provider_call_logs`

建议扩展：

- `request_id`
- `error_code`
- `error_message`
- `input_tokens`
- `output_tokens`

## API 设计

管理端：

- `GET /admin/ai/providers`
- `POST /admin/ai/providers`
- `PUT /admin/ai/providers/:id`
- `DELETE /admin/ai/providers/:id`
- `POST /admin/ai/providers/:id/test`
- `POST /admin/ai/providers/:id/health-check`
- `GET /admin/ai/provider-call-logs`

## 开发步骤

1. 新增 provider handler 和 service。
2. API key 入库前加密，返回前脱敏。
3. 根据 `channel_type` 注册真实 provider factory。
4. 增加健康检查任务，定时更新 `health_status`。
5. 调整 Router：健康状态、24 小时滚动失败率、成本、优先级综合排序。
6. 管理后台增加渠道列表、编辑、测试调用。

## 验收标准

- 管理后台可新增/停用渠道。
- 停用或 down 的渠道不会被调度。
- 渠道失败后能自动切换候选渠道。
- 写入调用日志后会自动刷新近 24 小时失败率，高失败率渠道会在路由中被降权。
- 生产自检能识别仍处于启用状态的 mock AI 渠道，避免成本优先路由在生产任务中选到 mock 结果。
- 调用日志记录真实 provider、耗时、成本、成败。
- 成功任务必须有 `task_id > 0` 的 Provider 成功调用日志；渠道测试/健康检查日志不能替代任务调用日志，mock 或缺渠道身份的成功日志会被生产自检提示。

## 风险点

- API key 不能明文返回前端。
- 真实服务商错误码字段不一致，需要为每个厂商配置 `errorCodePath` 并持续归类运营处置策略。
