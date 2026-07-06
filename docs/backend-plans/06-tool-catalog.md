# 06 工具中心配置开发计划

## 当前状态

- 已完成工具分类和工具配置模型：`app_tool_category`、`app_tool`。
- 已完成 seed，将当前工具中心内容、分类、成本、任务类型、介绍信息导入后端。
- 已完成小程序工具列表读取后端 `/api/v1/tools`，失败时保留本地 fallback。
- 已完成工具详情接口、后台工具/分类 CRUD 页面。
- 已完成 AI 任务按 `toolCode` 解析 `taskType` 和 `costPoints`。
- 已完成 `vipOnly` 工具后端会员校验，非有效会员不能绕过前端直接提交会员工具任务。
- 已完成 `requiredMemberType` 工具会员等级校验，后台可配置所需会员类型；空值保持任意有效会员兼容。
- 已完成工具参数 schema 后端校验，支持现有简化 JSON 格式和常见 `properties/required` JSON Schema 写法。
- 已完成小程序生成页动态参数表单，支持根据工具 `paramsSchema` 渲染文本、数字、开关和枚举参数，并随任务提交到 `extra`。
- 已完成管理端工具封面上传：表单可上传图片到当前存储配置，本地写入 `uploads/admin-content/tool-cover`，对象存储返回预签名 PUT 和 `storage.public_url` 下的 URL。
- 已完成生产自检基础内容字段检查：启用工具缺少 key、名称或任务类型会提示，生产环境作为阻断项。
- 已完成生产自检内容媒体地址检查：启用工具缺少封面、本地封面地址、生产非 HTTPS 或非 `storage.public_url` 前缀地址会提示，生产环境作为阻断项。

## 剩余项

- 工具封面仍需在生产环境切换到真实对象存储/CDN 并完成真实桶、CORS 和 CDN 访问验收。
- 部分工具仍是介绍页或通用生成页，后续需要按工具补专用工作流。

## 目标

让工具中心由后台配置，支持工具上下架、分类排序、封面、功能介绍、任务类型和成本绑定。

## 功能范围

- 工具列表。
- 工具分类。
- 工具详情/介绍页。
- 工具成本。
- 工具参数 schema。
- 工具上下架。

## 数据模型

新增表：`tool_category`

- `id`
- `name`
- `code`
- `sort`
- `enabled`
- `created_at`
- `updated_at`

新增表：`tool`

- `id`
- `category_id`
- `name`
- `code`
- `icon`
- `cover_url`
- `preview_style`
- `task_type`
- `cost_points`
- `route_url`
- `intro_title`
- `intro_content`
- `params_schema`
- `enabled`
- `sort`
- `created_at`
- `updated_at`

## API 设计

小程序端：

- `GET /api/v1/tools`
- `GET /api/v1/tools/:code`

管理端：

- `GET /admin/tools`
- `POST /admin/tools`
- `PUT /admin/tools/:id`
- `DELETE /admin/tools/:id`
- `GET /admin/tool-categories`
- `POST /admin/tool-categories`
- `PUT /admin/tool-categories/:id`

## 开发步骤

1. 新增工具和分类模型。
2. 写 seed，把当前小程序静态工具列表导入数据库。
3. 小程序工具页改为读取 `/api/v1/tools`。
4. 生成任务提交时传 `toolCode`，后端按工具配置决定 `taskType` 和 `costPoints`。
5. 管理后台增加工具配置页面。

## 验收标准

- 工具页数据来自后端。
- 后台调整排序后小程序展示顺序变化。
- 下架工具小程序不展示。
- 工具成本变更后提交任务按新成本扣算力。
- VIP 工具非会员不能提交任务，有效会员可以正常提交并按工具成本扣算力。
- 配置所需会员类型后，低等级会员不能提交任务，高等级会员可以正常提交任务。
- 工具参数缺失、类型错误、枚举或范围不合法时，提交任务会失败且不会扣算力。
- 小程序进入工具生成页时，会根据 `paramsSchema` 展示可填写参数，提交时合并到 `extra` 并由后端二次校验。
- 生产自检能识别启用工具基础字段缺失，避免小程序工具列表和任务提交使用半残配置。
- 生产自检能识别启用工具封面未迁移到生产对象存储/CDN，避免工具中心上线后媒体资源失效。

## 风险点

- 工具参数差异较大，第一版用 `params_schema` JSON 承载，不要过早拆很多表。
