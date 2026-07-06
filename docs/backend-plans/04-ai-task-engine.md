# 04 AI 生成任务引擎开发计划

## 当前状态

- 已有接口：`/api/v1/ai/text/generate`、`image/generate`、`video/generate`、`tts/generate`。
- 已有任务表：`ai_tasks`。
- 已有 Redis + Asynq worker。
- 已有统一任务接口：`POST /api/v1/ai/tasks`、任务列表、详情、取消。
- 已有任务事件表：`ai_task_event`。
- 已有工具成本配置，提交任务会按 `toolCode` 读取工具配置成本。
- 已有 C 端算力账户扣费、失败退款、取消退款和并发余额保护。
- 已有 Provider 路由、调用日志、结果资产沉淀。
- 已有管理端任务详情视图，聚合任务、事件时间线、服务商调用日志、扣费/退款流水和输入输出资产。
- 已有管理端 AI 任务人工退款入口，按 `refund` 权限执行，写入 `ai_refund` 流水和 `manual_refunded` 事件。
- 已有管理端 AI 任务人工重试入口，按 `retry` 权限仅允许失败/取消任务重置并重新入队，写入 `manual_retry` 和 `manual_retry_enqueued` 事件，重试不重复扣费。
- 已有工具参数 schema 后端校验：支持必填、类型、枚举、数值范围和数组/字符串长度，校验失败不会建任务、入队或扣算力。
- 已有工具素材关系校验：提交任务时会校验素材 ID 归属当前用户、未删除、未审核拒绝，并支持通过 `assetType` / `assetTypes` 限制素材类型。
- 已有生产自检 AI 任务积压检查：`pending` 超过 30 分钟或 `processing` 超过 2 小时会提示 worker、Redis 队列或渠道异常，生产环境作为阻断项。
- 已有生产自检 AI 结果沉淀检查：成功任务必须有结果，图片/视频/音频/画质修复等媒体任务必须写入 `output_assets` 并沉淀 `user_asset`，生产环境作为阻断项。
- 已有生产自检 AI 调用日志检查：成功任务必须有关联的 Provider 成功调用日志，生产环境会拦截 mock 成功日志或缺失渠道身份的成功日志。

## 剩余项

- 真实 AI provider 需要配置、测试调用、健康检查和真实结果验收；当前本地仍主要依赖 mock/HTTP adapter。
- 更复杂的多槽位素材语义校验仍需按真实工具工作流继续细化。

## 目标

把 AI 任务引擎做成稳定的异步任务系统，支持多工具、参数化、扣费、查询、失败退款、任务列表。

## 功能范围

- 提交任务。
- 任务列表。
- 任务详情。
- 任务取消。
- 失败退款。
- 参数校验。
- 不同工具成本配置。
- 用户历史任务。

## 数据模型调整

扩展 `ai_tasks`：

- `tool_code`
- `input_assets`
- `output_assets`
- `progress`
- `refund_status`
- `started_at`
- `finished_at`

新增表：`ai_task_event`

- `id`
- `task_id`
- `event_type`
- `message`
- `payload`
- `created_at`

## API 设计

- `POST /api/v1/ai/tasks`
- `GET /api/v1/ai/tasks`
- `GET /api/v1/ai/tasks/:id`
- `POST /api/v1/ai/tasks/:id/cancel`

兼容旧接口：

- 旧的 `/text/generate` 等接口保留，内部转换为 `POST /tasks`。

## 开发步骤

1. 新增统一任务提交 DTO：`toolCode + taskType + prompt + extra + assetIds`。
2. 将成本从硬编码迁移到工具配置或成本配置表。
3. worker 更新任务进度和事件日志。
4. 增加任务列表和分页接口。
5. 增加用户维度权限校验，只能查自己的任务。
6. 失败、超时、入队失败统一走退款 service。
7. 小程序生成页和最近任务页接入任务列表。

## 验收标准

- 用户能提交文字、图片、视频、TTS 任务。
- 任务状态可轮询。
- 任务失败能自动退款。
- 用户只能看到自己的任务。
- worker 重试不会导致重复扣费。
- 管理端能对失败/取消任务发起人工重试，并能在事件时间线里追踪操作。
- 工具参数不符合 `params_schema` 时会直接返回业务错误，且不会扣减算力。
- 工具提交携带素材时，只能使用当前用户未删除且未被拒绝的素材；配置 `assetType` / `assetTypes` 时素材类型必须匹配。
- 生产自检能识别长期停留在 `pending` / `processing` 的 AI 任务，便于上线前处理卡住任务。
- 生产自检能识别成功任务缺结果、媒体任务缺输出资产或未沉淀作品，避免任务成功但“我的空间”和任务详情无可用结果。
- 生产自检能识别成功任务缺 Provider 成功调用日志、仍由 mock 渠道成功返回或成功日志缺渠道身份，避免任务状态成功但没有真实调用证据。

## 风险点

- 异步任务要处理重复消费。
- 第三方 provider 同步/异步模式不同，必须统一成任务状态模型。
