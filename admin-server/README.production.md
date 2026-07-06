# 后端生产部署说明

本地 `config.yaml` 只用于开发预览，不要提交到仓库。生产部署时在服务器上从 `config.production.example.yaml` 复制一份真实配置：

```sh
cp config.production.example.yaml /etc/ai-xcx/config.yaml
```

部署前必须替换以下值：

- `server.mode`: 使用 `production`、`prod` 或 `release`
- `server.allowed_origins`: 管理端、小程序 H5 的真实 HTTPS 域名，不能使用 `*`
- `mysql.dsn`: 生产 MySQL 独立账号，保留 `charset=utf8mb4&parseTime=True&loc=Local`
- `redis.addr` / `redis.password`: 与 Asynq worker 使用同一套 Redis
- `jwt.secret`: 32 位以上随机字符串，不能使用默认值
- `AI_PROVIDER_SECRET`: 进程环境变量，32 位以上随机字符串，用于 AI 渠道密钥加密
- `storage.*`: 生产建议使用 S3/COS/OSS/R2/MinIO，`endpoint` 和 `public_url` 必须为 HTTPS
- `wechat_miniapp.app_id` / `wechat_miniapp.secret`: 小程序真实参数，`allow_mock_login` 必须为 `false`
- `wechat_miniapp.feedback_reply_template_id`: 开启订阅消息触达时必须填写微信公众平台反馈回复模板 ID
- `payment.*`: 没拿到正式微信/支付宝参数前保持 `enabled: false`


## 数据库迁移

数据库结构已改为 git 跟踪的版本化迁移文件，位置：

```text
migrations/000001_initial_schema.up.sql
migrations/000001_initial_schema.down.sql
```

服务启动前会自动执行未应用的 `*.up.sql`，并在 `schema_migrations` 表记录版本号和 SHA-256 校验和。生产发布时也可以先单独执行迁移：

```sh
./ai-xcx-admin-server -config /etc/ai-xcx/config.yaml -migrate-only
```

规范：

- 新增表/字段/索引时新建递增版本文件，不修改已发布的历史迁移。
- 命名格式：`000002_xxx.up.sql` 和对应 `000002_xxx.down.sql`。
- 业务启动逻辑不再依赖 GORM `AutoMigrate` 作为生产建表来源。
- 已经手工建过表的环境需要先对齐 `migrations/000001_initial_schema.up.sql`，再在变更窗口补录 `schema_migrations` 的初始版本记录；空库直接执行 `-migrate-only` 即可。

生产配置校验：

```sh
export AI_PROVIDER_SECRET="replace-with-32-plus-random-chars"
./ai-xcx-admin-server -config /etc/ai-xcx/config.yaml -check-config
./ai-xcx-admin-server -config /etc/ai-xcx/config.yaml -production-check
```

仓库内可先运行基础门禁；传入真实生产配置后会同时执行配置校验和生产自检：

```sh
./scripts/check-production-readiness.sh
CONFIG_PATH=/etc/ai-xcx/config.yaml ./scripts/check-production-readiness.sh
```

启动后验证：

```sh
curl -fsS https://api.your-domain.com/healthz
curl -fsS https://api.your-domain.com/readyz
```

生产自检为 `warn` 时仍可运行，但上线前至少要处理：默认管理员密码、Mock 登录、对象存储、AI 真实渠道、支付配置。
