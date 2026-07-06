# 02 个人中心与算力账户开发计划

## 当前状态

- 已完成 C 端算力账户：`user_points_account`、`user_points_ledger`。
- 已完成个人中心接口：`GET /api/v1/profile/summary`、`/points`、`/points-ledger`、`PUT /api/v1/profile`。
- 已完成 AI 任务扣费、失败退款、取消退款的事务逻辑，并写入算力流水。
- 已完成 VIP 支付赠送算力、邀请奖励发放算力。
- 小程序个人中心已读取 C 端资料、会员状态、算力余额、作品/收藏/任务统计。
- 管理端用户详情页已提供算力账户、最近流水和后台手工加减算力入口，手工调整写入 `manual_adjust` 流水。
- 管理端已提供全局算力流水检索、CSV 导出和异常账户摘要，支持按用户、业务类型、业务 ID、方向、关键词筛选，并展示负余额、冻结余额、大额变动和余额/最新流水不一致数量。
- 管理端已提供余额/最新流水不一致明细、处理建议和按用户校准入口；校准会写入 `account_reconcile` 流水，避免静默改余额。
- 已完成生产自检算力账户异常检查：负余额、冻结余额、账户余额与最新流水不一致、大额变动会提示，生产环境存在负余额或余额/流水不一致时作为阻断项。
- `sys_user.points` 只保留为管理端兼容字段，不再作为 C 端主账户。

## 剩余项

- 生产迁移时仍需人工复核历史用户算力数据来源，确保旧 `sys_user.points` 与新 C 端账户口径不混用；生产自检会辅助发现明显异常。
- 已有后台用户详情内手工算力调整和用户算力流水 CSV 导出。
- 还缺少批量对账任务、负余额/大额变动处理工单和更细的自动修复策略。

## 目标

让个人中心展示 C 端用户资料、会员状态、算力余额、最近任务、空间统计，并为 AI 任务扣费提供统一账户。

## 功能范围

- 用户资料。
- 算力余额。
- 算力流水。
- 会员状态摘要。
- 最近任务摘要。
- 个人中心菜单状态。

## 数据模型

新增表：`user_points_account`

- `id`
- `user_id`
- `balance`
- `frozen`
- `created_at`
- `updated_at`

新增表：`user_points_ledger`

- `id`
- `user_id`
- `biz_type`
- `biz_id`
- `change_amount`
- `balance_after`
- `remark`
- `created_at`

## API 设计

- `GET /api/v1/profile/summary`
- `GET /api/v1/profile/points`
- `GET /api/v1/profile/points-ledger`
- `PUT /api/v1/profile`

返回摘要建议：

```json
{
  "user": {},
  "points": { "balance": 0 },
  "membership": { "level": "free", "expireAt": null },
  "stats": { "works": 0, "favorites": 0, "tasks": 0 }
}
```

## 开发步骤

1. 新增 points account 和 ledger service。
2. 把 AI 任务扣费从 `sys_user.points` 切到 `user_points_account.balance`。
3. 所有扣减、充值、退款都写 `user_points_ledger`。
4. 个人中心接口聚合用户、会员、算力、作品统计。
5. 小程序 `profile.vue` 接入真实数据。
6. 管理后台用户详情增加算力流水入口。
7. 管理后台用户详情增加手工加减算力入口。
8. 管理后台新增全局算力流水检索、导出和异常账户摘要。

## 验收标准

- 用户资料和算力余额能在个人中心展示。
- AI 任务扣费和失败退款都有流水。
- 并发提交任务不会超扣。
- 管理端能查询用户算力流水。
- 管理端能按用户、业务类型、方向和关键词查询全局算力流水，并可导出 CSV。
- 管理端能查看负余额、冻结余额、大额变动和余额/最新流水不一致等异常摘要。
- 管理端能查看余额/最新流水不一致明细，并按用户执行余额校准，校准动作必须留下 `account_reconcile` 流水。
- 管理端能按权限手工增加/扣减用户算力，并生成 `manual_adjust` 流水。
- 生产自检能提示算力账户异常，生产环境存在负余额或账户余额/最新流水不一致时会作为阻断项。

## 风险点

- 算力余额必须事务内原子扣减。
- 退款必须幂等，不能重复退。
