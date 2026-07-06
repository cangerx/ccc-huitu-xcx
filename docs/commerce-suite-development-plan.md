# 电商套图开发计划

更新时间：2026-07-06。

## 当前目标

先把第一个核心功能“电商套图”做成可真实联调的闭环：

1. 用户上传 1 到 3 张商品图。
2. AI 帮写结合商品图和用户输入卖点补全商品需求。
3. 用户选择平台、市场、语言、比例和套图结构。
4. 后端按套图结构生成多张图片。
5. 前端展示完整套图，支持预览、复制结果、保存/进入资产详情。

## 已完成链路

- 小程序 `commerce-suite-form` 已接入真实 AI 帮写：上传商品图后提交 `text_gen`，传入商品图 `assetIds`，轮询成功后生成“商品卖点&要求”草稿。
- 小程序电商套图表单已完成第一轮产品化：上传区展示主商品图、细节/角度图、包装/场景图三个槽位语义；平台预设会自动带出目标市场、语言、比例、平台重点、平台策略、默认套图结构、质量规则、禁用规则和文案排版规则；AI 帮写展示产品名称、核心卖点、适用人群、期望场景、具体参数、禁用词字段覆盖状态；帮写结果先作为草稿展示，用户可替换输入、追加、重写或清除，也可按字段单独应用，避免覆盖手填内容。
- 小程序电商套图表单已支持 AI 字段级补写/重写：用户可对产品名称、核心卖点、适用人群、期望场景、具体参数、禁用词单独调用视觉帮写，并把单字段结果合并到草稿或当前输入。
- 小程序电商套图表单已增加提交前联调检查点：在当前生成方案中展示商品图数量、需求字段覆盖、套图张数、平台规则，并把 `qualityRules / avoidRules / copyRules` 写入 AI 帮写和套图生成 `extra`。
- 小程序电商套图表单已增加真实样例回归入口和当前生成方案预览：样例数据独立沉淀，覆盖淘宝/天猫、1688、京东、拼多多、抖音小店、小红书商城、Amazon、Temu、Shopify 9 个平台；每个样例包含结构化商品需求、期望张数、期望结构、主检查项和禁用检查项，并在提交前核对平台、比例、总张数和每类套图数量。
- 小程序已增加 `check:commerce-suite-samples` 样例校验脚本，确保样例覆盖平台、字段、期望结构和检查点完整。
- 后端 `openai_chat` 已支持视觉素材：文本任务带图片资产时，会使用 OpenAI-compatible 的 `text + image_url` 多模态 message。
- 商品套图提交已包含：
  - `toolCode=commerce_set`
  - `taskType=image_gen`
  - `assetIds`
  - `platform / market / language / ratio`
  - `structureMode`
  - `outputCount`
  - `structure`
  - `sellingPoints`
  - `platformEmphasis`
  - `platformStrategy`
  - `qualityRules / avoidRules / copyRules`
  - `assetSlots`
  - `briefCoverage`
- 后端已校验 `commerce_set` 参数：结构不能为空，结构数量总和必须等于 `outputCount`。
- Worker 已支持套图 manifest：结果会保存为 `commerce_suite` JSON，前端生成页可解析并展示多张图。
- Worker 已支持真实单图模型编排：如果 provider 一次只返回 1 张图，后端会按 `structure` 拆分为多次单张生成请求，再汇总为同一个套图任务结果。
- 生成结果页已支持套图操作：整套保存到相册、复制失败图片地址、单张套图点击预览、单张套图作为参考图重做。
- 生成结果页已补齐套图单张操作：每张可单独保存到相册、复制地址、重做，并可跳转到对应作品详情；整套结果入口会优先进入我的空间同套图浏览。
- 生成结果页已增加整套复核：成功/失败套图会展示目标张数、已生成张数、作品沉淀、平台规则和失败单张；成功套图可直接进入作品集，并展示首条质量规则和禁用规则。
- 生成失败页已增加真实联调提示：按密钥/Secret Ref、存储 Public URL、上游超时、渠道限流、真实渠道未启用、参考图处理失败等常见原因给出后台处理入口。
- 我的空间作品详情已支持同套图浏览：后端资产列表可按 `sourceTaskId` 查询同一 AI 任务输出资产，用户从任意单张进入详情后可横向切换同套图、预览整套、保存整套和复制整套地址。
- 生成页已支持套图生成中单张状态：运行中会根据任务 `inputParams.structure` 和 `progress` 推导每张的等待/生成中/完成占位，任务完成或失败后再切换到 manifest 真实结果/失败单张。
- 套图子调用已写入 Provider 调用日志：每次真实上游调用记录 `callType=suite_item`、`suiteIndex`、`suiteLabel`、服务商任务 ID、耗时、真实成本和错误码；整单再写 `callType=task_summary` 汇总日志，后台任务详情和调用日志页均可查看。
- 后台已支持失败套图单张重试：失败的 `suite_item` 可在 AI 任务详情中创建免费子任务重试，成功后回写父套图 manifest 和输出资产；整套补齐后父任务恢复为成功。
- 用户端已支持失败套图单张重试：失败结果页展示已完成图片和失败占位，用户可只重试失败那一张，成功后刷新父套图结果。
- 后台 Provider 调用日志页已增加电商套图成本报表：按时间窗口汇总套图任务数、单张调用数、成功率、真实厂商成本、用户扣算力、单张均成本、单任务均扣算力、按套图类型聚合成本和最近任务成本；同时识别异常任务、异常套图类型、失败单张、调用数超过目标张数、成本偏高和耗时偏高。
- 后台 Provider 调用日志页已支持失败错误分类和筛选：密钥/鉴权、额度/余额、限流、超时、素材地址、参考图、无可用渠道、参数/模型、上游服务和未分类都会展示对应处置建议。
- 后台 AI 渠道页已支持明确测试模式：通用测试、图片单图测试、参考图测试；测试结果会返回 `probeMode`、服务商任务 ID、耗时和结果预览，并写入 Provider 调用日志。
- 后台 AI 渠道页已增加电商套图联调就绪清单：聚合真实 `text_gen`、真实 `image_gen`、mock 渠道、最近测试、最近探活和存储 Public URL 状态，读取后台最新存储配置后提示阻断项和警告项。
- 后台 AI 渠道页已增加电商套图真实样例验收卡：按 OpenAI、xAI、StepFun 展示模型、`secretRef`、小程序样例、执行顺序、验收点，并提供套图任务和调用日志入口。
- 后端已增加电商套图本地 mock 端到端回归：覆盖 C 端提交 `commerce_set`、worker 按结构逐张生成、manifest、`outputAssets`、我的空间按 `sourceTaskId` 查询整套资产、Provider `suite_item/task_summary` 调用日志和用户扣费余额。
- 生产自检已增加 `commerce_suite_integrity` 电商套图验收项：成功 `commerce_set` 任务会校验 `commerce_suite` manifest、`outputAssets`、同套图作品资产、成功 `suite_item` 日志和成功 `task_summary` 日志数量一致；开发环境提示 `warn`，生产环境阻断为 `fail`。

## 套图生成编排规则

后端入口仍然是一个 AI 任务，用户端只感知一次提交和一次扣费。

Worker 处理 `toolCode=commerce_set` 时：

1. 从 `inputParams.structure` 展开生成计划。
2. 每个结构项按 `count` 展开为单张计划。
3. 单张计划包含：
   - `suiteIndex`
   - `suiteTotal`
   - `suiteKey`
   - `suiteLabel`
   - `suiteRole`
   - `suitePrompt`
4. 默认按计划逐张调用 provider，并把 `outputCount / imageCount / n / count` 改写为 `1`。
5. 如果某次 provider 调用额外返回多张 `ResultURLs`，worker 会吸收这些 URL 并减少后续调用次数。
6. 每张调用都会把主 prompt 加上单张上下文，例如“本次只生成套图第 3/7 张、图片类型：场景图、单张要求：真实使用场景”。
7. 全部图片完成后，统一存储并写入 `resultUrl` manifest。

## 同步与异步

前端：

- 同步完成用户输入、上传素材登记、提交任务。
- 提交后跳转生成页。
- 生成页用 `pollTask` 轮询。

后端：

- `POST /api/v1/ai/tasks` 只创建任务并入队。
- Asynq worker 异步消费任务。
- Worker 内部可以对同一个 provider 做多次同步/异步提交和查询。
- 用户任务只在全部套图完成后标记 `succeeded`。
- 任意一张失败时，当前任务失败并走退款逻辑；后台和用户端都可基于失败的 `suite_item` 进行补偿式单张重试，重试成功后回写父套图结果。

## 模型参数适配规则

前端统一传业务参数，后端按渠道映射厂商参数：

- `ratio`：业务比例，后端转换成厂商 `size`、`aspect_ratio` 或 `resolution`。
- `outputCount`：业务总张数，套图编排后单张调用时改写为 `1`。
- `structure`：业务结构，不直接透传给图片厂商，worker 转成单张 prompt。
- `assetIds`：商品参考图，worker 加载为 `provider.TaskAsset`。

当前支持的图片 profile：

- OpenAI `gpt-image-2`
  - `requestMode=openai_image`
  - `modelProfile=openai_gpt_image_2`
  - 支持参考图时走 `/images/edits`
  - 尺寸由 `imageSize` 或 extra `size` 控制
- xAI `grok-imagine-image-quality`
  - `modelProfile=xai_grok_imagine_image_quality`
  - 使用 `aspect_ratio`、`resolution`、`response_format`
- StepFun `step-image-edit-2`
  - `modelProfile=stepfun_step_image_edit_2`
  - 无参考图时走 `/images/generations`
  - 有参考图时走 `/images/edits`
  - 参考图使用 multipart 字段 `image`

参数层约定：

1. 在前端只保留业务 `ratio / quality / style`。
2. 后端按 profile 自动映射默认 `size / aspect_ratio / resolution`。
3. 后台 AI 渠道配置页展示 profile 对应的参数说明。
4. provider 测试调用支持图片单图和参考图两种探测，分别验证文生图和图生图/编辑链路。

已落地的默认映射：

| 业务参数 | OpenAI gpt-image-2 | xAI Grok Imagine | StepFun step-image-edit-2 |
| --- | --- | --- | --- |
| `ratio=1:1` | `size=1024x1024` | `aspect_ratio=1:1` | `size=1024x1024` |
| `ratio=3:4` | `size=1024x1360` | `aspect_ratio=3:4` | `size=896x1184` |
| `ratio=4:5` | `size=1024x1280` | `aspect_ratio=4:5` | `size=896x1184` |
| `ratio=9:16` | `size=1024x1792` | `aspect_ratio=9:16` | `size=768x1360` |
| `ratio=16:9` | `size=1792x1024` | `aspect_ratio=16:9` | `size=1360x768` |
| `quality=hd/high/premium` | `quality=high` | `resolution=2k` | 使用默认模型质量 |
| `quality=standard/medium` | `quality=medium` | `resolution=1k` | 使用默认模型质量 |

## 后台配置细节

AI 渠道：

- 文字/视觉帮写需要至少一个 `text_gen` 渠道。
- 商品套图需要至少一个 `image_gen` 渠道。
- AI 渠道页顶部“电商套图联调”会显示是否具备真实套图联调条件；`fail` 项先处理，`warn` 项可用于开发联调但上线前必须确认。
- 如果使用 OpenAI-compatible 视觉文本模型，`text_gen` 渠道配置 `requestMode=openai_chat`。
- 如果使用图片模型，按厂商选择 `modelProfile`。
- 图片渠道保存后先执行“单图”测试，再执行“参考图”测试；OpenAI 和 StepFun 需要两项都通过，xAI 可先验收单图，参考图按实际服务商支持情况验证。
- `Secret Ref` 建议使用 `env:OPENAI_API_KEY` 这类环境变量引用，避免密钥明文写入数据库。

存储：

- 开发环境可用 `local`。
- 真实 AI 上游必须能访问用户上传图 URL；如果本地地址上游不可访问，需要使用公网 tunnel、对象存储或后续补 base64 转发能力。
- 生产环境建议切换 OSS/COS/S3/R2/CDN。

系统设置：

- 上线前跑生产检查。
- 成功电商套图任务必须通过 `commerce_suite_integrity`：manifest、输出资产、作品沉淀和 Provider 调用日志数量一致。
- 生产环境必须关闭 mock 登录和 mock AI 渠道。
- 必须配置 `AI_PROVIDER_SECRET` 加密渠道密钥。

## 下一步开发顺序

1. 真实联调一个 `text_gen` 视觉帮写渠道。
2. 真实联调 OpenAI `gpt-image-2` 图片渠道，先跑单图、参考图，再跑 7 张商品套图。
3. 按同样顺序验收 xAI、StepFun，并把真实错误码、参数差异和成本样本补回后台提示。
4. 用真实套图任务校准成本报表口径：按 `suite_item` 复核真实厂商成本，按 `task_summary` 对照用户扣费，并校准成本风险阈值。
5. 继续用真实生成结果校准样例检查项、平台样式预设、单张替换质量和整套保存体验。

## 真实厂商验收顺序

1. OpenAI `gpt-image-2`：后台选择 OpenAI 图片 Profile，配置 `secretRef=env:OPENAI_API_KEY`，先跑单图测试，再跑参考图测试，最后跑 7 张 `commerce_set`。
2. xAI `grok-imagine-image-quality`：后台选择 xAI 图片 Profile，配置 `secretRef=env:XAI_API_KEY`，优先跑单图测试并核对 `aspect_ratio/resolution`。
3. StepFun `step-image-edit-2`：后台选择 StepFun 图片 Profile，配置 `secretRef=env:STEPFUN_API_KEY`，单图测试验证 `/images/generations`，参考图测试验证 `/images/edits` multipart。
4. 每家厂商验收后都要检查调用日志和成本报表，再决定是否加入生产路由。

## 验收标准

- AI 帮写能基于上传商品图生成结构化卖点。
- AI 帮写草稿可预览、替换输入、追加到输入、按字段单独应用、重写和清除，用户未应用但输入为空时仍可用草稿提交生成。
- 上传区能明确主图、细节图、包装/场景图槽位，提交时 `assetSlots` 能进入任务 `extra`。
- 选择平台后能自动切换市场、语言、比例和平台重点，提交时 `platformEmphasis` 能进入任务 `extra`。
- 选择平台后能看到平台策略和默认套图结构，提交时 `platformStrategy` 和结构项 prompt 能进入任务 `extra`。
- 选择平台后能看到质量规则、禁用规则和文案排版规则，提交时 `qualityRules / avoidRules / copyRules` 能进入任务 `extra`。
- 表单可套用覆盖 9 个平台的真实样例需求，并在提交前预览当前套图结构和总张数，方便真实厂商联调复测。
- 样例回归数据有脚本校验，必须覆盖平台、商品需求字段、期望张数、期望结构、主检查项和禁用检查项。
- 表单提交前能看到商品图、字段覆盖、套图结构和平台规则的联调检查点。
- AI 帮写支持按字段单独补写/重写，字段结果可应用回商品卖点输入。
- 使用 mock 图片渠道时，商品套图能稳定生成 `outputCount` 张。
- 使用真实单图图片渠道时，worker 会调用 `outputCount` 次并生成完整 manifest。
- `resultUrl` 是 `commerce_suite` JSON。
- `outputAssets` 数量等于 `outputCount`。
- 前端生成页能展示所有套图项并可预览。
- 前端生成页在任务运行中能展示所有套图项的等待、生成中和已完成占位。
- 前端生成页能对套图单张执行保存、复制、重做和打开对应作品详情。
- 前端生成页能展示整套复核信息，用户可看到目标张数、生成张数、作品沉淀、平台规则、失败单张，并能从整套结果进入作品集。
- 前端失败页能把常见真实联调错误归类到 AI 渠道密钥、存储 Public URL、超时、限流、未启用真实渠道和参考图处理，给出明确后台排查方向。
- 我的空间作品详情能展示同套图缩略图，并支持整套预览、整套保存和整套地址复制。
- 失败任务会退款，不留下错误的成功状态。
- 后台可对失败套图的单张 `suite_item` 发起重试，子任务成功后父套图 manifest 对应图片被替换。
- 用户端失败结果页可只重试失败单张，重试成功后父套图展示完整结果。
- 后台可在 Provider 调用日志页查看套图成本报表，能区分真实厂商成本和用户扣算力，并能识别失败单张、调用数超过目标张数、成本偏高和耗时偏高的异常任务。
- 后台可在 Provider 调用日志页按失败错误分类筛选，并看到密钥/鉴权、额度/余额、限流、超时、素材地址、参考图、无可用渠道、参数/模型、上游服务等处置建议。
- 后台 AI 渠道页能分别执行图片单图测试和参考图测试，测试日志能定位厂商错误码和返回结果。
- 后台 AI 渠道页能看到电商套图联调就绪状态，保存渠道、测试、探活后自动刷新检查结果。
- 后台 AI 渠道页能按真实样例验收卡执行 OpenAI、xAI、StepFun 的单图、参考图、探活、7 张套图、日志和成本核对流程。
- 本地 mock 回归能不依赖真实 key 跑通提交、worker、manifest、资产沉淀、调用日志和扣费链路。
- 生产自检 `commerce_suite_integrity` 对成功套图返回 `ok`，异常 manifest、资产数量或 `suite_item/task_summary` 日志缺失会在开发环境 `warn`、生产环境 `fail`。
