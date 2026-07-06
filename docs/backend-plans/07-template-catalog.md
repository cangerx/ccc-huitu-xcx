# 07 模板中心配置开发计划

## 当前状态

- 已完成模板分类、模板、使用记录模型：`app_template_category`、`app_template`、`app_template_usage`。
- 已完成模板 seed、公开列表、详情、使用模板创建 AI 任务接口。
- 已完成小程序模板页读取后端 `/api/v1/templates`，失败时保留本地 fallback。
- 已完成后台模板/分类 CRUD 页面。
- 已完成模板使用次数统计和 VIP 标记字段。
- 已完成 VIP 模板基础会员校验，非有效会员不能使用 `vipOnly` 模板创建任务。
- 已完成 `requiredMemberType` 模板会员等级校验，后台可配置所需会员类型；空值保持任意有效会员兼容。
- 已完成模板素材 schema：后台可配置 `materialSchema`，公开接口透传，小程序按配置选择/上传素材，使用模板时后端校验素材数量和归属并记录到 AI 任务。
- 已完成管理端模板封面和预览图上传：表单可上传图片到当前存储配置，本地写入 `uploads/admin-content/template-*`，对象存储返回预签名 PUT 和 `storage.public_url` 下的 URL。
- 已完成生产自检基础内容字段检查：启用模板缺少 key、标题、任务类型或提示词模板会提示，生产环境作为阻断项。
- 已完成生产自检内容媒体地址检查：启用模板缺少封面、本地封面/预览图、生产非 HTTPS 或非 `storage.public_url` 前缀地址会提示，生产环境作为阻断项。

## 剩余项

- 模板封面和预览图仍需在生产环境切换到真实对象存储/CDN 并完成真实桶、CORS 和 CDN 访问验收。
- 复杂模板编辑器不在当前版本内，当前先支持 JSON schema 配置素材数量约束。

## 目标

支持模板中心后台配置、筛选、搜索、详情、使用模板生成任务。

## 功能范围

- 模板分类。
- 模板标签。
- 模板列表。
- 模板搜索。
- 模板详情。
- 免费/VIP 权限。
- 使用次数统计。
- 素材数量配置与素材绑定。

## 数据模型

新增表：`template_category`

- `id`
- `name`
- `code`
- `sort`
- `enabled`

新增表：`template`

- `id`
- `category_id`
- `title`
- `code`
- `cover_url`
- `preview_urls`
- `task_type`
- `prompt_template`
- `material_schema`
- `is_free`
- `vip_required`
- `tags`
- `sort`
- `enabled`
- `usage_count`
- `created_at`
- `updated_at`

新增表：`template_usage`

- `id`
- `template_id`
- `user_id`
- `task_id`
- `created_at`

## API 设计

小程序端：

- `GET /api/v1/templates`
- `GET /api/v1/templates/:code`
- `POST /api/v1/templates/:code/use`

管理端：

- `GET /admin/templates`
- `POST /admin/templates`
- `PUT /admin/templates/:id`
- `DELETE /admin/templates/:id`
- `PUT /admin/templates/:id/status`

## 开发步骤

1. 新增模板模型和 seed。
2. 小程序模板页改为分页读取。
3. 支持 `keyword/category/tag/free/vip/sort` 查询。
4. 使用模板时生成 AI 任务，并记录 `template_usage`。
5. VIP 模板做会员校验。
6. 管理后台新增模板 CRUD。
7. 支持素材 schema 配置、使用校验和小程序素材上传提交。

## 验收标准

- 模板列表可搜索和筛选。
- 免费模板未登录可浏览，使用时按规则要求登录。
- VIP 模板非会员不能使用。
- 配置所需会员类型后，低等级会员不能使用模板，高等级会员可以正常创建任务并记录使用次数。
- 使用模板能创建 AI 任务并记录使用次数。
- 配置 `materialSchema` 后，小程序按 `min/max/required` 选择素材，模板使用接口拒绝缺少素材、超量素材和非本人素材。
- 生产自检能识别启用模板基础字段缺失，避免模板列表可见但无法生成任务。
- 生产自检能识别启用模板封面和预览图未迁移到生产对象存储/CDN，避免模板中心上线后媒体资源失效。

## 风险点

- 封面和素材文件需要配套对象存储，第一版可先用 URL 字段。
