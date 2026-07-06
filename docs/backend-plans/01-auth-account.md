# 01 账号与鉴权开发计划

## 当前状态

- 已完成管理端账号密码登录：`POST /auth/login`、刷新 token、用户信息。
- 已完成独立 C 端用户体系：`app_user`、`app_user_auth`，与后台 `sys_user` 隔离。
- 已完成小程序登录接口：`POST /api/v1/auth/wechat-login`，支持真实 `code2session` 和后台动态 mock 登录开关。
- 已完成 C 端 token 刷新、退出、资料读取/更新、手机号绑定接口。
- 已完成管理端 C 端用户列表、详情、启停接口；`admin-web` 有 C 端用户列表页。
- 小程序端已改用 C 端登录与个人资料接口，不再复用后台管理员登录。
- 已完成生产自检 C 端账号登录检查：缺少 `app_user` / `app_user_auth` 迁移、模拟登录凭证、启用用户使用 `mock_` openid 或启用用户缺少登录凭证会提示，生产环境作为阻断项。
- 已完成生产自检微信小程序配置检查：生产环境要求 AppID/Secret、`code2session`、request/upload/download 合法域名为 HTTPS 公网地址，socket 域名如配置必须为 WSS 公网地址。

## 剩余项

- 生产环境需要配置真实微信小程序 AppID/Secret、合法 request/upload/download/socket 域名，并关闭 mock 登录。
- 生产迁移前需要清理本地 mock C 端用户和模拟登录凭证，确保启用用户已绑定真实微信登录凭证。
- 手机号绑定目前是基础明文绑定接口，微信手机号授权解密/风控还需要按正式小程序能力联调。
- 管理端 C 端用户详情页已补资料、会员、资产、算力流水、订单、任务聚合视图。

## 目标

建立小程序 C 端独立账号域，同时保留管理后台账号体系。管理端继续使用 RBAC，C 端使用用户身份和会员权益判断，不混用管理员角色。

## 功能范围

- 微信小程序登录。
- 手机号绑定。
- Token 刷新。
- 用户资料读取和更新。
- 管理员账号与 C 端账号隔离。

## 数据模型

新增表：`app_user`

字段建议：

- `id`
- `openid`
- `unionid`
- `phone`
- `nickname`
- `avatar`
- `gender`
- `status`
- `last_login_at`
- `created_at`
- `updated_at`

新增表：`app_user_auth`

- `id`
- `user_id`
- `provider`
- `provider_user_id`
- `credential_snapshot`
- `created_at`
- `updated_at`

## API 设计

小程序端：

- `POST /api/v1/auth/wechat-login`
- `POST /api/v1/auth/bind-phone`
- `POST /api/v1/auth/refresh-token`
- `GET /api/v1/me`
- `PUT /api/v1/me`
- `POST /api/v1/auth/logout`

管理端：

- `GET /admin/app-users`
- `GET /admin/app-users/:id`
- `PUT /admin/app-users/:id/status`

## 开发步骤

1. 新增 `AppUser`、`AppUserAuth` 模型。
2. 新增 C 端 JWT issuer，避免与管理端 token 混淆。
3. 新增小程序登录 handler。
4. 接入微信 `code2session`，开发环境保留 mock 开关。
5. 支持手机号绑定，保存脱敏手机号。
6. 小程序 `api/auth.ts` 改为 C 端接口。
7. 管理后台新增 C 端用户列表。

## 验收标准

- 小程序可通过微信 code 登录并拿到 token。
- 管理后台账号不能调用 C 端用户接口。
- C 端 token 不能访问 `/systemManage/*`。
- 禁用用户再次请求返回登出码。
- 刷新 token 后旧 access token 过期策略清晰。
- 生产自检能识别 mock C 端登录数据、缺失登录凭证的启用用户和缺失/不合规的小程序合法域名，避免本地测试账号或开发域名混入上线数据。

## 风险点

- 微信登录需要真实 appid/secret，开发环境必须支持 mock。
- 当前 `sys_user` 有 `points` 字段，后续 C 端算力账户应迁移到独立表，避免管理账号污染业务数据。
