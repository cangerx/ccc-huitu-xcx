# 管理端生产构建说明

生产构建读取 `.env.prod`。当前仓库中的 `.env.prod` 使用 `https://api.example.com` 作为占位值，会被 `prebuild` 阻止，避免误发到示例域名。

部署前必须替换：

- `VITE_SERVICE_BASE_URL`: 真实 HTTPS 后端 API 公网域名，不能是 `localhost`、`127.0.0.1`、`10.x`、`172.16-31.x`、`192.168.x` 等本地或内网地址
- `VITE_OTHER_SERVICE_BASE_URL`: 没有第二后端时保持 `` `{}` ``
- `VITE_AUTH_ROUTE_MODE`: 按部署策略使用 `static` 或 `dynamic`

构建前检查：

```sh
pnpm test:prod-env
pnpm prebuild
pnpm check:config-pages
pnpm typecheck
pnpm build
```

本地测试构建仍可使用：

```sh
pnpm build:test
```

上线后确认管理端请求没有打到 `localhost`、`127.0.0.1`、`example.com` 或 mock 域名。
