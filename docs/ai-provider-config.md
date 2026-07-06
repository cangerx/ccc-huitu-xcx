# AI 渠道配置说明

后台路径：`AI渠道`。

## 通用字段

- `name`：渠道名称，用于日志和后台识别。
- `capability`：能力类型，支持 `text_gen`、`image_gen`、`video_gen`、`tts`、`quality_repair`。
- `channelType`：渠道类型，支持 `mock`、`official`、`domestic`、`overseas`、`relay`。
- `baseURL`：真实服务商 API 基地址，不要带最后的 `/`。
- `apiKey`：后台录入后会加密存储；也可以用 `secretRef` 从环境变量读取。
- `secretRef`：格式建议为 `env:OPENAI_API_KEY`，运行时从环境变量读取。
- `modelName`：服务商模型名或部署名。
- `timeoutMs`：单次提交和查询超时时间，默认 15000。
- `configJson`：服务商差异化配置，见下方示例。

生产环境要求：

- 真实渠道不能使用 `mock`，且 `baseURL` 必须是合法 HTTPS 地址。
- `timeoutMs` 必须在 `1000` 到 `120000` 之间，避免过短导致误失败或过长拖垮 worker。
- `rateLimitQps` 必须在 `0` 到 `1000` 之间；`0` 表示不在本字段限流。
- 使用 `secretRef` 时，`env:` 后面的环境变量必须在后端进程环境中存在且非空。
- 密钥只能放在 `apiKey` 或 `secretRef`，不要写入 `configJson` 的 `apiKey`、`secret`、`token`、`Authorization` 等字段。

## 通用任务接口

适用于返回 `providerTaskId`、`status`、`resultUrl` 或 `text` 的任务型服务商：

```json
{
  "submitPath": "/tasks",
  "queryPath": "/tasks/{providerTaskId}",
  "authHeader": "Authorization",
  "authScheme": "Bearer",
  "headers": {
    "X-Client": "ai-xcx"
  }
}
```

提交请求体：

```json
{
  "taskType": "image_gen",
  "prompt": "用户输入",
  "model": "模型名",
  "extra": {}
}
```

## OpenAI-compatible 文本接口

适用于兼容 `/chat/completions` 的文本模型：

```json
{
  "requestMode": "openai_chat",
  "submitPath": "/chat/completions",
  "authHeader": "Authorization",
  "authScheme": "Bearer",
  "systemPrompt": "You are a concise assistant.",
  "maxTokens": 1024,
  "temperature": 0.7
}
```

配套字段：

- `baseURL`：例如 `https://api.openai.com/v1` 或中转服务商的兼容地址。
- `modelName`：例如 `gpt-4o-mini`。
- `secretRef`：例如 `env:OPENAI_API_KEY`。
- `capability`：使用 `text_gen`。

该模式会发送：

```json
{
  "model": "gpt-4o-mini",
  "messages": [
    { "role": "system", "content": "systemPrompt" },
    { "role": "user", "content": "用户输入" }
  ],
  "max_tokens": 1024,
  "temperature": 0.7
}
```

并解析 `choices.0.message.content` 作为任务结果文本。

## 图片渠道测试

后台 `AI渠道` 页面提供三类测试：

- `测试`：按渠道能力做兼容性测试；图片渠道默认走参考图模式，保持旧行为。
- `单图`：只提交 prompt 和 `ratio=1:1 / quality=standard / imageCount=1`，不带参考图，用于验证文生图接口。
- `参考图`：提交同样的业务参数，并附带一张内置 1x1 PNG 参考图，用于验证图生图/编辑接口和 multipart 上传链路。

选择图片模型 Profile 后，后台会自动填入厂商默认 Base URL、模型名、`configJson` 和建议 `secretRef`，并展示该厂商的测试顺序、接口路径和验收点。

AI 渠道列表顶部会显示“电商套图联调”清单：

- 视觉帮写渠道：至少一个启用的非 mock `text_gen`。
- 图片生成渠道：至少一个启用的非 mock `image_gen`。
- Mock 渠道：真实联调前应停用启用中的 mock provider。
- 帮写测试：真实 `text_gen` 需要有最近测试和探活记录。
- 图片测试：真实 `image_gen` 需要有最近单图/参考图测试记录和探活记录。
- 图片素材访问：读取后台最新存储配置，检查 `Public URL` 是否满足真实参考图联调要求。

清单状态为 `fail` 时先补渠道或存储；状态为 `warn` 时可继续开发联调，但上线前要处理 mock、本地存储或 Public URL 风险。

测试返回会包含：

- `probeMode`：本次测试模式。
- `providerTaskId`：服务商任务 ID。
- `latencyMs`：提交到成功的耗时。
- `resultUrl` / `outputPreview`：服务商返回的结果预览。

Provider 调用日志会对失败记录生成错误分类和处置建议，后台可按错误分类筛选：

- `auth`：密钥/鉴权，检查 API Key、Secret Ref、环境变量和厂商账号权限。
- `quota`：额度/余额，检查厂商余额、套餐额度、计费开关和模型权限。
- `rate_limit`：限流，降低 QPS、稍后重试或启用备用渠道。
- `timeout`：超时，检查厂商耗时、网络、worker 队列和 `timeoutMs`。
- `storage_url`：素材地址，检查 Public URL 是否公网 HTTPS。
- `reference_asset`：参考图，检查上传资产、后端下载和 multipart 转发。
- `provider_unavailable`：无可用渠道，启用真实 provider 并停用 mock。
- `invalid_request`：参数/模型，检查模型名、Profile、尺寸比例和厂商参数。
- `provider_error`：上游服务，查看厂商状态和服务商任务 ID。
- `unknown`：未分类，保留真实样本后补充错误码字典。

建议真实接入顺序：

1. 文本/视觉帮写渠道先执行普通 `测试` 和 `探活`。
2. 图片渠道先执行 `单图`，确认纯文生图参数、尺寸和返回解析正确。
3. 需要商品参考图的模型再执行 `参考图`。OpenAI `gpt-image-2` 和 StepFun `step-image-edit-2` 必须重点验收参考图链路；xAI Grok Imagine 可先验收单图链路。
4. 两类测试都成功后，再提交真实 `commerce_set` 套图任务。

## 本地开发存储与真实图片联调

后台 `存储配置` 支持先选择 `local`，开发阶段可以跑 mock 渠道、base64 图片落盘、后台预览和普通任务流转。

接真实图片上游时要区分两类链路：

- OpenAI `gpt-image-2`、StepFun `step-image-edit-2`：参考图请求可由后端先下载用户上传图片，再用 multipart 转发给厂商。前提是后端进程能访问用户上传素材 URL。
- xAI `grok-imagine-image-quality`：参考图如果走 JSON `image` URL，URL 必须能被 xAI 公网访问，不能是 `localhost`、`127.0.0.1`、内网 IP 或 HTTP 地址。

建议顺序：

1. 开发早期用 `local`，不填 Public URL，只跑 mock/base64 和后台链路。
2. 接真实图片模型前，如果还不切对象存储，给后端开公网 HTTPS tunnel，并在存储配置页填写 Public URL。
3. 正式生产切到 OSS/COS/S3/R2/CDN，Public URL 必须是公网 HTTPS，并同步到小程序 download 合法域名。
4. 保存存储配置后，生产自检会检查 `AI图片素材访问`；启用真实图片渠道时，本地不可访问或非公网 Public URL 会在生产环境阻断。

## 官方图片模型配置样例

### OpenAI gpt-image-2

后台字段：

- `capability`: `image_gen`
- `channelType`: `official`
- `baseURL`: `https://api.openai.com/v1`
- `modelName`: `gpt-image-2`
- `secretRef`: `env:OPENAI_API_KEY`

`configJson`:

```json
{
  "modelProfile": "openai_gpt_image_2",
  "imageSize": "1024x1024",
  "imageQuality": "medium",
  "imageFormat": "webp",
  "outputCompression": 85,
  "background": "auto",
  "moderation": "auto"
}
```

验收：

1. 执行 `单图`，确认 `/images/generations` 可返回 `b64_json`。
2. 执行 `参考图`，确认 `/images/edits` 的 `image[]` multipart 可用。
3. 提交 `commerce_set` 七张套图，确认每张 `suite_item` 都有日志和成本。

### xAI Grok Imagine

后台字段：

- `capability`: `image_gen`
- `channelType`: `official`
- `baseURL`: `https://api.x.ai/v1`
- `modelName`: `grok-imagine-image-quality`
- `secretRef`: `env:XAI_API_KEY`

`configJson`:

```json
{
  "modelProfile": "xai_grok_imagine_image_quality",
  "aspectRatio": "1:1",
  "resolution": "1k",
  "imageFormat": "url",
  "imageCount": 1
}
```

验收：

1. 执行 `单图`，确认 `/images/generations` 的 JSON 请求可返回 URL。
2. 如使用参考图，执行 `参考图`，确认 `image` 字段模式被服务商接受。
3. 重点核对 `aspect_ratio`、`resolution` 和 `n` 是否按套图单张请求落到调用日志。

### StepFun step-image-edit-2

后台字段：

- `capability`: `image_gen`
- `channelType`: `domestic`
- `baseURL`: `https://api.stepfun.com/v1`
- `modelName`: `step-image-edit-2`
- `secretRef`: `env:STEPFUN_API_KEY`

`configJson`:

```json
{
  "modelProfile": "stepfun_step_image_edit_2",
  "imageSize": "1024x1024",
  "imageFormat": "b64_json"
}
```

验收：

1. 执行 `单图`，确认无参考图时走 `/images/generations` JSON。
2. 执行 `参考图`，确认带参考图时走 `/images/edits` multipart，表单字段为 `image`。
3. 提交 `commerce_set` 前必须保证商品图 URL 可被后端下载并转发给 StepFun。

## 电商套图真实验收清单

1. 后台停用 mock `image_gen`，启用一个真实图片渠道。
2. 后台执行 `单图`、`参考图` 和 `探活`，三项成功后再跑用户任务。
3. 小程序上传 1 到 3 张商品图，确认资产 URL 是公网 HTTPS 或后端可下载地址。
4. 小程序提交 `commerce_set`，选择 `ratio=1:1`，先生成 7 张。
5. 后台 `AI任务` 查看父任务：`resultUrl` 为 `commerce_suite` manifest，`outputAssets` 数量等于输出张数。
6. 后台 `Provider调用日志` 查看每张 `suite_item`：`suiteIndex` 连续、`providerTaskId` 存在、`actualCost` 有值、失败时 `errorCode/errorMessage` 可读，并能看到错误分类和处置建议。
7. 后台 `Provider调用日志` 的电商套图成本报表复核真实成本和用户扣算力，优先处理异常任务、失败单张、调用数超过目标张数、成本偏高和耗时偏高项。
8. 失败时先点失败单张的 `重试本张`，确认子任务成功后父套图 manifest 被修复。

## 自定义响应映射

如果服务商字段不标准，可以在 `configJson` 中设置点路径：

```json
{
  "submitPath": "/generate",
  "resultPath": "payload.answer",
  "statusPath": "payload.status",
  "errorCodePath": "payload.error.code",
  "errorPath": "payload.error.message"
}
```

异步服务商还可以指定：

```json
{
  "responseAsync": true,
  "taskIdPath": "data.jobId",
  "statusPath": "data.state",
  "queryPath": "/jobs/{providerTaskId}",
  "resultPath": "data.outputUrl"
}
```

## 验收

- 后台保存渠道后执行“测试调用”，成功后会生成 Provider 调用日志。
- 执行“健康检查”成功后 `healthStatus` 应更新为 `healthy`。
- 执行“测试调用”或真实任务失败时，`errorCodePath` 提取到的服务商错误码应写入 Provider 调用日志的 `errorCode`，便于定位限流、余额不足、模型不存在等厂商差异问题。
- 如果使用 `secretRef`，部署环境必须提前设置对应环境变量。
- 上线前执行 `-production-check`，真实启用渠道必须同时具备最近测试时间、最近探活时间，且健康状态不能是 `down`。
