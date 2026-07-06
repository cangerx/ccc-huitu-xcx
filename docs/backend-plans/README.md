# 后端功能开发计划索引

> 日期：2026-07-03
> 范围：`admin-server` 后端、`admin-web` 管理端接口、小程序 `client-app` 业务接口。

## 当前后端状态

- 已有基础服务：Gin + Gorm + MySQL + Redis + Asynq。
- 已有管理端认证、RBAC、菜单、按钮权限、动态路由、审计日志、审计日志导出/清理、VIP 订单导出、用户算力流水导出和邀请关系导出。
- 已有小程序 C 端账号域：微信登录、mock 登录开关、刷新 token、手机号绑定、资料接口。
- 已有 C 端算力账户、流水、会员、订单、支付、资产、收藏、反馈、邀请、工具/模板、画质修复等业务接口，邀请奖励已接入手机号、IP、设备和支付账号风控。
- 已有 AI 异步任务主链路：提交任务、扣算力、入队、worker 消费、Provider 路由、失败退款、任务轮询、结果资产沉淀、管理端任务详情、人工退款和人工重试。
- 已有后台页面：C 端用户、工具、模板、套餐、订单、会员、AI 渠道、AI 任务、调用日志、资产、反馈、邀请、审计、小程序配置、支付配置、存储配置、系统设置。

## 当前进度总览

详见 [progress.md](./progress.md)。后续判断“还有什么没完成”以该文件和 [生产上线检查清单](../production-checklist.md) 为准。

## 计划文档

1. [账号与鉴权](./01-auth-account.md)
2. [个人中心与算力账户](./02-profile-points.md)
3. [会员套餐、订单与支付](./03-vip-plan-order-payment.md)
4. [AI 生成任务引擎](./04-ai-task-engine.md)
5. [AI 渠道与调度管理](./05-ai-provider-routing.md)
6. [工具中心配置](./06-tool-catalog.md)
7. [模板中心配置](./07-template-catalog.md)
8. [画质修复功能](./08-quality-repair.md)
9. [我的空间、收藏与作品资产](./09-user-assets-favorites.md)
10. [反馈与邀请有礼](./10-feedback-invite.md)
11. [后台 RBAC 与系统管理](./11-admin-rbac-system.md)
12. [运营看板、统计与审计日志](./12-admin-ops-dashboard-audit.md)
13. [剩余需求与开发顺序](./13-remaining-roadmap.md)

## 建议开发顺序

1. 先补真实 AI 联调准备提示：本地存储、公网 URL、对象存储和参考图链路限制。
2. 配置真实 AI provider，优先验收 OpenAI `gpt-image-2`，再验收 xAI 和 StepFun。
3. 优化电商套图第一个核心功能：上传槽位、AI 帮写结构化、平台预设、生成状态和整套保存。
4. 做生产资源联调：域名、MySQL、Redis、对象存储、JWT、`AI_PROVIDER_SECRET`。
5. 配置真实微信小程序 AppID/Secret，关闭 mock 登录，完成真机登录验收。
6. 配置真实微信/支付宝商户、证书、回调地址，完成真实支付验签和退款验收。
7. 最后执行生产自检、管理端构建、小程序构建和真实联调验收。

## 统一约定

- 成功响应沿用当前格式：`{ code: "0000", msg, data }`。
- 登录失效沿用当前登出码：`8888 / 8889`。
- 管理端接口前缀继续使用 `/systemManage` 和 `/admin/*` 扩展。
- 小程序业务接口建议统一使用 `/api/v1/*`。
- 金额统一使用分作为整数存储。
- 算力统一使用 `points` 整数存储。
- 所有写接口必须记录 `created_at / updated_at`，关键运营动作记录审计日志。
