---
name: kapoj-release-version
description: 在 kapOJ 准备推送 GitHub、发版或修改平台版本号时使用。平台版本号来自 .env 的 KAPOJ_SITE_VERSION（不是后台站点设置），每次推送前必须更新；后台不提供版本编辑入口。只要用户提到"推送""发版""版本号""bump version""release"等，就应使用本 skill。
---

# kapOJ 发布版本号规则

## 事实（不要再改回去）

- 平台版本号的唯一来源是 **`.env` 的 `KAPOJ_SITE_VERSION`**，默认 `V1.0`。
- 格式固定为 `V主版本.次版本`（例如 `V1.0`、`V1.4`）。后端启动时校验，非法值会拒绝启动。
- 展示位置：顶栏/侧栏、首页状态卡、登录页、页脚都由公开接口 `/api/site` 的 `version` 提供，最终指向这个 env。
- **后台「站点设置」没有、也不应该有修改版本号的入口**（`PUT /api/admin/site/version` 已删除，`SiteVersionPanel` 已删除）。不要再恢复该功能。
- `site_settings.site_version` 数据库列是历史遗留，代码不再读写，保留仅为兼容旧库。

## 推送 GitHub 前必须做

1. 在仓库根目录更新 `.env` 的 `KAPOJ_SITE_VERSION`（同时更新 `.env.example` 的默认值，保持模板一致）。
2. 版本递增规则：功能/修复合并用次版本 +1（`V1.3` → `V1.4`）；破坏性或不兼容的大改动才升主版本。
3. 确认格式：`echo "$KAPOJ_SITE_VERSION" | grep -Eq '^V[0-9]{1,3}\.[0-9]{1,3}$'`。
4. 重启后端让新版本生效（`docker compose -f docker/docker-compose.yml restart server`）。
5. 再执行推送：

```bash
git push origin main
```

## 检查清单

- [ ] `.env` 的 `KAPOJ_SITE_VERSION` 已递增
- [ ] `.env.example` 的默认值同步（新克隆/部署不至于回退旧版本）
- [ ] `grep KAPOJ_SITE_VERSION .env .env.example` 两处一致
- [ ] 后端已重启，`/api/site` 返回新版本
- [ ] 没有在后台或代码里重新引入版本编辑接口

## 相关位置

- 后端读取：`apps/server/internal/config/config.go`（`SiteVersion`、`normalizeSiteVersion`）
- 后端展示：`apps/server/internal/site/service.go`（`NewService(..., version)`）
- 前端展示：`apps/web/src/stores/site.ts` → `site.version`
- 文档：`README.md` 配置索引、`运行手册.md` 配置表、`.env.example`
