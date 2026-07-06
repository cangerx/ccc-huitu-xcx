# 小程序/H5 生产构建说明

生产环境不要提交 `.env.production`。先复制模板并替换真实后端域名：

```sh
cp .env.production.example .env.production
```

必须确认：

- `VITE_API_BASE_URL` 是真实 HTTPS 后端 API 域名
- `VITE_API_BASE_URL` 必须是公网域名，不能是 `localhost`、`127.0.0.1`、`10.x`、`172.16-31.x`、`192.168.x` 等本地或内网地址
- `VITE_ALLOW_MOCK_LOGIN=false`
- `VITE_ALLOW_MOCK_PAY=false`
- 微信小程序后台已配置 request/upload/download 合法域名

构建前检查：

```sh
npm run test:prod-env
npm run prebuild
npm run type-check
npm run check:prototype
```

微信小程序构建：

```sh
npm run build:mp-weixin
npm run check:mp-weixin
```

`check:mp-weixin` 会复核构建页面集合、禁用原生 `tabBar`，并扫描微信小程序产物，避免本地地址、示例域名、本地预览登录占位和 Mock 支付接口混入发布包。

H5 构建：

```sh
npm run build:h5
```

如果 `prebuild` 失败，说明仍在使用本地地址、示例域名或 Mock 开关。
