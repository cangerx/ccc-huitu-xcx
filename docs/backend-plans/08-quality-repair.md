# 08 画质修复功能开发计划

## 当前状态

- 已完成资产上传、上传完成写入 `user_asset`、画质修复任务提交、任务列表和详情接口。
- 已完成 `quality_repair` 任务类型、模式/场景参数、源资产归属校验、算力扣减和失败退款。
- 小程序画质修复页已支持选择图片/视频、上传、提交修复任务、查看任务列表。
- 已完成长耗时轮询体验：轮询会显示排队/处理中耗时，长任务提示用户可离开页面；达到前端等待上限后不会把仍在处理的任务判为失败，而是保留任务状态并引导到最近任务继续查看。
- AI worker 成功后会将结果写入用户资产，供我的空间复用。

## 剩余项

- 真实画质修复效果依赖真实 AI provider，目前本地主要验证的是任务链路。
- 大文件生产上传需要对象存储直传、CDN、公网域名和小程序 upload/download 合法域名联调。
- 视频修复如需实时进度百分比，后续可继续接 SSE/WebSocket；当前已具备更友好的长轮询和后台查看体验。

## 目标

实现图片/视频上传、画质修复任务提交、任务进度、结果保存、最近任务。

## 功能范围

- 图片/视频上传。
- 修复模式：高清、超清、AI 超清、人像增强、商品超清、文字增强。
- 任务提交。
- 最近任务。
- 结果预览和保存。

## 数据模型

新增或复用表：`user_asset`

- `id`
- `user_id`
- `asset_type`
- `url`
- `mime_type`
- `size_bytes`
- `width`
- `height`
- `duration_ms`
- `created_at`

扩展 `ai_tasks.extra` 或 `input_params`：

- `mode`
- `sourceAssetId`
- `scene`

## API 设计

- `POST /api/v1/assets/upload-token`
- `POST /api/v1/assets/complete`
- `POST /api/v1/quality/tasks`
- `GET /api/v1/quality/tasks`
- `GET /api/v1/quality/tasks/:id`

## 开发步骤

1. 先接本地或对象存储上传流程。
2. 上传完成后写入 `user_asset`。
3. 画质修复任务提交时校验资产归属。
4. 转换为统一 AI 任务，`toolCode=quality_repair`。
5. worker 根据模式选择 provider capability。
6. 结果写入用户资产，供我的空间复用。

## 验收标准

- 用户可上传图片并提交修复任务。
- 最近任务能看到处理状态。
- 成功后生成结果资产。
- 非本人不能访问源文件和结果文件。

## 风险点

- 大文件上传不能直接走普通 JSON 接口。
- 视频修复耗时长，目前前端已做长轮询、耗时提示和后台任务查看；如需实时进度百分比，可继续补 websocket/SSE。
