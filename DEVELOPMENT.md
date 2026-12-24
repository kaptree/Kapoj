# kapOJ 开发文档

> 本文档基于 `plan.md` 细化，是 kapOJ（Kap Online Judge）平台的详细开发规格说明书。
> 目标：**打造出最有趣味的 Online Judge 平台**。
> 文档包含完整的架构设计、数据库设计、模块需求，并为每个模块提供了可直接交给 Codex 的**开发提示词（Prompt）**。
> 开发进度以 [`docs/任务清单.md`](docs/任务清单.md) 为准，每次变更记录见 [`docs/开发日志.md`](docs/开发日志.md)，前端 UI 迁移见 [`docs/primevue-migration.md`](docs/primevue-migration.md)。当前进度：**M0–M9 全部里程碑已完成**；跨里程碑的细粒度 RBAC、账号安全、游客可见性、AI 密钥轮换、评测检索、Agent 曲线、侧边栏三态、系统状态、系统内置 200 项成就与成就卡片视觉升级均已交付。


> **历史参考**：本文档第 5–8 章的 Codex 提示词为早期草案，仍保留 Element Plus、Monaco、ECharts 等当时技术方案；当前实现已使用 PrimeVue 4、CodeMirror 6，并以原生 SVG/CSS 绘制统计曲线。当前技术栈以第 2 节和 `apps/web/package.json` 为准。

---

## 目录

1. [项目概述](#1-项目概述)
2. [技术栈与总体架构](#2-技术栈与总体架构)
3. [数据库总体设计](#3-数据库总体设计)
4. [基础功能模块](#4-基础功能模块)
   - 4.1 用户与认证
   - 4.2 代码测评沙盒
   - 4.3 题库与题目模块
   - 4.4 比赛模块
   - 4.5 学习路线模块
   - 4.6 测评记录模块
   - 4.7 平台管理后台与 RBAC
   - 4.8 社交互动模块
5. [核心趣味功能模块](#5-核心趣味功能模块)
   - 5.1 成就模块
   - 5.2 任务模块
   - 5.3 徽章模块
   - 5.4 称号模块
   - 5.5 排行榜模块
   - 5.6 证书认证模块
6. [AI 辅助功能模块](#6-ai-辅助功能模块)
7. [题目导入功能](#7-题目导入功能)
8. [Codex 开发提示词汇总](#8-codex-开发提示词汇总)
9. [开发里程碑建议](#9-开发里程碑建议)
10. [附录：非功能性需求](#附录非功能性需求)

---

## 1. 项目概述

### 1.1 项目定位

kapOJ 是一个融合 **竞技评测 + 游戏化成长体系 + AI 辅助** 的新一代 Online Judge 平台。与传统的 OJ 不同，kapOJ 在保证严谨评测能力的基础上，通过成就、任务、徽章、称号、排行榜等机制，让刷题过程更有趣味性和持续性。

### 1.2 核心目标

1. 提供稳定、安全、多语言的代码在线评测能力。
2. 构建完整的题库与比赛系统，支持主流赛制。
3. 通过游戏化机制（成就/任务/徽章/称号/金币）提升用户粘性。
4. 引入 AI 能力，降低刷题与出题门槛。
5. 支持证书认证，为竞赛选手提供可信的能力背书。

### 1.3 用户角色

| 角色       | 权限说明                                                       |
| ---------- | -------------------------------------------------------------- |
| 游客       | 浏览题目、比赛、排行榜、学习路线；不可提交                     |
| 注册用户   | 提交代码、参与比赛、完成任务、获取成就、购买装扮、使用 AI 辅助 |
| 题目管理员 | 管理题库、测试数据、学习路线                                   |
| 比赛管理员 | 创建/管理比赛、发布公告                                        |
| 超级管理员 | 全部权限，含任务/徽章/称号/证书管理、用户管理                     |

> **RBAC 实现说明（2026-11-06）**：上述固定角色已升级为「多角色 + 全局权限」模型。`users.role` 与 JWT 中的 `role` 是 legacy 兼容字段，**自 RBAC-C 起不再参与任何管理授权，仅用于展示/兼容**；管理授权只认 `user_roles` 关联的角色与 `role_permissions`。内置角色、权限目录与映射见 4.7。角色/用户角色/审计/统计管理 API（RBAC-B）、内容管理接口迁移（RBAC-C）与管理后台 UI（RBAC-D）均已完成。

---

## 2. 技术栈与总体架构

### 2.1 推荐技术栈

| 层次     | 技术选型                                                   | 说明                                                                             |
| -------- | ---------------------------------------------------------- | -------------------------------------------------------------------------------- |
| 前端     | Vue 3 + TypeScript + Vite + Pinia + PrimeVue 4 | SPA，响应式；统计曲线使用原生 SVG/CSS，无图表库；旧 UI 组件库已迁移 |
| 编辑器   | md-editor-v3（题面 Markdown）、CodeMirror 6（代码）        | CodeMirror 替代 Monaco：包体更小、异步加载，支持五种提交语言；题面继续使用 md-editor-v3 |
| 后端     | Go 1.26 + Gin + GORM                                        | 高性能、高并发、编译为单一二进制部署（以 `apps/server/go.mod` 为准）              |
| 数据库   | PostgreSQL 17                                              | 主存储                                                                           |
| 缓存     | Redis                                                      | 会话、排行榜、限流、任务队列                                                     |
| 消息队列 | Asynq（基于 Redis）                                        | 评测任务异步调度                                                                 |
| 评测沙盒 | 独立评测服务 + Docker 容器隔离                             | 多语言编译运行，资源限制                                                         |
| 对象存储 | MinIO / 本地文件系统                                       | 题目数据、徽章图片、证书、用户头像                                                         |
| AI 对接  | OpenAI 兼容 API + Anthropic 协议                           | DeepSeek / OpenAI / Qwen / GLM 与用户自定义模型统一接入                           |
| 部署     | Docker Compose                                             | 前后端、评测服务容器化；当前仓库未提供 K8s 清单                                   |

**实现差异（M0）**：`apps/server/go.mod` 要求 Go 1.26，因为最新版 go-redis 与 golang.org/x/* 依赖需要它；仍符合「Go 1.22+」。前端 TypeScript 固定为 5.9，因为 TypeScript 7 不再提供 vue-tsc 与 openapi-typescript 依赖的编译器 API。

**前端 UI 栈（2026-11-08，迁移已完成）**：默认 UI 组件库已切换为 PrimeVue `4.5.5`（`@primeuix/themes 1.2.5`、`primeicons 7.0.0`），并落地暗色优先的科技风 tokens、`AppPageHeader` / `AppSurface` / `AppFormField` / `AppPaginator` 等共享组件（2026-12-24 起全站分页统一使用 `AppPaginator`，展示当前/总页数、总条数、首末页与跳页输入）、框架无关的 `validation.ts` 与局部中文 PrimeVue locale。用户偏好（主题、默认编程语言、按语言代码模板）由 `stores/preferences.ts` 与 `/settings/preferences` 页面管理，并通过 `/api/users/me/preferences` 账号同步；右上角用户菜单提供「偏好设置」入口。现有 UI 任务 UI-00～UI-20 已全部完成迁移，M4-C 新增的排行榜页、`RatingLevelName`、`RatingHistoryCard` 与签到卡片直接使用 PrimeVue 4（UI-30）；旧 UI 组件库依赖、`main.ts` 引导与过渡样式已彻底移除，legacy allowlist 清空。详细 backlog、设计决策与逐项验证见 [`docs/primevue-migration.md`](docs/primevue-migration.md)。下文历史提示词中的旧 UI 方案为初始草案，当前实现以本段与迁移文档为准。

### 2.2 系统架构图

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│  Web 前端     │────▶│  API 网关     │────▶│  业务后端     │
│  (Vue3)      │     │  (Go/Gin)    │     │  (Go/Gin)    │
└──────────────┘     └──────────────┘     └──────┬───────┘
                                                 │
                    ┌────────────────────────────┼────────────────────────────┐
                    │                            │                            │
              ┌─────▼─────┐              ┌───────▼───────┐            ┌───────▼───────┐
              │ PostgreSQL │              │     Redis      │            │  MinIO/存储    │
              └───────────┘              └───────┬───────┘            └───────────────┘
                                                 │
                                          ┌──────▼──────┐
                                          │ 评测服务      │
                                          │ (Asynq 消费者)│
                                          └──────┬──────┘
                                                 │ Docker 沙盒
                                        ┌────────▼────────┐
                                        │ 编译运行容器      │
                                        │ C/C++/Py/Java/Go │
                                        └─────────────────┘
```

图中的 API 网关是逻辑层：初期由 `apps/server` 中的 Gin 中间件（鉴权、限流、日志、统一错误处理）承担，不单独部署。

### 2.3 仓库结构（Monorepo）

```
kapoj/
├── apps/
│   ├── web/            # Vue3 前端
│   ├── server/         # Go 后端（Gin + GORM）
│   └── judge/          # 评测服务（Go，独立进程，消费 Asynq 队列）
├── packages/
│   └── api/            # OpenAPI 规范，供前端生成 TypeScript 类型
├── docker/             # Dockerfile、docker-compose
└── docs/               # 文档
```

**当前状态（M4-3）**：已建立 `apps/web`、`apps/server`、`apps/judge`、`packages/api`、`docker`、`docs`。后端按领域分包，位于 `apps/server/internal/`：`config`、`httpx`（统一响应与错误码）、`health`、`db`、`dbtypes`（jsonb 列表类型）、`storage`（文件存储抽象与本地实现）、`user`（模型、仓储、校验、资料服务）、`auth`（令牌与认证服务）、`middleware`、`userapi`（用户 HTTP 接口）、`problem`（题目模型、仓储、校验、服务）、`problemapi`（题目 HTTP 接口）、`submission`（提交模型、仓储、服务、限流）、`submissionapi`（提交 HTTP 接口）、`submissionevents`（Redis→SSE）、`gamification`（金币、成就、任务、徽章、称号与公开身份）、`gamificationapi`（游戏化 HTTP 接口）、`gamequeue`（游戏事件契约与 worker）、`judgequeue`（Asynq 队列契约）、`rating`（Rating 模型、等级、Elo 结算、扫描器、榜单与历史）、`ratingapi`（Rating HTTP 接口）、`activity`（活跃度、签到金币、共享积分与活跃度/共享榜）、`activityapi`（活跃度/共享榜与签到 HTTP 接口）、`social`（关注、通知、点赞服务）、`socialapi`（关注/通知 HTTP 接口）、`router`。`apps/judge` 是独立 Go 模块与进程，包含 `config`、`db`、`model`、`queue`、`events`、`gamequeue`、`reconcile`、`storage`、`verdict`、`sandbox`、`pipeline`、`worker`。本地开发时，docker compose 中的 PostgreSQL 映射到宿主机 5433 端口，Redis 映射到 6380 端口，启动方式见 `README.md`。

---

### 2.4 通用约定

- **主键**：统一使用 bigint 自增主键，接口中的 ID 与数据库保持一致。
- **时间**：数据库使用 `timestamptz`（UTC 存储），接口返回 RFC 3339 格式。时间戳字段统一为 `created_at` / `updated_at`。
- **响应格式**：`{ "code": 0, "message": "ok", "data": ... }`；出错时 `code` 非 0，并返回错误码。
- **分页**：请求参数为 `page`、`page_size`，返回 `total` 与 `items`。
- **金币一致性**：金币余额变动必须与 `coin_transactions` 写入在同一数据库事务中完成。
- **幂等**：事件驱动的奖励（成就、任务、Rating 结算）可能被重复执行，必须依靠唯一约束保证结果只生效一次。
- **删除策略**：已有提交记录的题目、比赛不做物理删除，改为下线（`is_public=false`）或归档。
- **接口前缀**：业务接口统一挂在 `/api` 下（如 `/api/auth/login`），`/health` 不加前缀。本文档各模块「关键接口」表中的路径省略了 `/api`。
- **字段命名**：接口 JSON 字段使用 camelCase（如 `avatarUrl`、`createdAt`），数据库列使用 snake_case。
- **请求体大小**：JSON 请求默认上限 1 MiB；题目创建/更新与内联测试点因为题面、样例可能较大，放宽到 6 MiB；checker/附件/题面图片等 `uploads` 组上限 40 MiB（checker 256 KiB、附件 20 MiB、题面图片 5 MiB）；单个测试点上传与批量上传使用 `imports` 组，路由组外层硬上限 2 GiB + 16 MiB。Hydro/kapOJ 题包导入虽也挂在 `imports` 组，但 handler 会在解析 multipart 前按当前题包设置限制请求体为 **题包设置 + 16 MiB**（默认 200 MiB + 16 MiB ≈ 216 MiB；设置 2 GiB 时才到 2 GiB + 16 MiB）。测试点单文件默认 16 MiB、批量/单题总量默认 200 MiB，可在“评测设置”调整（见 §4.2）；题包 zip/解压上限单独见 §7。

**错误码**（M0 已实现，见 `apps/server/internal/httpx/errors.go`；新模块在此表追加）：

| code  | HTTP | 含义                         |
| ----- | ---- | ---------------------------- |
| 0     | 200  | 成功（创建类接口返回 201）   |
| 40000 | 400  | 请求体格式错误               |
| 40001 | 400  | 参数校验失败（message 说明） |
| 40003 | 400  | 邮箱验证/重置链接无效或已过期 |
| 40100 | 401  | 未登录或令牌无效             |
| 40101 | 401  | 账号或密码错误               |
| 40300 | 403  | 权限不足                     |
| 40301 | 403  | 账号已封禁                   |
| 40303 | 403  | 邮箱尚未验证                 |
| 40400 | 404  | 资源不存在                   |
| 40901 | 409  | 用户名已被占用               |
| 40902 | 409  | 邮箱已被注册                 |
| 40903 | 409  | 题目标识已存在               |
| 41300 | 413  | 请求体过大                   |
| 42901 | 429  | 登录失败次数过多             |
| 42902 | 429  | 提交过于频繁                 |
| 42904 | 429  | 修改密码尝试次数过多         |
| 42905 | 429  | 邮件请求过于频繁             |
| 42907 | 429  | 在线运行过于频繁/并发超限    |
| 42908 | 429  | 在线运行排队已满             |
| 50000 | 500  | 服务器内部错误               |
| 50201 | 502  | 邮件发送失败                 |
| 50300 | 503  | 依赖服务不可用               |
| 50301 | 503  | 邮件服务未配置或未就绪       |

### 2.5 统一配置与部署

- 仓库根目录 `.env` 是唯一启动/部署配置源，模板为 `.env.example`；`.env` git-ignored、权限 0600，包含 PostgreSQL/Redis/MinIO、Server、Judge、备份、JWT、AI/邮件加密密钥与组件默认账号。
- Docker Compose 自动读取 `.env`；Server/Judge 通过 `env_file: ../.env` 读取同一文件。非 Compose 运行时设置 `KAPOJ_CONFIG_FILE=/path/to/.env`，非空环境变量优先于文件值。
- 数据库连接串为空时由 `POSTGRES_*` + `KAPOJ_DB_HOST/PORT` 构造，`KAPOJ_DATABASE_URL` 可显式覆盖；MinIO 访问密钥为空时回退 `MINIO_ROOT_USER`/`MINIO_ROOT_PASSWORD`。
- `KAPOJ_AI_ENCRYPTION_KEY`/`KAPOJ_MAIL_ENCRYPTION_KEY` 在 `.env` 中配置；旧 `KAPOJ_AI_KEY_FILE`/`KAPOJ_MAIL_KEY_FILE` 仅作为直接运行时的兼容回退（Compose 不再挂载密钥目录）。
- 后台可编辑的站点品牌、SMTP 服务器、AI Provider 等仍保存在数据库，不属于 `.env`。
- 在线运行使用独立冷却配置 `KAPOJ_CODE_RUN_COOLDOWN`（默认 2s，Server）与独立 Judge 并发 `KAPOJ_JUDGE_CODE_RUN_CONCURRENCY`（默认 1，范围 1–4）；它们不影响正式提交冷却与 `KAPOJ_JUDGE_CONCURRENCY`。
- **数据库迁移**：生产使用 `apps/server/migrations/` 的 golang-migrate 版本化 SQL（`schema_migrations` 版本表，SQL 通过 `go:embed` 嵌入 server 二进制）。启动顺序为 migrate up → 数据回填 → RBAC/AI/证书 Seed；迁移失败非 0 退出。旧库无 `schema_migrations` 但四张核心表齐全时自动 stamp baseline 1，部分核心表则拒绝启动。
- **开发 AutoMigrate**：生产默认关闭 GORM AutoMigrate；仅开发可设置 `KAPOJ_DEV_AUTOMIGRATE=1`。AutoMigrate 与版本化迁移不可同时作为新表/新列来源，新增生产 DDL 必须写入 migrations。
- 修改 `.env` 中的 AI 加密密钥会使既有 `user_ai_configs`/`user_ai_models`/`ai_platform_models` 密文无法解密；必须先备份并按维护流程处理（后台自动重加密仅在兼容密钥文件模式可用）。修改邮件加密密钥后需在后台重新填写 SMTP 密码。

---

## 3. 数据库总体设计

> 以下为关键表设计（字段示例，具体以代码实现为准）。字段名与枚举值以本文档为准；代码实现偏离时须在本文档中注明「实现差异」。

### 3.1 用户与认证

```sql
users (
  id, username, nickname, email, password_hash, avatar_url,
  avatar_key,      -- 上传头像的 storage key（avatars/<userID>/<random>）；空表示无上传
  avatar_content_type, -- 上传头像的 MIME（仅服务端使用，不返回给客户端）
  role,            -- legacy 兼容字段：user / problem_admin / contest_admin / super_admin；自 RBAC-C 起仅用于展示，不再参与管理授权
  rating,          -- 当前比赛 Rating（由 rating_history 结算得出，此处为缓存）
  coins,           -- 金币余额，不允许为负（CHECK coins >= 0）
  bio, status,     -- active / banned
  created_at, updated_at
)
-- 唯一约束：username、email

-- 实现差异（M0）：username 与 email 统一存小写，因此唯一性不区分大小写；
-- 唯一索引名为 uniq_users_username、uniq_users_email，CHECK 约束名为 chk_users_coins_non_negative；
-- 新用户 rating 默认 1500。
-- 实现差异（M5-8）：users 增加 avatar_key（storage 键，仅内部上传）与 avatar_content_type（MIME）；
-- avatarUploaded 为计算字段（avatar_key != ''），不单独存列；avatar_url 仍是所有展示位置读取的有效 URL
-- （外链或内部接口 /api/users/<id>/avatar?v=<unix>）。
-- 实现差异（M4-A）：rating_history 已由版本化迁移创建，唯一索引名为 uniq_rating_history_user_contest，
-- 使用部分唯一索引 (user_id, contest_id) WHERE contest_id IS NOT NULL；contest_id 可空，kind 本阶段只写 contest。
-- 实现差异（M4-4）：rating_history 增加 period_key（默认 ''，比赛结算恒为空串），新增部分唯一索引
-- uniq_rating_history_user_period：(user_id, kind, period_key) WHERE period_key <> ''；
-- kind 扩展为 contest / decay / season_reset，衰减与重置行 contest_id=NULL、rank=0、period_key 非空。

-- 2026-12-24 新增：用户账号同步偏好
user_preferences (
  user_id PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  theme,             -- dark / light，默认 dark
  default_language,  -- c / cpp / python3 / java / go，默认 cpp
  code_templates,    -- jsonb 对象：语言 -> 模板字符串（仅保存与默认模板不同的项）
  created_at, updated_at
)
-- 单个模板 UTF-8 字节 ≤ 16 KiB，总大小 ≤ 64 KiB；空模板不保存，读取时回退前端内置默认模板。

rating_history (
  id, user_id, contest_id NULL, kind, rank, rating_before, rating_after, period_key, created_at
)
-- 唯一约束：(user_id, contest_id) WHERE contest_id IS NOT NULL，保证同一场比赛的 Rating 只结算一次；
--           (user_id, kind, period_key) WHERE period_key <> ''，保证同一用户同一 kind+period 只写一行；
-- kind：contest（比赛结算，period_key=''）/ decay（月度衰减，period_key=YYYY-MM）/ season_reset（赛季重置，period_key=赛季开始日）

-- M4-4 新增：Rating 衰减/赛季设置单例与幂等运行标记
rating_settings (
  id,                -- 固定 1，单例
  decay_enabled, decay_threshold, decay_inactive_days, decay_percent, decay_max,
  season_enabled, season_months, season_reset_percent, season_anchor,
  updated_by, updated_at
)
-- 默认值见 5.5；首次读取时若不存在则按默认值创建（ON CONFLICT DO NOTHING），
-- 并把该锚点下「上一赛季」运行键预标记为已跳过，避免首次部署立即触发历史赛季重置。

rating_runs (
  key         text primary key,   -- decay:YYYY-MM / season:YYYY-MM-DD（赛季开始日）
  kind        text not null,      -- decay / season_reset
  processed_at timestamptz null,  -- 空表示已认领未完成，可被下次扫描重试
  created_at  timestamptz not null
)
-- key 唯一保证幂等；与 rating_history 的部分唯一索引配合，重复 tick/多实例不重复扣分/重置。

-- RBAC-A 新增（2026-11-06）
roles (
  id, code, name, description, is_system, created_at, updated_at
)
-- code 唯一；内置角色 is_system=true，code/name 不可改

permissions (
  id, code, name, group_name, description, sort_order, created_at
)
-- code 唯一；权限码稳定不可改名

role_permissions (
  id, role_id, permission_id
)
-- 唯一约束：(role_id, permission_id)

user_roles (
  id, user_id, role_id, assigned_by NULL, assigned_at
)
-- 唯一约束：(user_id, role_id)；assigned_by 为空表示由 Seed 迁移

admin_audit_logs (
  id, actor_id, action, target_type, target_id NULL, summary, ip, user_agent, created_at
)
-- actor/action/created_at 建索引；审计写入由 RBAC-B（敏感操作）与 RBAC-C（内容管理）实现

rbac_meta (
  key, value
)
-- key 为主键；Seed 写入 key=seed_version、value=1

-- 实现差异（RBAC-A）：
-- users.role 继续保留，是 legacy 兼容字段：自 RBAC-C 起不再参与任何管理授权，仅用于展示；
-- RBAC 权限判断只认 user_roles/role_permissions；
-- 权限来源为 users → user_roles → roles → role_permissions → permissions 的并集；
-- 唯一索引为 uniq_roles_code、uniq_permissions_code、uniq_role_permissions、uniq_user_roles；
-- 首次 Seed 的判定标记为 rbac_meta.seed_version，详细语义见 4.7。
```

### 3.2 题库与题目

```sql
problems (
  id, title, slug, statement_md,        -- 题目描述 Markdown
  input_format_md, output_format_md,    -- 输入输出格式
  samples_json,                          -- 结构化样例（用于展示与导入校验），须与 statement_md 中的样例一致
  hint_md, solution_md, solution_code,   -- 提示/官方题解说明/官方题解代码
  solution_price_coins,                  -- 官方题解解锁价格（金币）；0 表示免费，范围 0..1,000,000
  type,                                  -- traditional / special / interactive
  tags_json, difficulty,
  time_limit_ms, memory_limit_mb,
  checker_path,                          -- special 题的 checker 文件路径（MinIO），其他类型为空
  is_public, source, submit_count, accept_count,
  created_by, created_at, updated_at
)

problem_testcases (
  id, problem_id, input_file, output_file, score, is_sample, sort_order
)
-- 唯一约束：(problem_id, sort_order)

-- Phase B（2026-11-14）：公开附件与题面图片；测试数据仍只存 problem_testcases
problem_attachments (
  id, problem_id, kind,           -- attachment / statement_image
  filename, storage_key, content_type, size,
  created_by, created_at
)
-- 索引：(problem_id, kind)；storage_key 不返回前端

-- 题目资源区新增（2026-11-07，官方题解与解题思路论坛）
problem_solution_unlocks (
  id, user_id, problem_id, price_paid, created_at
)
-- 唯一约束：(user_id, problem_id)；解锁永久有效，创建者改价不影响已解锁用户

problem_solution_posts (
  id, problem_id, user_id, title, content_md,
  created_at, updated_at, deleted_at
)
-- deleted_at 软删除；列表/详情过滤已删除

problem_solution_replies (
  id, post_id, user_id, content_md,
  created_at, updated_at, deleted_at
)
-- deleted_at 软删除；帖子删除后其回复整体不可见

-- 实现差异（M1-A）：
-- 存储：M1 使用本地文件系统（KAPOJ_STORAGE_DIR，默认 data），通过 storage.Storage 接口抽象，MinIO 实现推迟到 M3/M5；
--   checker_path 与测试点的 input_file / output_file 均为存储键（测试点如 problems/<id>/testcases/<hex>.in，
--   checker 如 problems/<id>/checkers/<hex>.cpp），不返回给前端；重新上传 checker 会写新键并在成功后删除旧文件。
-- problem_testcases 增加 input_size、output_size（字节数，供管理页展示）；
-- 唯一索引名为 uniq_testcases_problem_order，problems.slug 唯一索引名为 uniq_problems_slug，
-- tags_json 建 GIN 索引 idx_problems_tags，外键名为 fk_problems_testcases（ON DELETE CASCADE）。
-- samples_json、tags_json 为 jsonb，空值存 []（不是 NULL）。
```

### 3.3 提交与评测

```sql
submissions (
  id, user_id, problem_id, contest_id,   -- contest_id 可空（练习）
  language, code, status,                -- 取值见下方「判题状态」
  time_used_ms,                           -- 墙钟耗时，用于展示/诊断
  cpu_time_ms,                            -- CPU 时间，TLE 判定口径
  memory_used_kb,
  score, error_message, judge_result_json,
  created_at, judged_at
)
-- 索引：(problem_id, status)、(user_id, created_at)、(contest_id, user_id)

-- 实现差异（M1-B）：
-- contest_id 暂不设外键，M2 建 contests 表后补；
-- 索引名为 idx_submissions_problem_status、idx_submissions_user_created、idx_submissions_contest_user；
-- judge_result_json 为 jsonb 数组，元素形如
--   {"testcaseId":1,"status":"accepted","timeMs":12,"cpuMs":9,"memoryKb":345,"message":"..."}；
-- submit_count 在创建提交的同一事务中 +1；accept_count 只在 judging -> accepted 时 +1，
--   且 Finish 带 status='judging' 条件，重复任务不会重复计数；
-- 提交代码上限 64 KiB；创建提交按用户限流（默认冷却 3 秒）。
-- 实现差异（CPU 计时）：cpu_time_ms 由版本化迁移 0002_add_submission_cpu_time_ms
--   添加（bigint default 0），历史提交为 0；新提交由 judge 写入；
--   TLE 以 CPU 时间为准，time_used_ms 保留墙钟用于展示与诊断。
-- Agent 扩展（2026-11-18）：agent_id / agent_attempt_id 可空，agent_settled 默认 false；
--   非空 agent_id 表示 Agent 提交，人类列表/统计/题目计数/难度重算一律排除，详见 §3.11、§6.10。
-- 实现差异（M2-B）：
-- contest_id 为空/0 表示练习，>0 表示比赛提交；创建时校验比赛进行中、已报名、题目属于比赛；
-- 比赛进行中，非本人/非管理员查询他人比赛提交时不返回代码、错误信息、测试点详情、耗时、CPU 时间、内存、得分；
-- 比赛结束后恢复完整详情；OI 赛时非管理员榜单只返回本人行；
-- 比赛已有提交时禁止删除；比赛开始后禁止整体替换题目列表。
```

**判题状态**（全平台统一，`submissions.status` 的取值）：

| 状态值                | 含义                               |
| --------------------- | ---------------------------------- |
| pending               | 已入队，等待评测                   |
| judging               | 评测中                             |
| accepted              | 通过（AC）                         |
| wrong_answer          | 答案错误（WA）                     |
| time_limit_exceeded   | 超时（TLE）                        |
| memory_limit_exceeded | 超内存（MLE）                      |
| runtime_error         | 运行时错误（RE）                   |
| compile_error         | 编译错误（CE）                     |
| system_error          | 评测系统内部错误（SE），可重新评测 |

```sql
-- 在线代码运行（2026-12-20，迁移 0013_code_runs）：
code_runs (
  id, user_id, problem_id, contest_id,       -- contest_id 可空（练习运行）
  language, mode,                            -- mode: custom | sample
  source_code, stdin, expected_output,       -- 用户输入与可选自定义预期输出，单独保存供 Judge 读取
  status,                                    -- 与 submissions 相同的判题状态枚举
  result jsonb,                              -- custom: {output,stderr,message,outputTruncated,cases:[]}
                                             -- sample: {cases:[{index,status,timeMs,cpuMs,memoryKb,
                                             --   message,input,expectedOutput,output,stderr,outputTruncated}]}
  error_message, time_used_ms, cpu_time_ms, memory_used_kb,
  created_at, completed_at
)
-- 索引：idx_code_runs_user_created(user_id, created_at DESC)、
--       idx_code_runs_problem_created(problem_id, created_at DESC)、
--       idx_code_runs_status_created(status, created_at)
-- 在线运行独立于 submissions：不写 submissions、不增加 submit_count/accept_count、
-- 不触发成就/金币/Rating/比赛排名，也不读取隐藏测试点文件。
-- 每日定时任务 code_run.cleanup（30 4 * * * Asia/Shanghai）将超时 pending/judging
-- 置为 system_error，并删除超过 7 天的终态记录；创建新运行前也会清理当前用户超时记录。
-- 当前阶段仅支持 traditional 题型；special/interactive 通过 RunSupport 扩展位预留，
-- 尚未实现 checker 与交互运行协议。
```

```sql
-- 评测与测试数据大小设置（2026-11-21）：
judge_settings (
  id,                                      -- 单例，固定为 1
  output_floor_bytes,                      -- judge 批量输出下限
  output_slack_bytes,                      -- 期望输出之外的余量
  max_output_bytes,                        -- judge 批量输出上限，同时是标准答案读取上限
  max_input_file_bytes,                    -- 后续单个输入文件上限
  max_output_file_bytes,                   -- 后续单个输出文件上限
  max_batch_total_bytes,                   -- 后续批量上传总量上限
  max_problem_total_bytes,                 -- 后续单题导入测试数据总量上限
  updated_by, updated_at
)
-- 默认值 1/1/16/16/16/200/200 MiB，与改造前硬编码完全一致；
-- server 与 judge 读取同一行，修改后下一次提交/上传生效，无需重启；
-- 迁移 0006 建表并插入默认行；行缺失时 server 懒创建，judge 回退默认值。
```

### 3.4 比赛

```sql
contests (
  id, title, description_md, start_time, end_time,
  mode,                -- icpc / ioi / oi
  is_rated, is_public, password_hash,
  register_type,                         -- open / password / invite
  rating_settled_at,                     -- Rating 结算完成时间，可空
  created_by, created_at, updated_at
)
contest_problems (
  id, contest_id, problem_id, display_id, sort_order, score
)
-- 唯一约束：(contest_id, problem_id)、(contest_id, display_id)
contest_participants (
  id, contest_id, user_id, register_time, extra_info_json
)
-- 唯一约束：(contest_id, user_id)
-- 实现差异（M2-A）：
-- contests 增加 invite_code_hash（邀请码报名）；password_hash / invite_code_hash 只存 bcrypt；
-- contest_problems 唯一约束为 uniq_contest_problems_problem、uniq_contest_problems_display；
-- contest_participants 唯一约束为 uniq_contest_participants_user，extra_info_json 存 []；
-- 比赛无提交时删除级联删除题目关联、报名与公告；已有提交时禁止物理删除（M2-B）。
-- 实现差异（M4-A）：contests 增加 rating_settled_at（timestamptz NULL），结算成功后写入；
-- 比赛开始后 is_rated 冻结；克隆比赛会清空 rating_settled_at，使克隆场次重新具备结算资格。
announcements (
  id, contest_id, title, content_md, created_by, created_at
)
```

### 3.5 游戏化模块

```sql
-- 成就：定义由代码目录提供，不在数据库存储
user_achievements ( id, user_id, achievement_code, unlocked_at )
-- 唯一约束：(user_id, achievement_code)，保证奖励只发放一次
achievement_backfill_state ( id=1, last_user_id, completed_at, updated_at )
-- 一次性历史回填断点，按用户 id 分批推进

-- 任务
tasks (
  id, title, description_md, problem_ids_json, reward_coins,
  start_time, end_time, is_active, created_by
)
user_task_records ( id, user_id, task_id, status, claimed_at, completed_at )
-- status: claimed / completed；唯一约束：(user_id, task_id)

-- 徽章
badges (
  id, name, description, image_url, price_coins, category,
  is_limited, stock, sort_order, is_active
)
user_badges ( id, user_id, badge_id, is_equipped, purchased_at )
-- 唯一约束：(user_id, badge_id)；装备数量上限见 5.3

-- 称号
titles (
  id, name, color, unlock_condition_type, unlock_condition_json,
  price_coins, is_active
)
user_titles ( id, user_id, title_id, is_equipped, unlocked_at, purchased_at )
-- 唯一约束：(user_id, title_id)；同一用户同时仅 1 个称号可装备（见 5.4）

-- 金币流水
coin_transactions (
  id, user_id, amount, type,        -- earn/spend/admin_adjust
  reason, ref_type, ref_id, created_at
)
-- 唯一约束：(user_id, reason, ref_type, ref_id)，防止同一奖励被重复结算
```

**实现状态（M3 已完成；2026-11-30 改为系统内置 200 项）**：金币、事件、成就、任务、徽章、称号与公开身份后端已实现，成就/任务/徽章/称号前端页面、游戏化管理后台与真实浏览器验收也已完成。

- 已建表：`coin_transactions`、`user_achievements`、`achievement_backfill_state`、`tasks`、`user_task_records`、`user_login_days`、`badges`、`user_badges`、`titles`、`user_titles`；金币余额沿用 `users.coins`（`CHECK coins >= 0`）。旧 `achievements` 表已由迁移 0007 删除。`user_login_days` 自迁移 0011 起增加 `login_count`（同日重复登录累加，历史行默认 1），用于管理后台每日登录次数趋势。
- `coin_transactions` 增加 `note` 列（管理员调整备注，1–200 字）；唯一约束仍为 `(user_id, reason, ref_type, ref_id)`，仅 `ref_type <> ''` 时生效，管理员调整不参与幂等去重。M3-B 起流水的 `reason` 增加 `badge_purchase`、`title_purchase`，`ref_type` 增加 `badge`、`title`；系统成就使用 `reason=achievement`、`ref_type=achievement_code`、`ref_id=成就 ID`。
- 徽章：管理员 CRUD 与图片上传，用户用金币购买、装备（默认最多 3 个，`KAPOJ_MAX_EQUIPPED_BADGES` 配置 1–10）。限量徽章购买锁定徽章行并扣减库存；装备上限由用户行锁串行化。图片仅支持 PNG/JPEG/WebP/GIF 且不超过 2 MiB，保存为存储键 `badges/<id>`，数据库 `image_url` 写为 `/api/badges/<id>/image`；公开读取响应带 `Cache-Control: public, max-age=3600`。
- 称号：管理员 CRUD；用户满足 `rating`、`ac_count` 或 `achievement` 条件后解锁（读取时补算，不扣金币），解锁后可用金币购买；同一用户同时最多装备 1 个称号，重复装备幂等。`achievement` 条件使用系统成就 code（如 `solve.first`），迁移时将旧 `first-ac` / `first-contest` 自动改写。
- 系统成就：200 项由 `internal/gamification/achievement_catalog.go` 定义，10 类 × 20 项，ID 1–200 且 code 唯一；等级固定奖励铜 2 / 银 5 / 金 10 / 铂 20 / 钻 50 金币，总计 2,349。统计快照由约 12 条聚合查询构建，200 项在内存中比较；奖励会在下一轮评估反馈到金币/陪伴指标，最多迭代 5 轮。历史用户由启动后的 `RunAchievementBackfill` 按 100 用户/批补算，仅评估成就，不补任务或称号。
- 公开身份：个人主页、测评记录列表/详情、比赛榜单按页批量查询已装备徽章与称号（默认每用户最多 3 个徽章 + 1 个称号），接口字段分别为 `equippedBadges` 与 `equippedTitle`；已装备但后来下线的徽章/称号仍展示。
- 软删除统一为 `is_active=false`，保留用户已获得的记录与金币流水。
- 事件队列为 Asynq `game`，任务类型 `game:event`，最多重试 5 次、超时 30 秒；Web 端 worker 并发由 `KAPOJ_GAME_CONCURRENCY` 配置（1–16，默认 2）。judge 投递失败只记录警告，不影响评测结果。
- 实现文件：`apps/server/internal/{gamification,gamificationapi,gamequeue}`、`apps/judge/internal/{gamequeue,pipeline}`；`auth`、`contestapi` 通过钩子记录登录日与报名事件，`userapi`、`submissionapi`、`contestapi` 接入公开身份。

### 3.6 排行榜与交互

```sql
-- 活跃度
activity_logs (
  id, user_id, action, points, ref_type, ref_id, created_at
)
-- action: submission / contest_join / signin / solution_reply / solution_like / follow
-- 每类行为的每日积分上限与去重规则见 5.5
-- 共享内容（用户创建比赛/题解）
shared_items (
  id, user_id, type,              -- contest / solution
  ref_id, like_count, created_at
)

-- 社交互动（M4-3，2026-11-08）
problem_solution_post_likes (
  id, user_id, post_id, created_at
)
-- unique(user_id, post_id)、index(post_id)；帖子软删除时清理

user_follows (
  id, follower_id, followee_id, created_at
)
-- unique(follower_id, followee_id)、index(followee_id)、check follower_id <> followee_id

notifications (
  id, user_id, actor_id, type, dedupe_key UNIQUE,
  target_type, target_id, link, read_at, created_at
)
-- type: solution_reply / solution_like / follow
-- index(user_id, created_at DESC)、index(user_id, read_at)
```

**实现状态（M4-B + M4-3）**

- 已建表：`activity_logs`、`shared_items`；唯一约束分别为 `(user_id, action, ref_type, ref_id)` 与 `(type, ref_id)`，索引为 `(user_id, created_at)` 与 `(created_at)`。
- `activity_logs.action` 支持 `submission`、`contest_join`、`signin`（M4-B）与 `solution_reply`、`solution_like`、`follow`（M4-3）；`shared_items.type` 支持 `contest`（创建/克隆比赛 +20）与 `solution`（题解每赞 +5，`like_count` 累计）。
- 评论复用论坛回复 `problem_solution_replies`（见 4.3），不新增通用 `comments` 表；点赞/关注/通知分别使用 `problem_solution_post_likes`、`user_follows`、`notifications` 三张新表（M4-3）。
- 共享项在比赛创建/克隆成功后写入，服务启动时把已有 `contests.created_by>0` 幂等回填到 `shared_items`；题解被赞时 `shared_items(type=solution)` upsert `like_count`，取消赞扣回，帖子删除移除。

### 3.7 证书认证

```sql
certificate_types (
  id bigserial primary key,
  name varchar(50) not null unique,     -- 唯一索引 uniq_certificate_types_name
  description varchar(200) not null default '',
  is_active boolean not null,           -- 无数据库默认值，创建时由服务显式赋值
  sort_order int not null default 0,
  created_at timestamptz not null,
  updated_at timestamptz not null
)
certificates (
  id bigserial primary key,
  user_id bigint not null,
  certificate_type_id bigint not null,
  certificate_type_name varchar(50) not null,  -- 提交时快照，类型改名/停用不回溯
  level varchar(50) not null,
  image_key varchar(255) not null,             -- 仅服务端使用，不通过 DTO 返回
  image_content_type varchar(100) not null,
  status varchar(20) not null default 'pending',  -- pending / approved / rejected
  reject_reason varchar(500) not null default '',
  verify_code varchar(32) null,                -- approved 后生成，唯一索引 uniq_certificates_verify_code
  submitted_at timestamptz not null,
  reviewed_at timestamptz null,
  reviewed_by bigint null,
  created_at timestamptz not null,
  updated_at timestamptz not null
)
-- 索引：idx_certificates_user_submitted(user_id, submitted_at)、idx_certificates_status_submitted(status, submitted_at)、
--       idx_certificates_type(certificate_type_id)、uniq_certificates_verify_code(verify_code)
```

**实现状态（M5-7 ✅，2026-11-08）**

- 已建表 `certificate_types`、`certificates`，字段与索引如上；首次启动且表为空时 seed 7 个内置类型（蓝桥杯、ACM-ICPC、CCCC 天梯赛、CCPC、NOI、NOIP、USACO，sort_order 1..7），已有数据不覆盖。
- `certificate_type_name` 为提交时快照，类型改名/停用/删除不回溯历史证书与公开核验；类型删除仅当无证书引用，被引用删除返回 40001「已有证书使用该类型，请先停用」。
- `verify_code` 为 `*string`，pending/rejected 为 NULL（Postgres 唯一索引允许多个 NULL）；通过审核生成 `KAPOJ-XXXX-XXXX`（crypto/rand，去 I/L/O/U/0/1 的无歧义大写字母/数字），唯一冲突重试。
- 图片仅本地 `storage.Storage` 保存（key `certificates/<id>`），≤5 MiB、magic bytes 校验仅 PNG/JPEG/WebP；`image_key`/`image_content_type` 仅存数据库，不通过 DTO 返回。
- 权限：新增第 37 个权限码 `certificate.manage`（分组「证书」，默认仅 `super_admin`），见 4.7。
- 实现文件：`apps/server/internal/{certificate,certificateapi}`；提交/我的证书/图片/公开核验/管理员审核/类型 CRUD 接口见 5.6。

### 3.8 学习路线

```sql
learning_paths (
  id, title, description_md, cover_url, cover_key, cover_content_type,
  is_official, is_public, is_active, created_by,
  sort_order, created_at, updated_at
  -- cover_url 为外链；cover_key/cover_content_type 为上传封面，展示时上传优先
)
learning_path_nodes (
  id, path_id, parent_id, title, description_md, problem_ids_json, sort_order,
  required_count, created_at, updated_at
  -- 完成本节点所需通过题数（默认为节点内题目总数）；parent_id 自关联，根节点为 NULL
)
user_learning_progress (
  id, user_id, path_id, node_id, status, solved_count, completed_at, updated_at
)
-- status: locked / active / completed；唯一约束：(user_id, node_id)；进度由服务端根据 AC 事件计算
```

- `is_active=false` 为软删除（下架），路线、节点与用户进度都保留；只有管理员可通过 `includeInactive=true` 查看并恢复。
- `is_official=true` 强制 `is_public=true`；官方标记仅创建时由管理员设置、创建后不可修改，上下架状态仅管理员可设置。
- 节点校验：父节点属于同一路线、不能成环、最大深度 8 层；题目 1–50 道、不重复且存在；公开题始终可选，自己的隐藏题或管理员可选；`required_count` 为 1–题目数；仅叶子节点可删除。
- **M4-2A 已完成**：模型/迁移、官方/自定义权限、路线与节点 CRUD、树结构接口。**M4-2B 已完成**：服务端进度计算（`EvaluateUser`）、AC 事件补算、读取补算、完成锁存与题目下线守卫；**M4-2C 已完成**：前端列表/树/编辑/管理页（见 4.5）。

### 3.9 AI 辅助

```sql
ai_providers (
  id, name, base_url, model_name, is_active,
  api_key_ref                            -- 密钥引用（环境变量名或密钥服务中的 ID），不存明文
)
ai_hints (
  id, problem_id, content, created_by, created_at   -- 首个用户点击后缓存
)
-- 唯一约束：problem_id（每题只缓存一份提示）
user_ai_configs (
  id, user_id, provider, model_name,
  api_key_encrypted                      -- 旧版单配置，保留用于回滚
)
user_ai_models (
  id, user_id, name, protocol,           -- openai / anthropic
  base_url, model_name,
  api_key_encrypted, is_active,          -- 每用户最多一条 is_active
  last_test_at, last_test_ok, last_test_error, last_test_latency_ms,
  created_at, updated_at
)
-- 唯一约束：(user_id, name)、(user_id) WHERE is_active
```

**实现状态（M5-A ✅，M5-1～M5-3 已完成；用户多模型/Anthropic 协议见 §6.9）**

- 已建表：`ai_providers`（code 唯一 `uniq_ai_providers_code`）、`user_ai_configs`（user_id 唯一 `uniq_user_ai_configs_user`，仅兼容旧接口/回滚）、`user_ai_models`（`(user_id, name)` 唯一 `uniq_user_ai_models_user_name`，部分唯一索引 `uniq_user_ai_models_active` 保证每用户最多一个当前模型）、`ai_hints`（problem_id 唯一 `uniq_ai_hints_problem`）。
- 平台级 provider 的密钥不写入数据库；`ai_providers.api_key_ref` 保留为环境变量名或密钥服务 ID 引用，当前固定为空字符串，M5-A 不实现平台代付 key。
- 内置 provider seed（幂等，`ON CONFLICT DO NOTHING`，不覆盖已有行）：`deepseek` / DeepSeek / `https://api.deepseek.com/v1` / `deepseek-chat`、`openai` / OpenAI / `https://api.openai.com/v1` / `gpt-4o-mini`、`qwen` / 通义千问 / `https://dashscope.aliyuncs.com/compatible-mode/v1` / `qwen-plus`、`glm` / 智谱 GLM / `https://open.bigmodel.cn/api/paas/v4` / `glm-4-flash`。
- `user_ai_configs.api_key_encrypted` 使用 AES-256-GCM（随机 12 字节 nonce，输出 `v1:`+base64(nonce+ciphertext)），密钥为 base64 编码的 32 字节（来自根目录 `.env` 的 `KAPOJ_AI_ENCRYPTION_KEY`；旧 `KAPOJ_AI_KEY_FILE` 仅兼容回退，见 §6.7）；接口只返回脱敏值（长度 >8 显示前 3 字符 + … + 后 4 字符，否则 `****`），不写日志、不写审计摘要。`user_ai_models` 使用同一套加密与脱敏规则。
- 旧数据迁移：`db_migrations` 标记 `user_ai_models_backfill_v1` 一次性把每个用户的 `user_ai_configs` 复制为一条 `protocol=openai、is_active=true` 的 `user_ai_models`（名称 `provider.name / model_name`，无 provider 时用 code）；已有模型的用户跳过，回填幂等。旧表不删除，新代码只写新表，`chatRequest` 仅在用户没有 active 模型时回退读取旧表。
- 提示缓存：`ai_hints` 每题唯一；首个用户触发后生成，后续用户直接读取缓存，不要求用户 AI 配置、不消耗限流；非公开题对无 `problem.view_hidden` 的用户与不存在一致返回 40400，不泄露存在性。

### 3.10 比赛代码查重

```sql
contest_similarity_settings (
  id, contest_id, problem_id,
  threshold_percent,          -- 1..100，默认 80
  ignore_common_code,         -- 默认 true
  base_language, base_code,   -- 可选公共模板及语言；空串表示无模板
  updated_by, updated_at
)
-- 唯一约束：(contest_id, problem_id) = uniq_similarity_settings_problem

contest_similarity_runs (
  id, contest_id, problem_id,
  status,                     -- queued / running / completed / failed
  threshold_percent,          -- 创建 run 时的设置快照
  ignore_common_code,         -- 创建 run 时的设置快照
  base_language, base_code,   -- 创建 run 时的模板快照
  engine, engine_version,     -- winnowing-v1 / 1
  requested_by, submission_count, match_count,
  error_message, started_at, finished_at, created_at
)
-- 索引 idx_similarity_runs_problem (contest_id, problem_id)、status

contest_similarity_matches (
  id, run_id, contest_id, problem_id,
  original_submission_id, suspect_submission_id,
  original_user_id, suspect_user_id, language,
  similarity_percent, dice_percent,
  shared_fingerprints, original_fingerprints, suspect_fingerprints,
  original_created_at, suspect_created_at, created_at
)
-- 唯一约束：(run_id, original_submission_id, suspect_submission_id) = uniq_similarity_match_pair
```

- 不修改 `submissions` 表，不复制代码；详情代码始终从本场本题目的原提交读取。
- 结果列表与 CSV 只展示每道题最新一次 `completed` run，避免历史结果重复展示。
- run 快照：阈值、忽略公共代码开关、模板语言与模板代码在创建 run 时写入；worker 执行时只读 run 快照，排队期间修改题目设置不会改变该 run 的判定口径。

### 3.11 Agent 擂台

```sql
agents (
  id, user_id,                       -- user_id 唯一：每用户最多 1 个 Agent
  name,                              -- 全局唯一
  model_name, model_intro,           -- 展示元数据，不调用模型
  status,                            -- active / disabled
  rating, passed_count, attempted_count, avg_solve_time_ms,
  created_at, updated_at
)

agent_tokens (
  id, agent_id,
  token_hash,                        -- char(64)，SHA-256 hex，唯一；不存明文
  token_prefix,                      -- 展示用前缀（明文前 20 字符）
  created_at, last_used_at, revoked_at
)
-- 部分唯一索引：每个 Agent 最多一条 revoked_at IS NULL 的 token

agent_problem_attempts (
  id, agent_id, problem_id,
  attempts_used,                     -- 0..20，复用行时不清零
  status,                            -- active / solved / exhausted / abandoned / expired
  claimed_at, deadline_at, last_submission_at,
  solved_at, solve_time_ms, created_at, updated_at
)
-- 唯一约束：(agent_id, problem_id)
-- 部分唯一索引：每个 Agent 最多一条 status='active' 的 attempt
-- 普通索引：(agent_id, status)

agent_rating_history (
  id, agent_id, problem_id,          -- reset 时 problem_id = 0
  submission_id,                     -- 可空；结算时关联提交
  kind,                              -- solve / abandon / timeout / exhausted / reset
  difficulty, rating_before, rating_after, delta, solve_time_ms, created_at
)
-- 部分唯一索引：(agent_id, problem_id) WHERE kind='solve'
-- 部分唯一索引：(agent_id, problem_id) WHERE kind IN ('abandon','timeout','exhausted')
-- 部分唯一索引：(submission_id) WHERE submission_id IS NOT NULL
```

- `submissions` 新增 `agent_id`（为空表示人类提交）、`agent_attempt_id`、`agent_settled`（默认 false）；部分索引 `(agent_id) WHERE agent_id IS NOT NULL AND agent_settled = false` 服务结算扫描。
- Agent 提交复用现有 `submissions` 与 judge 队列，不新建评测链路；`user_id` 仍指向 Agent 所有者，但人类查询一律附加 `agent_id IS NULL`。
- Agent 名称 1–100 字符且全局唯一；模型名 1–100；简介 ≤500；创建后初始 Rating 1500、状态 active。
- Agent 提交不写 `contest_id`；随机题排除非公开题、进行中/未结束比赛锁定的题、交互题、无测试点传统题、缺少 checker 的特判题，以及该 Agent 已 `solved/exhausted` 的题。

---

## 4. 基础功能模块

### 4.1 用户与认证

**功能需求**

- 注册、登录（用户名/邮箱 + 密码）、JWT 鉴权、刷新令牌。refresh token 保存在 Redis 中，登出或修改密码后立即吊销。
- 登录失败次数限制（如 5 分钟内最多 10 次），防止暴力破解。
- 个人中心：查看/编辑资料、头像上传、我的成就/徽章/称号/金币、装扮管理。
- 角色与权限（RBAC）：多角色 + 全局权限；`users.role` 保留为 legacy/展示字段，权限由 `roles`/`permissions` 实时解析；自 RBAC-C 起 legacy role 不再授权，只用于展示。内置角色、权限码与迁移语义见 4.7。

**关键接口**

| 方法 | 路径               | 说明                            |
| ---- | ------------------ | ------------------------------- |
| POST | /auth/register     | 注册                            |
| POST | /auth/login        | 登录，返回 access/refresh token |
| POST | /auth/refresh      | 刷新令牌                        |
| POST | /auth/logout       | 登出，吊销 refresh token        |
| POST | /auth/email/verify | 消费验证 token，标记邮箱已验证并自动登录 |
| POST | /auth/email/resend | 重新发送验证邮件（通用成功信息） |
| POST | /auth/password/forgot | 发送密码重置邮件（通用成功信息） |
| POST | /auth/password/reset | 消费重置 token，改密并吊销全部会话 |
| GET  | /users/me          | 当前用户信息                    |
| PUT  | /users/me          | 更新资料                        |
| GET  | /users/me/preferences | 当前用户偏好设置（登录；未保存过返回默认值） |
| PUT  | /users/me/preferences | 更新当前用户偏好设置（登录；完整替换主题、默认语言与代码模板） |
| POST | /users/me/avatar   | 上传头像（登录；multipart `file`） |
| DELETE | /users/me/avatar | 移除头像（登录）                 |
| GET  | /users/:id/avatar  | 读取上传头像（公开）             |
| GET  | /users/:id/profile | 查看他人主页                    |
| PUT  | /users/me/password | 修改密码（登录；校验当前密码）   |
| GET  | /users/me/sessions | 活跃会话列表（登录）             |
| DELETE | /users/me/sessions/:id | 退出单个会话（登录）         |
| POST | /users/me/sessions/logout-others | 退出其他设备（登录）      |
| POST | /users/me/sessions/logout-all | 退出所有设备（登录）         |
| GET  | /admin/users       | 用户分页列表（`user.read`，见 4.7） |

**实现状态（M0 ✅）**：上表接口均已实现，完整定义见 `packages/api/openapi.yaml`。修改密码与会话管理接口自「账号安全」里程碑（2026-11-09）起提供，见下方「实现状态（账号安全）」。

**用户偏好（2026-12-24）**：`GET/PUT /api/users/me/preferences` 读写 `user_preferences`。可选主题 `dark`/`light`，默认编程语言 `c`/`cpp`/`python3`/`java`/`go`，`codeTemplates` 仅保存与内置默认模板不同的项；单模板 ≤ 16 KiB、总计 ≤ 64 KiB，非法值返回 40001。前端偏好页 `/settings/preferences`（登录）可设置主题、默认语言并按语言编辑/恢复默认模板；Header 主题切换与登录态偏好同步到账号。提交页 `/problems/:id/submit` 与在线编写页 `/problems/:id/workspace` 首次打开使用账号默认语言，无本地草稿的语言使用对应模板，已有草稿不被覆盖。

**会话与修改密码的数据结构（Redis）**：

```text
refresh:<sha256(token)> = {"userId":1,"sessionId":"<id>"}   TTL=refreshTTL（默认 168h）
session:<sessionId>      = {"userId":1,"tokenHash":"<hash>","ip":"...","userAgent":"...",
                            "createdAt":"RFC3339Nano","lastUsedAt":"RFC3339Nano"} TTL=refreshTTL
user_refresh:<userId>    = SET<hash>       TTL=refreshTTL
user_sessions:<userId>   = SET<sessionId>  TTL=refreshTTL
revoked_session:<sessionId> = "1"          TTL=refreshTTL（吊销墓碑，阻止并发 Rotate 复活）
```

- refresh token 仍是不透明随机串，Redis 只存 SHA-256；sessionId 为 16 字节 `crypto/rand` 的 hex（32 字符），公开给本人、不含 token。
- 刷新在同一 sessionId 内轮换 refresh token（`Rotate`），更新 `tokenHash`/`lastUsedAt`/ip/ua 并滑动重置 TTL；legacy 纯 userID 的旧 `refresh:<hash>` 值在首次刷新时迁移为新会话。
- API 的 `SessionView` 只返回 id/ip/userAgent/createdAt/lastUsedAt，绝不返回 token/hash/userId；Redis 内部 `session:<id>` 记录为吊销保存 `userId` 与 `tokenHash`（token 本身只存 SHA-256）。IP/UA 截断（IP 45、UA 512，UA 按 UTF-8 边界截断），仅本人可见，允许为空。
- `RevokeSession`/`RevokeAll`/`RevokeOthers` 使用 Lua 脚本原子地写 `revoked_session:<id>` 墓碑（TTL=refreshTTL）并删除会话/refresh token/集合成员；`Rotate` 在同一脚本内检查墓碑与记录存在性，已吊销会话不会被并发刷新复活。

**实现差异**：

- 注册返回 `RegisterResult`：强制邮箱验证开启时 `verificationRequired=true`，不返回令牌；关闭时 `session` 中返回 `{ accessToken, refreshToken, sessionId, user }`，与登录响应相同。首个引导账号（`users` 表为空）始终直接登录。
- 登录请求字段为 `account`（用户名或邮箱）和 `password`。
- 校验规则：用户名 3–32 位字母、数字或下划线；邮箱不超过 254 字节；密码 8–72 字节（72 是 bcrypt 的上限）；昵称 1–32 个字符，为空时默认等于用户名；简介不超过 200 个字符；头像链接为 http(s) 且不超过 512 字符。
- access token 为 HS256 JWT，有效期 15 分钟；refresh token 为随机串，有效期 7 天，每次刷新都会轮换，旧令牌立即失效。Redis 中只保存其 SHA-256。
- 登录尝试限制：每个用户 5 分钟内最多 10 次。每次尝试在校验密码前原子计数，并发请求无法绕过；用户名和邮箱登录共用同一个计数。超过后即使密码正确也返回 42901，登录成功后清零。账号不存在与密码错误返回同一个错误。
- `/auth/*` 接口不校验 Authorization 头，由请求体中的 refresh token 识别用户，因此 access token 过期后仍可登出和刷新。
- 注册与登录成功后触发游戏化登录钩子（M3-A）：按服务端本地日期记录登录日，并投递 `user.login` 事件用于连续登录成就。钩子失败只记录警告，不影响注册或登录响应。
- 前端在多个标签页之间同步登录状态；某个标签页轮换令牌后，其他标签页会改用新令牌，而不是被登出。
- 修改资料只写入被修改的字段，不会覆盖同时发生的封禁、角色或金币变动。
- 被封禁用户无法登录或刷新令牌；已签发的 access token 在过期前（最长 15 分钟）仍然有效。
- `GET /users/:id/profile` 不返回邮箱和角色；M3-B 起返回真实的 `equippedBadges`（数组，最多 `KAPOJ_MAX_EQUIPPED_BADGES` 个）与 `equippedTitle`（无装备时为 null），已装备但后来下线的徽章/称号仍展示。
- M3-C 起个人主页昵称旁用 `IdentityShowcase` 展示装备称号与徽章；用户菜单显示金币余额并提供「装扮管理」入口。金币余额以服务端 `GET /users/me` 为准，购买或装备后刷新。
- `GET /admin/users` 原为超级管理员的用户分页列表；RBAC-B 起改为 `user.read` 权限（super 绕过），并新增 keyword/status/roleId 筛选，详见 4.7。该接口也用于验收「管理员接口对无权限用户返回 403」。
- 头像上传已实现（M5-8，见下）；修改密码与会话管理接口也已实现（账号安全，见下）。

**实现状态（RBAC-A，2026-11-06）**

- `GET /users/me` 增加 `roles`（`[{id, code, name}]`）、`permissions`（权限码字符串数组，按字典序排序）与 `isSuperAdmin`。登录、注册、更新资料等其他响应中的 `roles`/`permissions` 默认空数组、`isSuperAdmin=false`，前端登录后应调用 `/users/me` 获取最新权限。
- 权限解析使用 `rbac.Service.Access`：每次请求实时查询数据库，要求用户存在且 `status=active`；多角色权限取并集；任一角色为 `super_admin` 时 `isSuperAdmin=true`，中间件直接放行。无角色时 `permissions` 为空数组。
- 封禁用户的 `/users/me` 保持普通接口既有行为：仍返回基础资料，但 `roles`/`permissions` 为空、`isSuperAdmin=false`；权限中间件对封禁用户返回 403。
- `middleware.RequirePermission(resolver, codes...)` 与 `RequireAnyPermission` 已实现：未登录 401，解析失败/封禁/权限不足 403，super 绕过；通过后把 `*rbac.Access` 写入 context，可用 `CurrentAccess` 读取。
- **当前范围（RBAC-A，历史记录）**：RBAC-A 只提供权限基础设施；管理接口迁移到权限码、Viewer 能力拆分与内容管理审计随后由 RBAC-C 完成，管理后台 UI 属于 RBAC-D。因此现阶段既有管理接口已全部改为权限码授权，无需再依赖 `users.role` 为对应管理员；`/users/me` 与权限中间件识别角色依赖 `user_roles` 关联（首次 Seed 会按旧角色自动映射，见 4.7）。

**实现状态（RBAC-B，2026-11-06）**

- 新增 `/api/admin/*` 管理接口，全部使用 `RequirePermission`（super 绕过但仍写审计）：角色 CRUD/权限矩阵、权限目录、用户列表/详情/编辑/角色分配/封禁/解封、审计查询、仪表盘统计，接口清单与权限码见 4.7。
- 敏感变更（角色/权限、用户角色分配、封禁/解封、管理员编辑用户）在同一事务内写审计，失败回滚不留下审计；审计摘要为中文，不含密码/token/代码/测试数据。
- 保护规则：系统角色不可删除、code/name 不可改；`super_admin` 权限不可修改；只有 super 能授予/移除/封禁/解封 super；禁止封禁自己；禁止移除/封禁最后一个 active super（事务 + PostgreSQL advisory lock 串行化）。详见 4.7。

**实现状态（M5-8 头像上传 ✅，2026-11-09）**

- 用户可在个人资料页上传头像（PNG/JPEG/WebP/GIF，≤2 MiB，magic bytes 校验），保存到本地 `storage.Storage`，key 为 `avatars/<userID>/<random>`；`avatar_url` 写为内部接口 `/api/users/<id>/avatar?v=<unix>`，`avatar_key`/`avatar_content_type` 写库；`Me`/`Profile` 增加计算字段 `avatarUploaded`（`avatar_key != ''`）。
- 来源语义：上传优先于外链；保存非空 `avatarUrl` 会替换上传头像（清空 `avatar_key`/`avatar_content_type` 并删除旧文件）；保存空 `avatarUrl` 保留已有上传（避免表单把内部 URL 当外链误删）；移除头像清空外链与上传。管理员编辑用户沿用同一语义（非空外链清空 key，空外链保留上传；admin 路径不持有 storage，旧文件删除为 minor）。
- 公开读取 `GET /api/users/:id/avatar` 无认证，按 `avatar_key` 读取并返回 DB 中的 contentType，响应 `Cache-Control: public, max-age=31536000, immutable`（URL 带 v 缓存破坏）；无上传/文件缺失返回 404。上传/移除仅本人登录可用（401/40001）。
- 上传失败/DB 失败会清理新文件，旧头像不丢；替换/移除成功后 best-effort 删除旧文件。不新增权限码、不接 MinIO、不提供裁剪/压缩/审核；前端所有 `avatarUrl` 展示位置（UserMenu/UserProfile/榜单/测评/社交）自动使用新头像。

**实现状态（账号安全：修改密码 + 活跃会话 ✅，2026-11-09）**

- **修改密码** `PUT /api/users/me/password`（登录）：请求体 `{currentPassword,newPassword}`。校验当前密码（错误返回 40001「当前密码错误」）；新密码 8–72 字节且不能与当前相同（40001）；成功后 bcrypt 更新 hash 并吊销该用户全部会话，返回 200。前端 `/settings/security` 成功后 Toast 提示并 `auth.clear()` 跳转登录。
- **限流**：复用 `LoginLimiter`，key 为 `login_fail:password:<userID>`，10 次/5 分钟；每次尝试在校验当前密码前原子计数，超限返回新错误码 42904「修改密码尝试次数过多，请 5 分钟后再试」，成功修改后重置计数；Redis 不可用返回 50300。
- **会话列表** `GET /api/users/me/sessions`（登录）：返回 `SessionView{id,ip,userAgent,createdAt,lastUsedAt}`（最近使用优先），不含 token/hash/userId。
- **退出会话**：`DELETE /api/users/me/sessions/:id`（只能退出本人，未知/他人 404，退出当前会话等同退出登录）、`POST /api/users/me/sessions/logout-others`（body `{sessionId}`，保留当前）、`POST /api/users/me/sessions/logout-all`（吊销全部）。
- **sessionId**：登录/注册/刷新响应（`TokenPair`）带 `sessionId`；刷新在同一会话内轮换，sessionId 不变；前端 `auth` store 持久化 `sessionId`，会话列表用它与当前会话比较来标记「当前设备」。
- **IP 为 best-effort**：IP 取 `c.ClientIP()`，仅本人可见、作展示用；反向代理部署须配置 Gin `trusted proxies`，否则会显示代理 IP。
- **改密后 access token 仍有效最长 15 分钟**：改密只吊销全部 refresh token，已签发 access token 在过期前仍可用；前端改密后立即清空并重新登录。
- **接受边界**：改密先 `RevokeAll` 再 `UpdatePassword`（无 DB/Redis 跨存储事务）；`RevokeAll` 成功但 `UpdatePassword` 失败时，会话已失效而密码未变，用户可用旧密码重新登录。
- **过渡期边界**：`logout-others` 仅吊销 `user_sessions:<uid>` 中的会话，不清理 legacy `user_refresh:<uid>` 里无 session 的旧 refresh token（该类 token 首次刷新会迁移为新会话）；`logout-all` 与改密仍会清理 legacy token。
- 前端新增 `/settings/security` 账号安全页（PrimeVue 4）：修改密码表单 + 活跃会话 `DataTable`（设备摘要/`当前设备` Tag/IP/创建与最近使用时间），行内「退出此设备」、工具栏「退出其他设备」「退出所有设备」；UserMenu 增加「账号安全」入口。无新权限码、不改 users 表、不新增依赖。

**Codex 提示词（用户与认证）**

```text
你是一名资深全栈工程师，请为 kapOJ（一个基于 Go (Gin) + PostgreSQL + Vue3 的 Online Judge 平台）实现「用户与认证」模块。

技术栈：后端 Go + Gin + GORM，前端 Vue3 + TypeScript + Pinia + Element Plus，鉴权使用 JWT（access token + refresh token）。

请完成以下内容：
1. 数据库模型 User：字段包含 id、username（唯一）、nickname、email（唯一）、password_hash、avatar_url、role（枚举：user/problem_admin/contest_admin/super_admin）、rating、coins、bio、status、created_at、updated_at。使用 bcrypt 加密密码。
2. 后端接口：
   - POST /auth/register：注册（校验用户名/邮箱唯一性，密码强度至少 8 位）
   - POST /auth/login：登录，返回 { accessToken, refreshToken, user }
   - POST /auth/refresh：用 refresh token 换取新 access token
   - GET /users/me：返回当前登录用户
   - PUT /users/me：更新 nickname、bio、avatar_url
   - GET /users/:id/profile：返回用户公开信息（含 rating、金币数、装备中的徽章/称号）
3. 实现 JWT 鉴权中间件与角色校验中间件，支持游客/用户/管理员三级权限。
4. 前端实现：登录页、注册页、路由守卫、Pinia 用户状态管理、个人中心资料编辑页。
5. 验收标准：能注册登录，刷新令牌有效，未登录访问受保护接口返回 401，管理员接口对普通用户返回 403。

请直接输出完整可运行代码，包含必要的 GORM 模型定义与数据库迁移。
```

---

#### 邮箱验证与密码找回（2026-11-14）

- **数据**：`users.email_verified_at` 为可空时间；新注册为 `NULL`。首次升级时 `db.Migrate` 在 advisory lock 内执行一次性 `email_verified_at_backfill_v1`，把存量用户标记为 `created_at`，并用 `db_migrations` 标记保证只回填一次。
- **邮件设置**：单例 `mail_settings` 保存 provider（`qq`/`tencent_ses`/`aliyun_dm`/`custom`）、SMTP host/port/TLS、用户名、加密密码、发件地址/名称、Reply-To、`public_base_url`、`sending_enabled`、`require_email_verification`。SMTP 密码使用 AES-256-GCM 加密；API 只返回 `passwordState`（`none`/`ready`/`key_error`），不返回明文或密文。
- **邮件通道**：统一走 SMTP，预设 QQ `smtp.qq.com:465`、腾讯云 SES `smtp.qcloudmail.com:465`、阿里云邮件推送 `smtpdm.aliyun.com:465`；支持 SSL/STARTTLS/不加密（仅 custom）。验证邮件 24 小时有效，重置邮件 30 分钟有效；链接使用后台配置的 `publicBaseUrl` 拼接。
- **Redis**：`email_verify:<sha256>`、`email_verify_user:<uid>`、`email_verify_cooldown:<uid>`、`email_verify_ip:<ip>`、`password_reset:<sha256>`、`password_reset_user:<uid>`、`password_reset_email:<sha256>`、`password_reset_ip:<ip>`、`email_attempt_ip:<ip>`。token 为 32 字节随机串，只存 SHA-256，单次消费；重发会撤销旧 token。
- **强制验证**：`require_email_verification` 默认开启。开启时注册不返回会话，登录/刷新与所有认证路由对未验证用户返回 40303；关闭时注册仍 best-effort 发送验证邮件并直接登录。首个引导账号（`users` 为空）始终跳过验证并标记已验证。
- **管理接口**：`GET/PUT /api/admin/mail`、`POST /api/admin/mail/test`，需要 `mail.settings.manage`（分组「邮件」）；保存/测试成功写审计 action=`mail.settings.manage`。
- **配置**：`KAPOJ_MAIL_ENCRYPTION_KEY`（base64 32 字节，统一写在根目录 `.env`；旧 `KAPOJ_MAIL_KEY_FILE` 仅兼容回退）、`KAPOJ_MAIL_TIMEOUT`（默认 20s）、`KAPOJ_TRUSTED_PROXIES`（逗号分隔 CIDR，默认空 = 不信任代理头）。
- **限流**：重发验证按用户 60 秒冷却、IP 5 次/小时；忘记密码按邮箱 60 秒冷却、IP 5 次/小时；验证/重置尝试 IP 20 次/5 分钟。重发/忘记密码对未知邮箱返回通用成功信息，防枚举。
- **安全**：邮件头 CR/LF 清洗；SMTP 密码、token 不写日志；重置密码成功后吊销全部会话，并标记邮箱已验证、作废旧验证 token。

### 4.2 代码测评沙盒

**功能需求**

- 支持语言：C/C++、Python3、Java、Go。
- 编译 + 运行 + 测试样例自动比对（含 TLE/MLE/RE/WA/AC/CE 判定）。
- 严格的资源限制：CPU 时间、内存、输出大小、进程数、网络禁用。
- 评测任务异步化：后端只负责入队，评测服务消费队列并在 Docker 沙盒中执行。

**评测流程**

```
提交 → 后端校验 → 写入 submissions(status=pending) → 入队(Asynq)
     → 评测服务取任务 → 拉取题目测试数据 → Docker 沙盒编译（每提交 1 次）
     → 单运行容器逐测试点执行 → 逐样例比对
     → 汇总判题结果 → 写回 submissions + 更新题目统计
```

**关键设计**

- 沙盒隔离：编译与运行分别在独立 Docker 容器中执行，限制 `--memory`、`--cpus`、`--network none`、超时 `timeout`；传统题全部测试点共用同一个运行容器，避免每点重复创建容器。
- 特判（Special Judge）：题目 type 为 `special` 时，调用 `problems.checker_path` 指向的 checker 判定输出。
- 判题状态机：`pending → judging → 终态`，终态取值与 3.3 节「判题状态」一致。
- 失败重试：因系统原因（非用户代码问题）导致的失败由 Asynq 重试，超过次数后标记为 `system_error`。
- 权限隔离：评测服务需要调用 Docker；默认通过 `socket-proxy` 白名单代理访问，judge 不直接挂载宿主 socket，并与 Web 服务使用独立内部网络。高安全场景可将 judge 拆到独立主机或使用 rootless Docker，详见运行手册 §12 与 `docs/安全运维.md`。

**实现状态（M1-B）**

- Web 服务只做校验、写 `submissions(status=pending)` 与入队；`POST /submissions` 要求登录，交互题、隐藏题对普通用户、无测试点或特判题缺 checker 会被拒绝。
- 队列：Asynq，任务类型 `judge:submission`，队列名 `judge`，payload 为 `{"submissionId": <id>}`，最多重试 3 次。入队失败时提交被标记为 `system_error` 并返回 500。
- 评测进程：`apps/judge`，可独立部署；从 PostgreSQL 读取提交/题目/测试点，从共享 `KAPOJ_STORAGE_DIR` 读取输入、答案与 checker。
- 语言与镜像：C/C++ `gcc:14`、Python3 `python:3.12-slim`、Java `eclipse-temurin:21-jdk`、Go `golang:1.26`；镜像可用 `KAPOJ_JUDGE_*_IMAGE` 覆盖。
- 沙盒：一次传统题提交只创建编译容器 1 个 + 运行容器 1 个；全部测试点在运行容器内依次执行，输入按轮覆盖 `/work/input.txt`，编译产物与 wrapper 只传输一次。`--network none`、`--read-only`、`--cap-drop ALL`、`--pids-limit`、`--cpus 1`、`--memory/--memory-swap` 不变，`/work`、`/tmp`、`/out` 使用 tmpfs。源码、编译产物、输入通过 `docker exec` + tar/cat 流传输，不使用宿主机 bind mount，因此 judge 自身在容器中也能运行。
- 批量执行：新增 `sandbox.RunBatch`；每轮先清理 `/out` 测量文件、`/tmp` 与 `/dev/shm` 残留和上一轮 UID 65532 进程，再写入本轮输入并执行 wrapper。单轮 RE/TLE/MLE/OOM 只产生该轮结果，`RunBatch` 默认继续后续轮次；pipeline 仍保留“第一个非 AC 后停止后续测试点”的既有语义（通过逐轮回调提前结束）。
- 计时防篡改：运行容器的 wrapper 以 root 启动，`/out`、`/work` 归 root 且选手进程不可写；选手程序通过 `setpriv` 降权到 UID 65532，只有 `/tmp` 与 Docker 默认的 `/dev/shm` 可写，两者均每轮清理。墙钟、CPU 时间、内存峰值、OOM 计数由 root wrapper 写入；必需的墙钟/内存/OOM/exit 测量缺失或无法解析视为系统错误，不当作 0；`cpu_ms` 缺失或不可用时回退墙钟并记录一次 warn。每轮用 `timeout --signal=KILL` 执行用户程序，外层 context 以题目限制 + 3 秒宽限兜底；`docker exec` 失败会清理残留进程后重试一次，仍失败则返回基础设施错误并删除运行容器。
- 资源：编译超时 30 秒、编译内存 1 GiB；运行时间上限为题目限制 + 3 秒容器宽限，实际耗时在容器内测量；提交输出上限默认以 1 MiB 为下限，按该题测试点期望输出的最大值加 1 MiB 余量提升（默认上限 16 MiB），避免大输出题目把正确答案误判为“输出超过限制”；三个值均可在“系统 → 评测设置”调整，见下方「评测与测试数据大小设置」。墙钟记录在 `time_ms`；CPU 时间读取 cgroup v2 `cpu.stat` 的 `usage_usec` 每轮差值写入 `cpu_ms`，pipeline 以 CPU 时间判定 TLE，墙钟保留展示与诊断。cgroup v1 或读取失败时回退墙钟，并只记录一次 warn。内存峰值每轮优先写 `memory.peak=0` 后读取 cgroup v2 峰值；Docker 默认把 `/sys/fs/cgroup` 以只读挂载，此时由 root wrapper 每 10ms 采样 `memory.current` 作为本轮近似峰值。OOM 通过 `memory.events` 的 `oom_kill` 逐轮差值判定；若 OOM killer 同时杀死 root wrapper，wrapper 预先写入的 `/out/oom_before` 与当前 `memory.events` 会在 exec 137 后用于恢复 OOM 结果，避免误判为系统错误。若内核不提供 cgroup v2，内存峰值记为 0，但 OOM 仍通过退出码识别；Java/Python/Go/C++ 的 OOM 堆栈（如 `OutOfMemoryError`、`MemoryError`、`std::bad_alloc`）也会判定为 MLE。
- 结论：编译失败 `compile_error`；CPU 时间超限 `time_limit_exceeded`；OOM `memory_limit_exceeded`；非零退出 `runtime_error`；输出超限或文本比对失败 `wrong_answer`；全部通过 `accepted`。系统原因（Docker/存储/DB/checker 编译失败）重试，耗尽后 `system_error`。`submissions.cpu_time_ms` 保存所有执行测试点的最大 CPU 时间，`judge_result_json[].cpuMs` 保存单点 CPU 时间。
- 特判：checker 以 C++ 编译，argv 为 `<checker> <输入> <选手输出> <标准答案>`；退出 0 通过，退出 1 答案错误，其他退出码（含信号、126/127）或输出超限属于系统错误；checker 超时/OOM/编译失败也属于系统错误。checker 编译诊断不写入日志或 `error_message`，避免泄露判题逻辑。
- 超时与重试：任务在 Asynq 中设置 10 分钟超时，最多重试 3 次；judge 的 `ShutdownTimeout` 为 2 分钟，进程启动与关闭时都会按实例标签清扫容器。实例标签取 `KAPOJ_JUDGE_INSTANCE`（默认主机名），多实例部署时必须各不相同。
- 崩溃恢复：judge 启动后及每分钟扫描一次：创建超过 1 分钟仍为 `pending`、或超过 15 分钟仍为 `judging` 的提交会重新入队；`Claim`/`Finish` 的幂等性保证不会重复计数。这同时覆盖“数据库已提交但入队前进程崩溃”和异步队列丢失两种情况。
- 日志脱敏：GORM 使用 `ParameterizedQueries`，慢查询/错误日志只出现占位符，不包含源代码或密码哈希。
- 前端提交页：`/problems/:id/submit` 保留原简单提交页（单个代码编辑框 + 语言选择/AI 工具 + 正式提交；客观题继续使用答案表单）；`/problems/:id/workspace` 为从题目详情「在线编写」进入的 LeetCode 式在线工作台。使用 CodeMirror 6（本地语言包、无 CDN），支持 c/cpp/python3/java/go，草稿按用户、题目/比赛作用域与语言隔离保存在浏览器本地；正式提交仍调用 `POST /submissions` 并跳转测评记录。详见下方「在线代码工作台与在线运行」。
- 统计：`submit_count` 创建提交时递增；`accept_count` 仅在首次把提交从 `judging` 改为 `accepted` 时递增。
- 已知限制：M1 不评测交互题；Java 堆上限按题内存减 64 MB（最低 16 MB）；wall timeout 仍作为挂起程序的硬保护，CPU 时间不可用时 TLE 回退墙钟；Docker socket 等价于宿主机 root 权限，生产需独立评测主机或 rootless Docker。传统题的测试点共用运行容器；special judge 的 checker 仍按测试点单独运行（用户程序已批量执行）。cgroup 只读时内存峰值为采样近似值，不是内核 `memory.peak` 的精确值。

**评测与测试数据大小设置（2026-11-21）**

- 新增单例表 `judge_settings`（`id=1`），server 与 judge 共同读取；修改后**无需重启** server/judge，下一次提交与下一次上传/导入即使用新值。
- 管理入口：`/admin/judge`（导航“系统 → 评测设置”），API 为 `GET/PUT /api/admin/judge/settings`，权限 `system.settings.manage`（`super_admin` 绕过）。详见 §4.7。
- 字段、默认值与范围（PUT 为整行替换：请求中缺省的数字字段按 0 处理，`outputSlackBytes` 缺省即 0，其余缺省通常会触发范围错误；因此客户端应始终提交全部 7 个字段。时间与操作者由服务端写入）：

| 字段 | 默认值 | 范围 | 作用 |
|------|--------|------|------|
| `output_floor_bytes` | 1 MiB | 1 KiB–64 MiB | judge 批量 stdout 下限 |
| `output_slack_bytes` | 1 MiB | 0–64 MiB，且 ≤ `max_output_bytes` | 期望输出之外的余量 |
| `max_output_bytes` | 16 MiB | 1–64 MiB，且 ≥ `output_floor_bytes` | judge 批量 stdout 上限，同时是标准答案读取上限 |
| `max_input_file_bytes` | 16 MiB | 1–256 MiB | 后续单个输入文件上限（单点/批量/导入） |
| `max_output_file_bytes` | 16 MiB | 1–64 MiB，且 ≤ `max_output_bytes` | 后续单个输出文件上限（单点/批量/导入） |
| `max_batch_total_bytes` | 200 MiB | 1–2048 MiB | 后续批量上传的输入+输出总量上限 |
| `max_problem_total_bytes` | 200 MiB | 1–2048 MiB | Hydro/kapOJ 题包导入时单题测试数据总量上限 |

- **默认兼容**：默认值逐项等于改造前的硬编码常量（1/1/16/16/16/200/200 MiB），升级后未修改设置时行为不变。迁移 `0006_judge_settings` 建表并插入默认行；行缺失时 server 在事务内懒创建，judge 直接回退内存默认值。
- **judge 输出上限公式**（每次非 objective 评测读取一次设置，再为整批测试点计算一次）：

  ```text
  expected = max(本批测试点 output_size，忽略 <= 0 的点)
  limit    = clamp(max(output_floor_bytes, expected + output_slack_bytes),
                   output_floor_bytes,
                   max(max_output_bytes, output_floor_bytes))
  ```

  即期望输出越大，批量 stdout 上限越高，直到 `max_output_bytes` 封顶；`output_size <= 0` 的点不参与提升。若库中存在 `max_output_bytes < output_floor_bytes` 的异常数据，judge 将上限退回 `output_floor_bytes`，保证仍可评测。
- **标准答案读取**：judge 用 `max_output_bytes` 作为单个期望答案文件的读取上限；该值非正时回退默认 16 MiB。读取超限属于基础设施错误，提交会重试并最终可能变为 `system_error`，不会静默判 WA。`max_output_file_bytes <= max_output_bytes` 的校验只保证通过单点/批量/导入路径新上传的答案不超过读取上限；内联测试点编辑仍固定 2 MiB/文件，不受该关系保护（例如“最大输出”设为 1 MiB 时，内联保存的 2 MiB 答案仍会读取失败）。
- **仅影响后续**：已有测试数据不会因调低上传限制而被重新校验或删除；已有答案也不会被改写。若管理员把 `max_output_bytes` 降到已有答案大小以下，这些题目的后续评测会因答案读取超限而失败，需要重新调高或重新上传更小的答案。
- **不受影响**：objective 题在读取设置前直接判定；special judge 的 checker 输出上限仍固定 4 KiB；时间/内存限制、测试点数量、checker 大小、题包 zip/解压上限均未改变。
- **持久化字段**：`updated_by` 记录最后修改者的用户 ID，`updated_at` 记录 UTC 时间；PUT 与审计在同一事务内，审计失败会回滚设置更新。

**在线代码工作台与在线运行（2026-12-20）**

- **入口与兼容**：题目详情页对非客观题同时提供「在线编写」与「提交代码」：前者进入 `/problems/:id/workspace` LeetCode 式工作台，后者保留 `/problems/:id/submit` 原简单提交页（仅一个代码框 + 语言/AI + 提交）。两个入口都保留 `contestId` 与题目 ID；客观题仍使用原答案表单；正式提交继续调用现有 `POST /api/submissions`，并携带 `contestId`，不改动正式提交 API、统计、成就、Rating 与比赛排名。当前现有 Contest 模型没有语言限制字段，在线运行语言集合与正式提交一致（c/cpp/python3/java/go）。
- **接口**：

| 方法 | 路径 | 说明 |
| ---- | ---- | ---- |
| POST | `/api/problems/:id/runs` | 登录用户创建在线运行；body `{language, code, mode, stdin?, contestId?}`，mode 为 `custom` 或 `sample`；返回 201 `{id, status}` |
| GET | `/api/runs/:id` | 仅运行者本人可读取详情（含 `sourceCode`、`stdin`、`result`、`errorMessage`）；他人返回 40400；`Cache-Control: private, no-store` |
| GET | `/api/runs` | 当前用户运行历史分页列表；支持 `problemId`、`contestId`、`page`、`page_size`（上限 50） |
| GET | `/api/runs/stream` | SSE；Redis 频道 `kapoj:code_runs`，事件只含 `{"runId": id}`，前端收到后回查本人详情 |

- **服务端校验与权限**：创建时依次校验身份、题目访问权限（含比赛进行中/报名/题目归属/题目锁定与隐藏题规则）、语言（拒绝 `answer`）、代码非空且 ≤64 KiB、运行模式、标准输入与可选 `expectedOutput` 各 ≤64 KiB（sample 模式忽略并清空 stdin/expectedOutput）、题目题型（仅 traditional；special/interactive/objective 返回 40001；`RunSupport` 接口为后续 checker/交互协议预留）、sample 模式必须有公开样例；随后执行独立 Redis 冷却（`kapoj:code_run:cool:<userID>`，`KAPOJ_CODE_RUN_COOLDOWN` 默认 2s，超限 42907）、单用户并发上限（默认 1，超限 42907）与全局 pending 排队上限（默认 32，超限 42908）。创建事务使用 PostgreSQL advisory lock 串行化限额检查；新建前会清理当前用户超过 10 分钟 pending / 15 分钟 judging 的卡死记录。入队失败时运行记录标记 `system_error` 并发布事件。
- **数据与安全**：独立 `code_runs` 表（见 §3.3）；记录来源代码、语言、模式、stdin、状态、结果 JSON、错误信息、耗时/内存与时间戳。Judge 仅读取 `code_runs` 与 `problems` 的公开元数据（`type/time_limit_ms/memory_limit_mb/samples_json`），**从不查询 `problem_testcases` 或隐藏测试数据存储文件**；sample 模式全部公开样例逐一执行并使用现有 `verdict.Compare`，custom 模式只执行用户输入并返回 stdout/stderr/耗时/内存。在线运行不写 `submissions`，不更新题目计数、活跃度、金币/成就/Rating/榜单。
- **Judge 复用与隔离**：新增 Asynq 任务类型 `judge:code-run`，payload `{"codeRunId": id}`，独立队列 `code-run`（与正式评测 `judge` 队列分开）与独立 worker pool（`KAPOJ_JUDGE_CODE_RUN_CONCURRENCY` 默认 1，范围 1–4），复用现有 `sandbox.Compile` / `Run` / `RunBatch` 与同一套 Docker 沙盒安全参数（无网络、CPU/内存/pids/只读文件系统/tmpfs/超时/输出上限/清理残留进程），不复制 Docker 执行代码。编译失败 `compile_error`；运行错误 `runtime_error`；TLE/MLE/输出超限/样例比对失败沿用现有判定；自定义运行填写 `expected_output` 时使用现有 `verdict.Compare` 与 stdout 比对，不一致判 `wrong_answer`（消息「答案错误」），留空时仅执行并返回输出；基础设施错误由 Asynq 重试，耗尽后 `system_error`，不误判为用户代码错误。在线运行单次输出上限 64 KiB（stderr 4 KiB，编译信息 64 KiB）；公开样例期望输出更大时上限升至期望输出 +1 KiB，最高 256 KiB。
- **清理任务**：定时任务 `code_run.cleanup`（每日 04:30 Asia/Shanghai，可在后台定时任务中调整/手动执行）失败超时 pending/judging 记录并删除超过 7 天的终态运行记录。
- **前端工作台（LeetCode 式布局，2026-12-20）**：`WorkspaceView.vue`（路由 `/problems/:id/workspace`）保持单一大组件实现（不拆分子组件），布局参考 LeetCode 题目页：顶部工作台栏包含返回题目/比赛、题目标题、难度/比赛/限制信息与「运行 / 运行样例 / 提交」；桌面端左右分栏，左栏为「题目描述 / 官方题解 / 解题思路 / 提交记录」页签（后三者跳转现有页面）与独立滚动的题面/输入输出/样例/数据范围/提示；右栏上方为 Code 头部（语言选择、AI 工具、设置、全屏）与 CodeMirror 编辑器，下方为可拖拽高度且默认折叠的「测试用例 / 测试结果」面板（独立描边按钮「展开测试用例 / 折叠测试用例」控制）（标准输入、可选预期输出、公开样例快捷填入、运行结果、标准输出/错误、期望/实际输出对比、编译信息、逐样例对比与运行历史弹窗）；自定义运行填写预期输出后自动比对并显示期望输出与实际输出。左右宽度（默认 44%）与右栏测试面板高度（默认 240px）可拖动调整，全屏编辑（Esc 退出）铺满视口并隐藏左栏；移动端（≤900px）提供「题目 / 代码」Tab 切换，测试面板位于代码区下方。运行中状态由 SSE + 轮询兜底刷新。CodeMirror 复用现有 `CodeEditor.vue`，支持语法高亮、自动缩进、行号、括号匹配、代码折叠、查找替换、字体大小（12–24px）、深/浅主题与自动保存开关（设置按用户保存在 localStorage）。运行按钮与正式提交按钮分离；非 traditional 题型禁用在线运行并提示仍可正式提交。
- **前端草稿**：沿用现有 localStorage 方案，按 `userId` + 练习/比赛作用域 + 题目 + 语言隔离（`kapoj:code:u:<userId>:...`；无用户上下文时保留旧 key 兼容）；用户切换不会读到其他账号草稿。

**Codex 提示词（代码测评沙盒）**

```text
你是一名评测系统专家，请为 kapOJ 实现「代码测评沙盒与评测服务」。

要求：
1. 使用 Docker 作为隔离沙盒，支持 C/C++（gcc/g++）、Python3、Java（OpenJDK）、Go 四种语言的编译与运行。
2. 评测服务为独立 Go 进程，使用 Asynq 从 Redis 队列消费评测任务。
3. 每个评测任务流程：
   - 读取提交记录（含 code、language、problem_id）与题目测试数据
   - 编译（如需要），编译失败判定 compile_error，返回编译器错误信息
   - 对每个测试样例：在 Docker 容器内运行程序，输入重定向，限制 CPU 时间、内存、输出大小，禁用网络
   - 比对 stdout 与期望输出（忽略行尾空白），判定 AC/WA/TLE/MLE/RE
   - 汇总结果写回 submissions 表，更新题目的 submit_count / accept_count
4. 实现判题状态枚举与状态机；记录每个样例的耗时与内存峰值。
5. 安全要求：沙盒禁用网络、限制进程数、设置只读文件系统（除必要目录）、防止 fork bomb 与超时僵尸进程。
6. 提供评测服务、Dockerfile 与 docker-compose 集成。
7. 验收标准：四类语言简单题目均能正确判题，TLE/MLE/RE/WA/AC/CE 六类结果可复现。

请输出完整代码、Dockerfile、docker-compose 配置与测试用例。
```

---

### 4.3 题库与题目模块

**功能需求**

- 题目 CRUD：创建、修改、删除（仅题目管理员及以上）。
- 题目信息：名称、编号、类型、标签、时间限制、内存限制；描述/输入输出格式/样例用 Markdown 编辑。
- 题目类型：传统题（traditional）、特判题（special）、交互题（interactive）。
- 题目页面右侧展示：题目提示、解题思路、解题代码、提交统计、关联比赛。
- 支持按标签、难度、关键词筛选与分页。
- 已有提交记录的题目不做物理删除，只能下线（`is_public=false`）。

**关键接口**

| 方法   | 路径                     | 说明                                   |
| ------ | ------------------------ | -------------------------------------- |
| GET    | /problems                | 题目列表（筛选/分页）                  |
| POST   | /problems                | 创建题目（管理员）                     |
| GET    | /problems/:id            | 题目详情                               |
| PUT    | /problems/:id            | 更新题目（管理员）                     |
| DELETE | /problems/:id            | 删除题目（管理员）；有提交记录时仅下线 |
| GET    | /problems/:id/statistics | 提交统计                               |
| POST   | /problems/:id/runs       | 在线运行自定义输入或公开样例（登录；不创建提交） |
| GET    | /runs/:id                | 在线运行详情（仅本人）                 |
| GET    | /runs                    | 当前用户在线运行历史（分页）           |
| GET    | /problems/:id/testcases  | 测试点列表（管理员）                   |
| POST   | /problems/:id/testcases  | 上传测试点（管理员，multipart）        |
| PUT    | /problems/:id/testcases/:tid | 修改分数或样例标记（管理员）       |
| POST   | /problems/:id/testcases/reorder | 调整测试点顺序（管理员）        |
| DELETE | /problems/:id/testcases/:tid | 删除测试点（管理员）               |
| POST   | /problems/:id/checker    | 上传特判 checker（管理员，仅特判题）   |
| GET    | /problems/:id/official-solution          | 官方题解访问视图（价格/访问状态/是否可编辑可购买；有权限时返回正文） |
| PUT    | /problems/:id/official-solution          | 保存官方题解说明/代码/价格（创建者或 super） |
| POST   | /problems/:id/official-solution/purchase | 金币解锁官方题解（幂等） |
| GET    | /problems/:id/solutions                  | 解题思路帖子分页列表 |
| POST   | /problems/:id/solutions                  | 发布帖子（登录） |
| GET    | /problems/:id/solutions/:postId          | 帖子详情 + 回复 |
| PUT/DELETE | /problems/:id/solutions/:postId       | 编辑/删除帖子（作者或管理员） |
| POST/DELETE | /problems/:id/solutions/:postId/like | 点赞/取消赞（登录；自赞 40001） |
| POST   | /problems/:id/solutions/:postId/replies  | 回复帖子（登录） |
| PUT/DELETE | /problems/:id/solutions/:postId/replies/:replyId | 编辑/删除回复（作者或管理员） |

**实现状态（M1-A）**

- 后端题目 CRUD、测试数据管理、checker 上传与前端题目列表、详情、编辑页、测评记录页、CodeMirror 6 提交页均已完成；提交、评测与 SSE 实时刷新已在 M1-B/M1-C 交付。
- 权限（RBAC-C）：`POST /problems` 需要 `problem.create`；`PUT /problems/:id` 需要 `problem.update`，修改 `isPublic`（公开/下线）额外要求 `problem.publish`（仅 `problem.update` 不能发布/下线）；`DELETE` 需要 `problem.delete`；测试点与排序需要 `problem.testcase.manage`；checker 上传需要 `problem.checker.manage`。`super_admin` 总是放行。未公开题目对无 `problem.view_hidden` 者返回 40400，与不存在一致；`contest_admin` 不因比赛管理权限看到隐藏题。
- 创建时忽略 `isPublic`，新题一律未公开；发布需至少 1 个测试点，特判题还需已上传 checker；公开题目不能删除最后一个测试点。发布校验与删除保护都在题目行锁事务内完成，并发删除测试点不会让公开题目变成 0 个测试点。
- **更新是整体替换**：`PUT /problems/:id` 必须提交全部可编辑字段；未提交的字符串/数组会清空，`isPublic` 缺省为 `false`（即下线）。前端编辑页会先加载完整题目再提交。题目创建/更新的 JSON 请求体上限为 6 MiB。
- 难度为整数 **1–100**（`1–20` 入门、`21–40` 普及、`41–60` 提高、`61–80` 省选、`81–100` NOI），存储、API、筛选、题包与前端显示统一使用精确分；旧数据 1–5 迁移为 10/30/50/70/90。详见下方「题目难度 1–100、平台 AI 模型与定时任务」。
- 列表筛选：`keyword` 同时匹配标题与 slug（不区分大小写、按字面量匹配，`%`/`_` 不作通配符）；`tag` 精确匹配整个标签；`difficulty` 精确匹配（兼容旧链接）；`difficultyMin`/`difficultyMax` 为 1–100 范围筛选；`includeHidden` 需要 `problem.view_hidden` 权限（需携带 bearer token）。
- 题解可见性：`solutionMd`、`solutionCode`、`checkerUploaded`、`createdBy` 返回给拥有题目管理权限（`problem.update`/`problem.delete`/`problem.publish`/`problem.testcase.manage`/`problem.checker.manage` 任一）的用户，或本人已在该题有 `accepted` 提交的普通用户；`problem.view_hidden` 只放开题面，不放开题解；`hintMd` 对所有人生效。
- 交互题允许创建与存储，M1 不参与评测；提交时的拒绝逻辑在 M1-B。
- 前端使用 md-editor-v3 编辑与渲染 Markdown，渲染结果统一经 `sanitize-html` 净化；KaTeX 与 highlight.js 使用本地实例，不加载 CDN 资源。
- 关联比赛：M2 之前详情页显示「比赛功能将在 M2 上线」。

**实现状态（题目资源区、官方题解与解题思路论坛，2026-11-07）**

- 详情页右侧的 Tabs 改为四个可点击资源卡片：官方题解、解题思路、提交统计、关联比赛；提示单独放在题面下方。右侧卡片均为整块 `RouterLink`，移动端全宽纵向排列。
- 官方题解：内容沿用 `solution_md`/`solution_code`；`PUT /problems/:id` 不再写入这两列，`ProblemInput`/`ProblemUpdateInput` 已移除 solution 字段；官方题解 `PUT /problems/:id/official-solution` 是唯一写入口，避免整体替换清空题解。`ProblemDetail` 始终返回 `solutionPriceCoins`（用于卡片显示「免费/金币 N」）。
  - 访问状态六态：`creator`（创建者/super）、`accepted`（已通过）、`purchased`（已解锁）、`free`（价格 0，游客也可看）、`locked`（登录未通过/未购买）、`guest`（游客且价格 >0）；正文只在 creator/accepted/purchased/free 返回。
  - 编辑仅创建者或 super；价格 0–1,000,000，说明 ≤50,000 字符，代码 ≤65,536 字节。
  - 购买：价格 0/已通过/创建者/super/已解锁不扣费；否则事务内写 `problem_solution_unlocks` + `gamification.SpendCoinsTx` 扣金币与流水，余额不足（40001）整体回滚；重复购买幂等不重复扣费。解锁永久有效，改价不影响已解锁用户。
  - 隐藏题：无 `problem.view_hidden`/super 返回 404，不沿用比赛参与者题面 fallback。
- 解题思路论坛：帖子列表（`created_at DESC, id DESC`，分页 20）/详情/回复（`created_at ASC`，上限 500）；游客可读，写操作要求登录。标题 1–100 字、帖子正文 1–50,000 字、回复 1–10,000 字；作者可编辑/删除自己的内容，题目创建者或 `problem.update` 管理员可删除他人帖子/回复（`canEdit`/`canDelete` 由后端按 viewer 计算）；删除为软删除，删除帖子后其回复整体不可见。M4-3 起帖子列表/详情返回 `likeCount`/`likedByMe`，登录用户可点赞/取消赞（自赞 40001、隐藏题 404），删除帖子会清理点赞与共享项，详见 4.8。
- 关联比赛：`GET /api/contests?problemId=<正整数>` 返回包含该题且当前用户可见的比赛（公开 OR 本人已报名 OR `contest.view_hidden`/super 联合可见性，不复用 `mine=true` 的互斥语义）；无参数保持原行为。
- 提交统计页复用 `GET /problems/:id/statistics`。

**实现状态（Phase B：题库权限、附件、测试数据与导入，2026-11-14）**

- 权限：新增 `problem.manage_all`（管理全部题目）与内置角色 `problem_author`（出题人）。出题人可创建、编辑、发布、下线、删除自己的题目并管理测试数据/checker；未持有 `problem.manage_all` 时服务端按 `created_by` 做 ownership 校验，他人隐藏题返回 404。`content_admin` 拥有 `problem.manage_all`；Seed 升到 v2，仅迁移新权限/新角色，不恢复管理员删除的旧授权。
- 列表：`GET /api/problems?scope=public|mine|all&includeHidden=`。`mine` 只返回自己的题（默认包含隐藏题），`all` 需要 `problem.manage_all`；出题人通过 `includeHidden=true` 只能看到自己的隐藏题。题目详情新增 `canEdit`，前端题库页按权限显示范围切换与隐藏开关。
- 附件：新增 `problem_attachments`（`attachment`/`statement_image`）与 `GET/POST/DELETE /problems/:id/attachments`、`GET /problems/:id/assets/:aid`、`POST /problems/:id/assets`。普通附件 20 MiB、题面图片 5 MiB，单个题目最多 50 个附件；测试数据仍为私有，不会混入附件列表。编辑器支持粘贴/选择图片后上传并插入 Markdown；新建题目需先保存再上传。
- 测试数据在线编辑：新增 `GET/PUT /problems/:id/testcases/:tid/content` 与 `POST /problems/:id/testcases/online`；单文件上限 2 MiB，允许空输入/输出；更新先写新文件，DB 成功后删除旧文件。
- 批量上传：`POST /problems/:id/testcases/batch`（multipart `files`，1–100 对）按 basename 配对 `.in` + `.out`/`.ans`，同名 `.out` 优先；任意一对不完整则整批失败并清理文件。
- 导入：`POST /problems/import/hydro` 支持 `.in/.ans`、同名 `.out` 优先、`conflictPolicy=ask|skip|overwrite`、`overwriteSlugs`/`skipSlugs`；覆盖保留数字 ID/创建者/提交统计，替换题面与测试数据并强制下线；无权限覆盖他人题目返回 failed。

**实现状态（评测设置接入测试数据上传/导入，2026-11-21）**

- 单个测试点上传（`POST /problems/:id/testcases`）的输入/输出分别使用 `max_input_file_bytes`/`max_output_file_bytes`；批量上传（`POST /problems/:id/testcases/batch`）单文件同上限，批次输入+输出总量使用 `max_batch_total_bytes`；Hydro/kapOJ 题包导入的单文件使用输入/输出上限，单题测试数据总量使用 `max_problem_total_bytes`。错误文案会显示当前配置值（如“输入文件不能超过 1 MiB”）。
- 上传限制在每个操作开始时读取一次，单个请求内保持一致；provider 缺失或读取失败时回退改造前的默认值（16/16/200/200 MiB），上传继续可用并记录 warn。
- 请求体分组：JSON 1 MiB；题目创建/更新与内联测试点 6 MiB；checker/附件/题面图片等 `uploads` 组 40 MiB；单个测试点上传与批量上传使用 `imports` 组，路由组外层硬上限 **2 GiB + 16 MiB**。Hydro/kapOJ 题包导入也挂在该组，但 handler 在解析 multipart 前按当前题包设置将请求体限制为 **题包设置 + 16 MiB**（默认 200 MiB + 16 MiB ≈ 216 MiB；题包设置调到 2 GiB 时才到 2 GiB + 16 MiB）。外层上限只防超大请求，实际生效的是后台配置值。
- 未改变：内联测试点在线编辑仍固定 2 MiB/文件；checker 仍 256 KiB；附件仍 20 MiB、题面图片 5 MiB；每批 1–100 对、题包题数/条目/单题测试点数量上限不变；题包 zip 大小与解压上限仍由 `/admin/site` →「题库导入」的 `problem_import_settings` 控制，不迁移到评测设置。
- 已有测试数据不追溯校验；调低限制只拦截之后的上传/导入。

**实现状态（题目难度 1–100、平台 AI 模型与定时任务，2026-11-18）**

- 数据模型：`problems` 增加 `difficulty`（1–100，默认 50）、`difficulty_prior`、`difficulty_prior_source`（`ai/default/migrated/manual/import`）、`difficulty_auto`（默认 true）、`difficulty_source`（`ai/default/pass_rate/manual/migrated/import`）、`difficulty_reason`、`difficulty_updated_at`；新增 `problem_difficulty_history`（旧分/新分/先验/来源/样本/通过率/目标分/置信度/运行 ID/操作者）。迁移把旧 1–5 映射为 10/30/50/70/90；`source=HydroOJ` 且旧值为 1 的题目映射为 50（Hydro 的 1 只是默认值）。
- 展示与筛选：五档颜色保留，标签显示精确分（如 `62 · 省选`）；题库支持 `difficultyMin`/`difficultyMax` 范围筛选；旧 `?difficulty=3` 仍按精确 3 筛选，不做档位映射。
- 创建/编辑：`POST/PUT /api/problems` 接收 `difficulty`（1–100）与可选 `difficultyAuto`。创建时缺省自动：AI 可用则同步初评，否则回退 `default_score`（默认 50）；`difficultyAuto=false` 直接采用人工分值并锁定。编辑时未提交 `difficultyAuto` 表示分值不变保留原状态、分值变化视为人工锁定。自动题每天可被任务调整，锁定题不扫描、不写历史。
- 公式：`p0 = 1 - (prior-1)/99`、`p_hat = (a + m*p0)/(n + m)`、`target = 1 + 99*(1-p_hat)^gamma`，四舍五入并 clamp 到 1–100；`n`/`a` 为统计窗口内去重终端用户数/其中 AC 用户数，`m=prior_strength`（默认 10）、`gamma` 默认 1.5（可调 1.0–3.0）、`min_sample` 默认 10、每日 `max_step` 默认 5、窗口默认 365 天、默认排除比赛提交。一键立即重算直接移动到目标分。
- AI：新增平台级 `ai_platform_models`（显示名、OpenAI 兼容 `baseUrl`、模型名、AES-256-GCM 加密 token、启停、连通性测试），`ai_settings.platform_model_id` 记录当前选择；只服务系统任务，不影响用户自带 key 的 AI 功能。密钥轮换重加密平台 token；重置清空 token 与选择但保留模型元数据。
- 定时任务：新增 `scheduled_jobs`/`scheduled_job_runs` 与 Asynq `jobs` 队列；本期注册 `problem.difficulty.recalculate`（默认 `0 3 * * *`、`Asia/Shanghai`、启用），支持启停、cron/时区、立即执行、运行历史与进度；同一 job 同时最多一个 `queued/running` run；运行中的 run 通过心跳续期，启动时与每个调度周期（15 分钟无心跳）清理超时 run 并释放占用。
- API：`POST /api/problems/:id/difficulty/assess`（`problem.update`，AI 重评，不改 `difficultyAuto`）、`GET /api/problems/:id/difficulty/history`（`problem.update`）、`GET/PUT /api/admin/difficulty/settings`、`PUT /api/admin/jobs/:key`、`POST /api/admin/jobs/:key/run`、`GET /api/admin/jobs/:key/runs`、`GET /api/admin/job-runs[/:id]`（均需 `system.jobs.manage`）、`GET/POST/PUT/DELETE /api/admin/ai/models[/:id]`、`POST /api/admin/ai/models/:id/test`、`PUT /api/admin/ai/platform-model`（均需 `ai.settings.manage`）。OpenAPI 与 `apps/web/src/api/schema.d.ts` 已同步。
- 题包与 Hydro：kapOJ 导出同时写 legacy `difficulty`（1–5 档位）与 `difficultyScore`（1–100）、`difficultyScale="1-100"`；导入优先精确分，旧包按 1–5 映射；Hydro 导入默认 50、`prior_source=default`、`source=import`、自动，并按题写 `source=import` 历史。详见 §7 与 `docs/题库批量管理与题包.md`。

**Codex 提示词（题库与题目）**

```text
你是一名全栈工程师，请为 kapOJ 实现「题库与题目」模块。

技术栈：Go + Gin + GORM + PostgreSQL 后端，Vue3 + Element Plus + md-editor-v3 前端。

请完成：
1. 数据模型 Problem：id、title、slug（唯一）、statement_md、input_format_md、output_format_md、samples_json、hint_md、solution_md、solution_code、type（traditional/special/interactive）、tags_json、difficulty、time_limit_ms、memory_limit_mb、is_public、source、submit_count、accept_count、created_by、created_at、updated_at。
2. 后端接口：
   - GET /problems：支持 keyword、tag、difficulty 筛选与分页
   - POST /problems：创建（仅题目管理员，校验 slug 唯一）
   - GET /problems/:id：详情（题目描述 Markdown + 统计）
   - PUT /problems/:id：更新
   - DELETE /problems/:id：有提交记录时仅下线，否则删除（级联删除测试数据）
3. 前端：题目列表页（搜索/标签/难度筛选）、题目详情页（左侧 Markdown 渲染题目，右侧 Tab：提示/思路/解题代码/提交统计/关联比赛）、题目编辑页（Markdown 编辑器）。
4. 验收标准：管理员可完整增删改查题目，Markdown 正确渲染，筛选分页正常。

请输出完整代码与类型定义。
```

---

### 4.4 比赛模块

**功能需求**

- 比赛 CRUD 与克隆。
- 设置：比赛时间、赛制（ICPC / IOI / OI）、题目、报名用户、是否计 Rating、是否公开、访问密码。
- ICPC 风格榜单：实时排名、题目通过情况、罚时计算。
- 赛时保护：比赛进行中，其他选手的代码和测评详情不可见，只显示通过与否。
- 计入 Rating 的比赛（`is_rated=true`）在结束后触发 Rating 结算，规则见 5.5。
- 公告功能：比赛内发布公告，用于题目勘误。
- 赛制规则：
  - **ICPC**：按通过题数降序，其次总罚时升序。单题罚时 = 首次 AC 用时（分钟）+ 首次 AC 之前的未通过提交次数 × 20 分钟；未通过的题不计罚时。
  - **IOI**：每题多次提交取最高分，总分排名。
  - **OI**：仅赛时可见分数，赛后统一评测并公布。

**实现状态（M2-A）**

- 后端已完成比赛 CRUD、克隆、比赛题目整体替换、报名（open/password/invite）、报名用户列表、公告 CRUD。
- 权限（RBAC-C）：`POST /contests` 与克隆需要 `contest.create`；`PUT` 需要 `contest.update`；`DELETE` 需要 `contest.delete`；报名用户列表需要 `contest.participant.read`；公告写需要 `contest.announcement.manage`；非公开比赛、开赛前题目与榜单读取需要 `contest.view_hidden`。非公开比赛对非报名者且无 `contest.view_hidden` 者返回 40400；`super_admin` 总是放行。
- 密码与邀请码只存 bcrypt 哈希；响应 DTO 不包含哈希；日志只记录请求路径与状态。
- 比赛状态由服务器时间计算为 `upcoming`/`running`/`ended`；`is_rated` 在开赛后冻结（再修改返回 40001），Rating 结算在 M4-A 实现（见 5.5）。
- 比赛题目最多 26 题，`displayId` 为 A–Z 且同一比赛唯一；更新时整体替换题目列表。
- 克隆复制比赛配置、密码/邀请码哈希与题目，不复制报名与公告；可覆盖标题/起止时间。
- 比赛提交、赛时保护、三种榜单与前端页面在 M2-B/M2-C。

**实现状态（M2-B）**

- 比赛提交复用 M1 提交/评测管线：`POST /submissions` 带 `contestId`，校验比赛存在、`[start,end)`、报名状态、题目归属；拥有 `contest.update` 者可跳过报名用于测试。
- 赛时保护覆盖列表与详情：进行中且非本人/非管理员时，只保留状态与语言，代码、错误信息、测试点详情、耗时、内存、得分全部隐藏；本人/管理员/比赛结束后完整可见。
- `GET /contests/:id/ranklist`：
  - ICPC：通过题数降序、总罚时升序（首次 AC 分钟 + 首次 AC 前未通过次数 × 20），并列同名次，包含 0 提交报名者。
  - IOI：每题取最高分，总分降序。
  - OI：计分同 IOI；赛时非管理员只返回本人行（`selfOnly=true`），管理员和赛后返回完整榜单。
- 比赛开始后不能修改开始时间、赛制或整体替换题目列表；已有比赛提交时删除比赛返回 40001；榜单只统计比赛时间窗内且报名之后的提交。
- 实时刷新复用 M1 的 submission SSE：前端收到事件后重新拉取当前榜单。
- Rating 结算已在 M4-A 完成（见下方与 5.5）。

**实现状态（M4-A）**

- 每场 `is_rated=true` 且 `end_time` 已过的比赛由后台扫描器自动结算；结算使用 PostgreSQL 全局 advisory lock 串行、评测宽限与 `rating_history` 唯一约束保证幂等。
- 比赛开始后不允许修改 `isRated`；`rating_settled_at` 只由结算事务写入，管理员整体更新不会覆盖已写入的结算标记；克隆比赛会清空该标记。
- ICPC 榜单补齐内部字段 `LastSubmissionAt`（不返回 API），记录报名用户在比赛窗口内最后一次已判（非 `pending`/`judging`）提交时间，用于判断是否参与 Rating；0 次已判提交者不参与。

**实现状态（M2-C）**

- 前端完成比赛列表（公开/我报名的、关键词/赛制/状态筛选、分页、管理员新建/编辑/克隆/删除）、比赛详情（服务端时间校准倒计时、报名、题目入口、公告、榜单）、比赛编辑页（题目整体替换、密码/邀请码留空保留、Markdown 描述）。
- 比赛提交页/在线代码工作台接受 `contestId` 查询参数，并在页面显示“比赛提交”、返回比赛链接；草稿按用户与“练习/比赛”作用域隔离。在线运行带 `contestId` 时同样校验比赛进行中、报名状态与题目归属，正式提交仍走原 `POST /submissions`。
- 榜单通过 SSE 自动刷新；OI 赛时显示“仅本人成绩”提示。
- 榜单选手列展示装备称号与徽章（`IdentityShowcase`，小尺寸），空装备不渲染占位；窄屏下选手信息纵向排列，表格可横向滚动。
- 比赛列表 `mine=true` 仅返回当前登录用户已报名的比赛（含非公开比赛），`registered` 字段用于显示已报名状态；游客使用 `mine=true` 返回 40001。

**实现状态（比赛模块 UI/UX 美化，2026-12-16）**

- 前端比赛模块按 `比赛页面美化.md` 完成 Modern Competitive Arena 视觉升级，未修改任何后端 API、数据库结构、权限判断、报名规则、SSE 或 Rating 逻辑。
- 比赛列表页：页头 + 真实概览统计（复用 spotlight 三次状态查询返回的 `total` 计算全部/进行中/即将开始/已结束，无新增接口请求）+ 横向筛选栏（关键词搜索、赛制、状态、只看我报名、包含非公开比赛、筛选/重置）+ 比赛卡片网格 + 分页；卡片展示状态、赛制、公开性、标题、起止时间、题目/人数、Rated/练习、报名方式、进入比赛与管理员编辑/克隆/删除（删除保留二次确认）；加载使用 Skeleton，空状态带清空筛选入口。
- 比赛卡片增强（2026-12-16 迭代）：进行中/已报名比赛成为整行焦点主卡；卡片左侧按状态显示信号色带，赛制标签按 ICPC/IOI/OI 分色；时间改为开始—结束时间轴；进行中显示真实赛程进度条与剩余时间，即将开始显示实时倒计时（复用列表页单一 1 秒时钟，不额外创建定时器）；公开性/报名方式/Rated 合并到次级信息行，主入口按状态使用主要/描边样式；同时保持亮暗主题、`prefers-reduced-motion` 与移动端无横向溢出。
- 比赛详情页：`ContestHero` 信息面板展示面包屑、状态、赛制、公开状态、报名状态、标题、服务端时间校准的 `ContestCountdown`（格式为“距离比赛开始/距离比赛结束 + 天/小时/分/秒”，阶段切换触发原有刷新，卸载清理定时器）、开始/结束时间、参赛人数、赛制与权限化操作；比赛说明独立卡片，空描述不渲染；题目/榜单/公告/查重 Tab 优化为细线品牌色指示器。
- 题目列表：`ContestProblemList` / `ContestProblemRow` 展示字母编号徽章、可点击标题、时间/内存限制标签、分数、赛后本场统计/个人状态与提交/题库操作；保留 `contestId` 查询参数、赛后锁定/未公开处理与全部权限判断。
- 排行榜：`ContestRanklist` 增加标题与实时状态、前三名领奖台卡片（仅使用真实榜单前三行，selfOnly 时不展示）、金/银/铜排名标识；继续复用 `UserIdentityName` 展示称号/徽章/Rating 等级，保留 ICPC 通过/罚时、IOI/OI 总分与 OI 赛时自阅保护提示，SSE 刷新沿用既有逻辑。
- 公告：`ContestAnnouncementCard` 消息卡片样式，保留 Markdown 渲染、管理员发布/编辑/删除与空状态。
- 统一使用 `tokens.css` 语义变量适配暗色/亮色主题；桌面/平板/手机响应式布局，移动端无页面级横向溢出；所有新增动画带 `prefers-reduced-motion` 降级。
- 状态文案统一：`upcoming` 显示为「即将开始」（`utils/contest.ts` 的 `CONTEST_STATUSES` 标签由「未开始」调整）。

**实现状态（M2-B）— 测评记录**

- 比赛进行中，非本人/非管理员查看他人比赛提交时，列表与详情均隐藏代码、错误信息、测试点详情、耗时、内存、得分；比赛结束后恢复。
- 用户报名前（例如比赛管理员测试）产生的比赛提交不计入正式榜单。

**实现状态（比赛代码查重 ✅，2026-11-16）**

- 仅比赛结束后可用，权限复用 `contest.update`；所有读代码/结果接口都强制「比赛已结束 + 管理员」双门禁，非管理员或未结束比赛返回 403/400。
- 算法为 Go 原生 token + Winnowing（`winnowing-v1`）：k=20、w=10、最小有效 token=80、最小共享 fingerprint=5；只比较同一题目、同一语言的代码提交，排除客观题、空代码、过短代码、非报名用户与比赛窗口外提交；同一用户不互相比对；每对按 `(created_at, id)` 认定较早者为原提交。
- 每题一个 Asynq `similarity` 任务入队，队列并发 1、任务超时 10 分钟、最多重试 1 次；同一题已有 `queued`/`running` run 时直接复用，不重复入队。入队使用与 HTTP 请求分离的 5 秒上下文；入队失败会把该 run 置为 `failed`（中文提示 + `finished_at`）并让 API 返回错误，不会留下活跃假任务。
- 稳定性：服务启动后每分钟扫描一次，将超过 15 分钟仍未完成的 `queued` 与 `running` run 置为 `failed` 并写 `finished_at`（running 以 `started_at`、queued 以 `created_at` 为基准），避免 worker 崩溃后永久占用该题的活跃槽位。
- 单题提交上限 1000：创建 run 之前先按与查重相同的参赛者/时间窗/非客观题条件计数，超限返回中文 400 校验错误且不创建任何 run；引擎内部仍保留 1000 上限作为防御。
- 七个接口（全部要求登录、`contest.update` 且比赛已结束）：

  | 方法 | 路径 | 用途 |
  | --- | --- | --- |
  | GET | `/api/contests/:id/similarity/overview` | 题目、阈值、最近一次 run 状态 |
  | PUT | `/api/contests/:id/similarity/problems/:problemId` | 保存阈值/模板设置 |
  | POST | `/api/contests/:id/similarity/runs` | 计算单题或全部题目 |
  | GET | `/api/contests/:id/similarity/runs/:runId` | 查询任务状态 |
  | GET | `/api/contests/:id/similarity/matches` | 分页查询最新结果 |
  | GET | `/api/contests/:id/similarity/matches/:matchId` | 左右代码对照详情 |
  | GET | `/api/contests/:id/similarity/export.csv` | 导出 CSV（UTF-8 BOM、防公式注入） |

- 前端：比赛详情页在比赛结束且拥有 `contest.update` 时显示「查重」Tab；面板包含题目设置表、单题/全部计算、结果列表、题目筛选、分页、CSV 导出与代码详情 Dialog；结果区和 CSV 均标注「相似度仅代表代码相似，疑似抄袭需人工复核」。
- 批量写入：`ReplaceMatches` 在同一事务内按 500 行一批插入，避免 4000+ 匹配对超过 PostgreSQL 绑定参数上限。
- 已知运维注意：结果依赖原 `submissions` 行仍存在；删除比赛/提交会使其历史 match 的详情查询失败（当前不提供跨比赛迁移）；`similarity` 队列与主 API 共用 Redis，Redis 不可用时启动查重会返回入队错误；超时扫描与任务最长执行时间（10 分钟）之间以 15 分钟为界，极端慢查询仍可能被下一次扫描绕过，需要管理员重新计算。

**Codex 提示词（比赛）**

```text
你是一名 OJ 系统专家，请为 kapOJ 实现「比赛」模块。

技术栈：Go + Gin + GORM + PostgreSQL + Redis 后端，Vue3 + ECharts 前端。

请完成：
1. 数据模型：Contest、ContestProblem、ContestParticipant、Announcement（字段见开发文档第 3.4 节）。
2. 后端接口：
   - 比赛 CRUD：GET/POST/PUT/DELETE /contests（比赛管理员）
   - POST /contests/:id/clone：克隆比赛（复制题目与配置）
   - POST /contests/:id/register：报名（含密码校验/邀请码）
   - GET /contests/:id/ranklist：榜单（支持 ICPC/IOI/OI 三种赛制实时计算）
   - 公告 CRUD：GET/POST/PUT/DELETE /contests/:id/announcements
3. 榜单计算：
   - ICPC：按 AC 题数降序、总罚时升序；单题罚时 = 首次 AC 用时 + 首次 AC 之前的未通过次数 × 20min
   - IOI：每题取多次提交最高分，按总分降序
   - OI：赛时仅本人可见成绩，赛后统一公布
4. 前端：比赛列表、比赛详情（倒计时、题目列表、提交、公告）、实时榜单页（ECharts 排名变化）。
5. 验收标准：可创建/克隆比赛，三种赛制榜单计算正确，公告可发布，比赛倒计时与访问控制生效。

请输出完整代码、榜单算法实现与类型定义。
```

---

### 4.5 学习路线模块

**功能需求**

- 学习路线 CRUD：官方路线由题目管理员/超级管理员维护；任意登录用户可创建默认私有的自定义路线，作者可公开，管理员可下架/删除违规公开路线（无审核队列）。
- 路线内包含按算法组织的题目，呈树状结构（算法模块 → 阶段 → 题目）。
- 用户按阶段挑战，完成部分算法后可解锁下一个算法模块。
- 点亮分支结构，点进每个算法模块可查看题目清单。
- 数据完整性：被活跃路线引用的题目不能下线/删除；已完成节点锁存，不因改题回退。

**关键设计**

- 节点模型：`learning_path_nodes` 支持 `parent_id` 自关联，形成树；父节点必须属于同一路线，不允许自环/成环，最大深度 8 层。
- 可见性：官方与公开自定义路线对所有人可见；私有自定义路线仅作者与拥有 `learning_path.admin.read` 或 `learning_path.official.manage` 者可见；`is_active=false`（软删除）路线需要 `learning_path.admin.read` 或 `learning_path.official.manage` 才可见/恢复。无权限与不存在统一返回 40400。
- 权限（RBAC-C）：创建路线需登录；编辑/删除路线与节点仅作者或拥有 `learning_path.official.manage` 者；官方路线仅拥有 `learning_path.official.manage` 者可写；`learning_path.admin.read` 只读查看全部/下架/完整题目 ID，不参与写授权。`is_official` 仅创建时由拥有 `learning_path.official.manage` 者设置、创建后不可修改（拥有该权限者也不能提升自定义路线为官方），`is_active` 仅拥有 `learning_path.official.manage` 者可设置，`is_official=true` 强制公开。
- 节点内容：题目 1–50 道、不重复且必须存在；公开题、自己的隐藏题或管理员选择的隐藏题均可引用；`required_count` 为 1–题目数，默认题目数；仅叶子节点可删除，有子节点返回 40001。
- 路线级一键隐藏：`POST /learning-paths/:id/hide-problems` 将路线全部引用题目中当前用户创建且仍公开的题目设为隐藏；只要路线包含他人题目就整体拒绝，不做部分隐藏。隐藏只影响题库公开列表，路线内仍按访问权限展示。
- 排序：作者编辑页不再提供路线/节点排序；后台学习路线管理提供路线同级上移/下移，节点排序弹窗提供节点同级上移/下移。
- 封面：`POST/DELETE /learning-paths/:id/cover` 与公开 `GET`；外链 `cover_url` 和上传 `cover_key` 并存，展示时上传优先；上传大小上限由后台「外观」设置 `cover_max_bytes` 控制（默认 2 MiB，范围 1–20 MiB），PNG/JPEG/WebP/GIF。
- 实现差异：付费路线不再要求引用隐藏题，也不再阻止题目被付费路线引用时公开；`problem.LearningGuard.IsProblemInPaidPath` 已移除，付费仅控制路线树访问。公开题在未购买时仍可直接从题库访问。
- 解锁规则：节点只有在父节点完成后才可挑战；节点完成 = 通过其 `required_count` 道题（默认为节点内全部题目）。根节点默认解锁。进度由服务端根据 AC 计算，不接受客户端上报。
- 前端桌面端使用自定义**星形链状图**可视化：根节点位于中心（多根围绕内环），子节点按子树权重沿放射角度扇区向外形成链状分支；所有节点默认完整适配容器、无左右滚动，支持鼠标滚轮以光标为中心缩放、拖动画布平移与重置适配；小比例时隐藏文字标签并在放大后恢复。移动端切换为纵向列表树。结构是树而非 DAG，每个节点只有一个父节点。

**实现状态（M4-2B）**

- 已完成 `learning_paths`、`learning_path_nodes`、`user_learning_progress` 模型/迁移与 OpenAPI/前端类型。
- 已交付官方/自定义权限、私有/公开/下架可见性、路线 CRUD、软删除/恢复校验、节点 CRUD、父节点/环/深度/题目/`required_count` 校验与叶子删除限制。
- 服务端进度（`learning.Service.EvaluateUser`）：按用户在节点题目集合中去重 AC 的题数计算 `solved_count`，`solved_count >= required_count` 即完成；根节点默认 `active`，子节点仅在父节点 `completed` 后 `active`、否则 `locked`；已完成节点锁存（改题/提高 `required_count` 不回退已完成用户，`solved_count` 保留完成时的值，未完成节点按新配置重算）；游客（`userID<=0`）为 no-op，不写进度；只处理用户可见的活跃路线。`GET /learning-paths` 与 `GET /learning-paths/:id/tree` 对登录用户读取前先 `EvaluateUser`，`solvedCount/status/myCompletedCount` 均为服务端值；游客树根 `active`、其余 `locked`、`solvedCount=0`、无进度行。树对有权访问者返回所有引用题目摘要（含隐藏题）；非作者且无学习路线管理/只读权限者只能看到存在的题目 `problemIds`，作者、拥有 `learning_path.admin.read` 或 `learning_path.official.manage` 者额外保留缺失题目 ID 供编辑。
- AC 事件（`learning.Service.HandleGameEvent`）：只处理 `submission.accepted`，重新 `EvaluateUser` 该用户；`gamequeue.NewChain` 在 `main.go` 中把 gamification 与 learning 组合为同一个 Asynq handler，依次调用、任一失败返回错误触发重试，二者幂等。
- 题目下线守卫（`problem.LearningGuard`/`WithLearningGuard`，router 注入 `learning.Service`）：`IsProblemInActivePath` 判断题目是否被任一活跃路线节点引用；`Update` 将 `is_public` 由 true 改为 false 与 `Delete` 物理删除前检查，命中返回 40001「题目被学习路线引用，不能下线/删除」；移除引用节点后允许下线/删除。路线级一键隐藏走专用接口，不受此守卫阻挡，但要求题目全部属于当前用户。

**实现状态（M4-2C，前端已完成）**

- 学习路线前端四页已交付，复用 `AppPageHeader`/`AppSurface`/`AppFormField`/`MarkdownView`/`MarkdownEditor` 与 PrimeVue 4 组件，不新增 UI 依赖；权限全部以 `auth.can`/后端返回为准，前端不自行推导。
- 路由与页面：
  - `/learning-paths`（`LearningPathListView`，公开）：官方/公开自定义路线卡片，筛选「全部/官方/自定义/我创建的」（游客隐藏“我创建的”），登录用户显示“新建路线”；卡片展示标题、作者、`已完成 myCompletedCount / nodeCount 节点`、官方/公开/私有标签；作者或 `learning_path.official.manage` 显示“编辑”入口。
  - `/learning-paths/:id`（`LearningPathDetailView`，公开）：桌面端使用星形链状图画布与题目叶片，右侧节点卷宗显示描述、节点进度和题目链接；画布默认 fit 一屏且无横向滚动，支持滚轮缩放、拖动平移、缩放按钮/百分比与重置适配，缩放较小时自动隐藏节点文字标签；移动端使用纵向树，节点卷宗内联显示；题目摘要 `solved` 表示当前用户是否已通过题目。游客根 `active`、其余 `locked`；私有/下架路线返回 40400 时显示“学习路线不存在或无权查看”。
  - `/learning-paths/new`、`/learning-paths/:id/edit`（`LearningPathEditView`，`requiresAuth`）：路线表单（标题/描述/封面外链或上传/公开，官方开关仅创建时且 `learning_path.official.manage` 可见并强制公开；封面预览为方形小圆角）+ 节点 `TreeTable`（添加根/子节点、编辑、删除叶子；有子节点删除禁用）；作者页不显示路线/节点排序；`LearningNodeDialog` 校验标题 1–100、描述 ≤50,000、题目 1–50 去重、`requiredCount` 1–题目数、父节点同路线不可成环；路线页提供「一键隐藏本路线题目」。
  - `/admin/learning-paths`（`AdminLearningPathsView`，`learning_path.official.manage` 可写 / `learning_path.admin.read` 只读）：`DataTable` 管理全部路线（含 `includeInactive`），列标题/类型/可见性/状态/作者/节点数/我的完成/更新时间/操作；`official.manage` 可新建官方、编辑、下架（软删除）/恢复、路线同级上移/下移、打开节点排序弹窗；`admin.read` 只读不显示写按钮。
- 状态语义：`learningStatusLabel`（`已完成`/`进行中`/`未解锁`）、`learningStatusSeverity`（`success`/`info`/`secondary`）、`nodeProgressPercent`（required≤0 时 0）、`learningPathVisibilityLabel`（`官方`/`公开`/`私有`）集中在 `utils/learning.ts`，列表/树/编辑/管理页复用。
- 导航：主侧栏“学习路线”（`pi pi-sitemap`）与 `AdminNav` 内容组“学习路线”（同权限）已接入。
- 移动端：列表卡片 `<=640px` 单列；路线详情在 `<=899px` 使用纵向树与内联卷宗，375px 下无页面横向滚动；节点编辑器仍使用 `TreeTable`，对话框宽度 `min(94vw, 640px)`；无 CDN 请求。
- 验证：前端测试/lint/build 通过；真实浏览器 E2E 覆盖官方/自定义路线、进度重算、完成锁存、私有/公开可见性、下架/恢复、节点编辑与 375px 布局，见 `apps/web/e2e/learning-paths.spec.ts`。

**Codex 提示词（学习路线）**

```text
你是一名全栈工程师，请为 kapOJ 实现「学习路线」模块。

技术栈：Go + Gin + GORM + PostgreSQL 后端，Vue3 + PrimeVue 4 前端（学习路线详情使用自定义算法树，节点编辑器使用 TreeTable）。

请完成：
1. 数据模型：LearningPath（含 is_official/is_public/is_active/created_by）、LearningPathNode（含 parent_id 自关联）、UserLearningProgress。
2. 后端接口：
   - 学习路线 CRUD：GET/POST/PUT/DELETE /learning-paths（创建登录；编辑/删除作者或管理员；官方路线仅管理员）
   - 节点 CRUD：POST/PUT/DELETE /learning-paths/:id/nodes...
   - GET /learning-paths/:id/tree：返回完整树结构（节点 + 关联题目 + 用户完成状态）
   - 进度由服务端根据 AC 事件自动计算，不接受客户端上报（防止作弊）；前端只读取树结构与进度
3. 解锁逻辑：节点仅在父节点完成后可挑战；节点完成条件为通过 required_count 道题（默认为该节点全部题目）。
4. 前端：学习路线列表、树状路线详情页（分支可点亮、已完成/进行中/未解锁状态、点击节点查看题目清单）。
5. 验收标准：可创建树状路线，节点按父级依赖解锁，进度正确持久化，前端树状结构正确展示。

请输出完整代码与类型定义。
```

---

### 4.6 测评记录模块

**功能需求**

- 查看全平台所有用户的测评记录，动态刷新。
- 支持按题目 ID、比赛 ID、语言、提交状态、用户 ID、用户昵称筛选。
- 比赛进行中，其他选手的代码和测评详情不可见（与 4.4 赛时保护一致）。
- 单条记录展示：提交者、题目、状态、耗时、内存、语言、时间。

**实现状态（M2-B）**：比赛进行中，其他用户的比赛提交在列表与详情中隐藏代码、错误信息、测试点详情、耗时、内存与得分，只保留状态和语言；本人、管理员和比赛结束后完整可见。OI 赛时非管理员榜单只返回本人行。

**公开身份展示（M3 已完成，2026-11-14 调整）**：`GET /submissions`、`GET /submissions/:id` 与 `GET /contests/:id/ranklist` 的每一行返回提交者/选手的 `equippedBadges`（数组，最多 `KAPOJ_MAX_EQUIPPED_BADGES` 个）与 `equippedTitle`（无装备时为 null），按页批量查询避免 N+1，已装备但后来下线的徽章/称号仍展示。测评记录、排行榜、比赛榜单、个人主页等公开身份位置统一使用 `UserIdentityName` 渲染为“【称号】昵称 + 徽章”：称号在昵称前并带全角括号，徽章在昵称后；无称号时不显示括号，空装备时不显示占位。

**Codex 提示词（测评记录）**

```text
你是一名全栈工程师，请为 kapOJ 实现「测评记录」模块。

技术栈：Go + Gin + GORM + PostgreSQL + Redis（用于发布订阅/SSE）后端，Vue3 + Element Plus 前端。

请完成：
1. 后端接口 GET /submissions：支持分页与多条件筛选（problemId、contestId、language、status、userId、nickname）。比赛进行中，非本人的代码和测评详情不返回（见 4.4 赛时保护）。
2. 动态刷新：使用 SSE（Server-Sent Events）或 WebSocket，在评测状态变化时向前端推送最新提交。
3. 前端：测评记录列表页（筛选栏 + 表格 + 实时刷新 + 状态彩色标签）。
4. 验收标准：可按所有维度筛选，评测完成后列表自动更新，状态显示正确。

请输出完整代码与类型定义。
```

**实现状态（M1-C）**

- 接口：`GET /submissions`（公开，分页 + problemId/contestId/language/status/userId/nickname 筛选）、`GET /submissions/:id`（公开，返回代码与逐测试点结果）、`GET /submissions/stream`（SSE，事件只含 `{"submissionId": id}`）。
- 排序为提交 id 倒序；`contestId=0` 表示练习提交，`contestId>0` 表示指定比赛。比赛提交在 M2 赛时保护完成前，非本人/非管理员只返回 `codeHidden=true`，不返回代码、错误信息与测试点详情。
- 隐藏题目：公开列表只显示 `problems.is_public=true` 的提交（登录用户额外可看到自己的提交）；他人隐藏题的提交列表/详情需要 `problem.view_hidden`，其他用户返回 40400；`contest_admin` 不因比赛管理权限看到隐藏题。比赛进行中他人提交的代码/成绩/测试点需要 `submission.view_live_contest` 才可查看（本人、赛后恢复）。
- 昵称为不区分大小写的模糊匹配，按字面量转义 `%`/`_`；非法 status/language/负 id 返回 40001。
- Web 在创建提交（pending）与入队失败（system_error）、judge 在领取任务（judging）与写入终态后，都会向 Redis 频道 `kapoj:submissions` 发布 submission id；Web 端 SSE 订阅该频道，连接建立时立即发送注释行、每 15 秒 keep-alive，浏览器断线由 EventSource 自动重连。前端在 `onopen` 补拉一次并每 30 秒兜底刷新，避免 Redis/网络短暂中断造成列表长期停留在旧状态。
- 前端：`/submissions` 记录页（筛选、分页、状态彩色标签、详情抽屉、SSE 自动刷新）；`/problems/:id/submit` 保留原简单代码框提交页（CodeMirror 6 + 语言/AI + 正式提交），`/problems/:id/workspace` 提供 LeetCode 式在线工作台（题目描述 + CodeMirror 6、自定义输入/公开样例运行、测试面板、运行历史；代码改动 500ms 防抖写入按用户/作用域/题目/语言隔离的本地草稿，存储异常不影响提交；正式提交后跳转测评记录）；题目详情页在本人 AC 后显示「解题思路」「解题代码」。
- CodeMirror 6 使用本地打包的语言包，不访问 CDN；提交页路由异步加载编辑器，避免影响首屏体积。

---

### 4.7 平台管理后台与 RBAC

**功能需求**

- 把固定 `users.role` 枚举升级为可配置的「多角色 + 全局权限」体系：权限码按资源分组，账号可拥有多个角色，权限取并集。
- 权限变更实时生效：后端每次管理请求都按用户 ID 查询用户状态、角色与权限，不把权限写入 JWT，也不使用权限缓存。
- 统一 `/admin` 管理后台：仪表盘、用户管理、角色权限、审计日志；现有题目/比赛/游戏化页面先迁移权限判断并沿用入口。
- 兼容迁移现有 `super_admin` / `problem_admin` / `contest_admin` 账号；`users.role` 与 JWT role 保留为 legacy/展示字段，自 RBAC-C 起不再参与任何管理授权，只用于展示。

**权限目录（45 个权限码，稳定不可改名；以 `rbac.AllPermissions()` 为准）**

| 分组 | 权限码 |
|------|--------|
| 管理后台 | `admin.dashboard.view`、`admin.audit.view`、`system.settings.manage`、`system.backup.manage`、`system.jobs.manage` |
| 用户与角色 | `user.read`、`user.update`、`user.ban`、`user.coins.adjust`、`user.roles.assign`、`role.read`、`role.create`、`role.update`、`role.delete`、`role.permissions.update` |
| 题库 | `problem.view_hidden`、`problem.create`、`problem.update`、`problem.delete`、`problem.publish`、`problem.testcase.manage`、`problem.checker.manage`、`problem.manage_all` |
| 测评记录 | `submission.view_live_contest`、`submission.rejudge` |
| 比赛 | `contest.view_hidden`、`contest.create`、`contest.update`、`contest.delete`、`contest.participant.read`、`contest.announcement.manage` |
| 游戏化 | `gamification.task.manage`、`gamification.badge.manage`、`gamification.title.manage`、`gamification.config.manage` |
| 学习路线 | `learning_path.official.manage`、`learning_path.admin.read` |
| Rating | `rating.settings.manage` |
| AI | `ai.settings.manage` |
| Agent | `agent.manage` |
| 证书 | `certificate.manage` |
| 站点/邮件 | `site.settings.manage`、`mail.settings.manage` |
| 游客 | `guest.growth.view` |

> `rating.settings.manage`（第 35 个权限码，M4-4 新增，分组「Rating」）用于管理 Rating 衰减与赛季重置设置；默认只授予 `super_admin`（super 绕过），不自动授予 `content_admin`。修改设置写审计 action=`rating.settings.manage`、target=`rating_settings`。
>
> `ai.settings.manage`（第 36 个权限码，AI 管理开关新增，分组「AI」）用于启用/关闭平台 AI 功能；默认只授予 `super_admin`（super 绕过），不自动授予 `content_admin`。修改设置写审计 action=`ai.settings.manage`、target=`ai_settings`。开关语义见 §6.6。
>
> `certificate.manage`（第 37 个权限码，M5-7 证书认证新增，分组「证书」）用于审核证书认证与维护证书类型；默认只授予 `super_admin`（super 绕过），不自动授予 `content_admin`。审核写审计 action=`certificate.manage`、target=`certificate`，类型 CRUD 写审计 target=`certificate_type`。语义见 §5.6。
>
> `agent.manage`（第 41 个权限码，Agent 擂台新增，分组「Agent」）用于查看 Agent 列表、停用/恢复与重置 Rating；默认只授予 `super_admin`，不自动授予其他内置角色。管理写操作审计 action=`agent.manage`、target=`agent`。语义见 §6.10。
>
> Phase B（2026-11-14）新增 `problem.manage_all`（分组「题库」）与内置角色 `problem_author`（出题人）；`content_admin` 增加 `problem.manage_all`。未持有 `problem.manage_all` 的题目管理权限按题目 `created_by` 限制为本人题目。后续新增 `submission.rejudge`、`system.backup.manage`、`system.jobs.manage`、`site.settings.manage`、`mail.settings.manage`、`guest.growth.view` 与 `agent.manage`；权限目录总数以 `rbac.AllPermissions()`（当前 45）为准。
>
> `system.settings.manage`（既有权限码，分组「管理后台」）自 2026-11-21 起用于“系统 → 评测设置”页面与 `GET/PUT /api/admin/judge/settings`；不新增权限码，默认仅 `super_admin` 可用，写审计 action=`system.settings.manage`、target=`judge_settings`。

**内置角色（9 个，均由首次 Seed 创建，`is_system=true`）**

| code | 名称 | 权限 |
|------|------|------|
| `super_admin` | 超级管理员 | 绕过所有权限检查；不写 `role_permissions` 行，不可删除/不可改权限 |
| `content_admin` | 内容管理员 | `admin.dashboard.view` + 全部 `problem.*` + `submission.rejudge` + `learning_path.official.manage`、`learning_path.admin.read` |
| `problem_author` | 出题人 | `problem.create/update/publish/delete`、`problem.testcase.manage`、`problem.checker.manage`；仅能操作本人题目 |
| `contest_admin` | 比赛管理员 | `admin.dashboard.view` + 全部 `contest.*` + `submission.view_live_contest`、`submission.rejudge` |
| `gamification_admin` | 游戏化管理员 | `admin.dashboard.view` + 全部 `gamification.*` |
| `user_admin` | 用户管理员 | `admin.dashboard.view` + `user.read/update/ban/coins.adjust` + `role.read` |
| `security_admin` | 安全管理员 | `admin.dashboard.view`、`admin.audit.view`、`user.read`、全部 `role.*`、`user.roles.assign` |
| `auditor` | 审计员 | `admin.dashboard.view`、`admin.audit.view`、`user.read`、`role.read` |
| `guest` | 游客 | 默认无权限；仅管理员可配置 `guest.growth.view`，不可分配给普通用户 |

> 系统角色保护（不可删除、code/name 不可改、`super_admin` 不可改权限）由 RBAC-B 实现；RBAC-A 只负责创建内置角色。

**旧角色映射（仅首次 Seed）**

| `users.role` | RBAC 角色 |
|--------------|-----------|
| `super_admin` | `super_admin` |
| `problem_admin` | `content_admin` |
| `contest_admin` | `contest_admin` |
| `user` | 不分配管理角色 |

**实现状态（RBAC-A、RBAC-B、RBAC-C 与 RBAC-D 已完成，2026-11-06/07）**

- 已建表：`roles`、`permissions`、`role_permissions`、`user_roles`、`admin_audit_logs`、`rbac_meta`；唯一索引见 3.1。`admin_audit_logs` 的审计写入由 RBAC-B（敏感操作，事务内）与 RBAC-C（内容管理，best-effort）完成。
- 权限目录与内置角色定义在 `apps/server/internal/rbac/catalog.go`；测试锁定权限数量/唯一性与内置角色权限集合，名称/描述/分组仅校验非空，不锁定具体中文文案。
- 启动时在 `db.Migrate` 之后执行 `rbac.Seed`：
  - 仅当 `rbac_meta.seed_version` 不存在时执行完整 seed：插入权限目录、内置角色、内置角色权限（`super_admin` 除外）、按 `users.role` 映射旧账号，最后写入 `seed_version=1`。
  - 后续启动只按 code 自动补齐缺失的权限目录与内置角色（已有行不变），**不会重新添加管理员已删除的 `role_permissions`，也不会重新映射旧角色**；`seed_version` 小于当前版本时同样只补齐目录/角色并更新版本，不会新增或恢复任何角色权限授权。给内置角色新增初始权限必须走显式数据迁移，不能依赖 seed。
  - 映射使用 `ON CONFLICT (user_id, role_id) DO NOTHING`，重复启动不会产生重复关联。
- `rbac.Service.Access(ctx, userID)` 实时读取数据库：用户不存在/非 active 返回 `ErrNotFound`/`ErrInactive`；角色按 code 排序；多角色权限取并集；`super_admin` 设置 `IsSuper=true`。没有缓存。
- `RequirePermission` / `RequireAnyPermission` 语义：未登录 401；解析失败、封禁或无权限 403；super 绕过；通过后 `*rbac.Access` 写入 context，可用 `CurrentAccess` 读取。
- `/users/me` 已返回 `roles`/`permissions`/`isSuperAdmin`；OpenAPI 与前端类型同步更新。登录/注册响应中三个字段默认为空数组/false。

**RBAC-B 管理接口（全部使用 `RequirePermission`，super 绕过但仍写审计）**

| 方法 | 路径 | 权限码 | 说明 |
|------|------|--------|------|
| GET | `/api/admin/stats` | `admin.dashboard.view` | 用户/题目/比赛/提交/角色计数、近 7 天活动趋势 `activityTrend`（每日访问 IP/登录次数/提交次数，含当天按日期升序补 0）、访问 IP Top 5 `topIps`、IP 归属省 Top 5 `topProvinces`；super 或 `admin.audit.view` 附带最近 10 条审计 |
| GET | `/api/admin/system` | `admin.dashboard.view` | 部署服务器 CPU/内存/磁盘/负载/运行时长；有限 cgroup 内存限制优先，不可用指标为 `null`，结果缓存 5 秒 |
| GET | `/api/admin/audit` | `admin.audit.view` | 审计日志分页/筛选（actorId/action/targetType/from/to） |
| GET | `/api/admin/permissions` | `role.read` | 权限目录（按分组与排序） |
| GET | `/api/admin/roles` | `role.read` | 角色列表（含权限、用户数） |
| POST | `/api/admin/roles` | `role.create` | 创建自定义角色 |
| PUT | `/api/admin/roles/:id` | `role.update` | 改名称/描述；系统角色 code/name 不可改 |
| DELETE | `/api/admin/roles/:id` | `role.delete` | 删除自定义角色；系统角色 40001 |
| PUT | `/api/admin/roles/:id/permissions` | `role.permissions.update` | 整体替换权限；`super_admin` 不可改 |
| GET | `/api/admin/users` | `user.read` | 用户列表（keyword/status/roleId 筛选与分页） |
| GET | `/api/admin/users/:id` | `user.read` | 用户详情（含角色、isSuperAdmin） |
| PUT | `/api/admin/users/:id` | `user.update` | 编辑昵称/简介/头像链接 |
| PUT | `/api/admin/users/:id/roles` | `user.roles.assign` | 整体替换用户角色 |
| POST | `/api/admin/users/:id/ban` | `user.ban` | 封禁 |
| POST | `/api/admin/users/:id/unban` | `user.ban` | 解封 |
| GET | `/api/admin/rating/settings` | `rating.settings.manage` | Rating 衰减/赛季设置 + 当前赛季与下次重置（M4-4） |
| PUT | `/api/admin/rating/settings` | `rating.settings.manage` | 整体更新 Rating 设置；校验范围；写审计（M4-4） |
| GET | `/api/admin/ai/settings` | `ai.settings.manage` | AI 开关与密钥配置状态 `{enabled,keyConfigured,updatedAt}`（AI 管理开关） |
| PUT | `/api/admin/ai/settings` | `ai.settings.manage` | 启用/关闭 AI；无密钥时启用返回 40001；与审计同事务（AI 管理开关） |
| GET | `/api/admin/ai/key` | `ai.settings.manage` | AI 加密密钥状态 `{configured,source,masked,fingerprint}`（不含完整密钥） |
| POST | `/api/admin/ai/key/generate` | `ai.settings.manage` | 生成并轮换密钥；完整密钥仅一次性返回 |
| PUT | `/api/admin/ai/key` | `ai.settings.manage` | 手动填写密钥；已有密钥时轮换重加密 |
| GET | `/api/admin/judge/settings` | `system.settings.manage` | 评测输出与测试数据大小设置；首次读取懒创建默认行 |
| PUT | `/api/admin/judge/settings` | `system.settings.manage` | 整体更新设置；校验范围与字段关系；与审计同事务（评测设置） |

- **评测设置（2026-11-21）**：管理页 `/admin/judge`（导航“系统 → 评测设置”），只有 `system.settings.manage` 显示保存操作；默认仅 `super_admin` 拥有该权限。GET 返回 7 个字节字段与 `updatedAt`；PUT 为整行替换，请求中缺省的数字字段按 0 处理（客户端应提交全部 7 个字段），范围/关系错误返回 40001 中文文案。PUT 在更新事务内写审计 action=`system.settings.manage`、target=`judge_settings`、summary 含各字段 MiB 值，审计失败回滚。字段、默认值、范围、公式与生效时机见 §4.2「评测与测试数据大小设置」。
- **保护规则**：系统角色不可删除、code/name 不可改；`super_admin` 权限不可修改；只有 super 能授予/移除/封禁/解封 super；禁止封禁自己（40001）；禁止移除/封禁最后一个 active super（40001）。角色/权限变更、用户角色分配、封禁/解封、管理员编辑用户在同一事务内写审计，失败回滚。
- 自定义角色 code 创建后不可修改（`^[a-z][a-z0-9_]{2,63}$`），权限用 code 整体替换、重复去重、非法 code 返回 40001。
- `POST /api/admin/users/:id/coins`（`user.coins.adjust`）在 RBAC-C 迁移到 `adminapi`，调整与审计在同一事务内完成，审计失败回滚。

**RBAC-C 内容管理接口迁移（所有管理写接口与隐藏读取已迁移到权限码）**

- 题目：`problem.view_hidden`（隐藏题列表/详情/统计与隐藏题提交）、`problem.create`/`problem.update`/`problem.delete`、`problem.publish`（修改 `isPublic` 需 `problem.update` + `problem.publish`）、`problem.testcase.manage`、`problem.checker.manage`。`problem.Viewer` 拆 `CanViewHidden`/`CanViewSolution`，`problem.view_hidden` 只放开题面不放开题解。
- 比赛：`contest.view_hidden`（非公开/开赛前/榜单读取）、`contest.create`（含克隆）、`contest.update`、`contest.delete`、`contest.participant.read`、`contest.announcement.manage`。`contest.Viewer` 拆六个能力字段，`canManage` 由任一管理能力派生。
- 测评：`problem.view_hidden`（隐藏题提交）、`submission.view_live_contest`（赛时保护绕过）、`contest.update`（免报名比赛测试提交）。读取路由仍公开，`submission.Viewer` 拆 `CanViewHiddenProblems`/`CanViewLiveContest`/`CanManageContest`。
- 游戏化：任务/徽章/称号各用 `gamification.*.manage`（含 `includeInactive`）；系统成就只读，无管理权限与写接口；`gamification.config` 仍公开只读（`gamification.config.manage` 暂无写接口）。金币调整 → `user.coins.adjust`（事务内审计）。
- 学习路线：`learning_path.official.manage`（写/管理官方与任意路线、上下架/恢复/节点，保留内容管理员既有行为）、`learning_path.admin.read`（只读查看全部/下架/完整题目 ID，不参与写授权）；普通作者自定义路线规则保留。`learning.Viewer` 拆 `CanManageOfficial`/`CanViewAll`。
- 内容管理审计：题目/比赛/游戏化/学习路线写操作经 `AuditAdminAction` best-effort 写审计（仅 2xx 且 actor 拥有对应权限码时），action 为权限码，target type 为 `problem`/`contest`/`gamification_task`/`gamification_badge`/`gamification_title`/`learning_path`，仅记录 method/path/status/target，失败只记日志不阻断业务。
- **legacy role 不再授权**：RBAC-C 完成后，任何管理授权不再调用 `RequireRole` 或读取 `claims.Role`；`users.role`/JWT role 仅保留展示/兼容。
**RBAC-D 管理后台前端（2026-11-07）**

- 新增统一 `/admin` 管理壳 `AdminLayout.vue` 与 `AdminNav.vue`：独立于 `DefaultLayout`，桌面侧栏 + 移动 Drawer，菜单按权限过滤；`/admin` 父路由 `requiresAuth` + `anyPermission: ADMIN_ACCESS_PERMISSIONS`，子路由 `''`（概览）、`users`（`user.read`）、`roles`（`role.read`）、`audit`（`admin.audit.view`）、`gamification`（任一 `gamification.*.manage`）；系统组在具备对应权限时显示“评测设置”`/admin/judge`（`system.settings.manage`）。
- 新增仪表盘 `AdminDashboardView`（`admin.dashboard.view` 才请求 `/admin/stats`，`admin.audit.view` 才显示最近审计；概览还展示 `AdminActivityChart` 近 7 天平台活动曲线与 `AdminSystemStatus` 系统状态卡，后者每 10 秒轮询 `/admin/system`）、用户管理 `AdminUsersView`（编辑/角色/封禁/金币，动作按权限显隐）、角色权限矩阵 `AdminRolesView`（系统角色保护、`super_admin` 权限不可改）、审计日志 `AdminAuditView`（actor/action/targetType/日期筛选与分页）。
- **平台活动趋势（2026-12-16）**：迁移 `0011_platform_activity_metrics` 新增 `site_daily_visit_ips`（`visit_date` + `ip` 联合主键，按服务器本地日去重，`POST /api/site/visit` 记录 `c.ClientIP()`）并给 `user_login_days` 增加 `login_count`（默认 1，同用户同日重复登录在 `RecordLoginDay` 中累加）；迁移 `0012_site_daily_visit_counts` 为 `site_daily_visit_ips` 增加 `visit_count`（同日同 IP 重复访问累加，默认 1）。`GET /api/admin/stats` 返回 `activityTrend`：近 7 个服务器本地日历日（含当天，升序，缺失日期补 0），`visits` 为当日唯一访问 IP 数、`logins` 为 `SUM(login_count)`、`submissions` 按 `submissions.created_at` 的服务器本地日计数；同时返回 `topIps`（近 7 天按 `visit_count` 汇总的访问 IP Top 5，含归属省）与 `topProvinces`（按归属省汇总的访问次数 Top 5，含唯一 IP 数）。归属省由 `internal/ipregion` 对内置的 `ip2region` v4 中国 IPv4 省域精简数据（`ipregion/data/china_provinces_v4.bin`，228 KB）做本地二分查找得到，私有/本地地址标为「内网/本地」、非中国 IPv4 标为「海外/其他」、IPv6 标为「其他/未知」。前端 `components/admin/AdminActivityChart.vue` 使用原生 SVG 在系统状态卡上方绘制三条不同颜色曲线（访问 IP / 提交 / 登录），其下方新增 `components/admin/AdminVisitorTop.vue` 双卡片展示访问 IP Top 与 IP 归属省 Top，均支持亮暗主题、悬停提示、空状态、读屏数据与移动端自适应；访问 IP 仅从迁移上线后开始累计。
- 权限基础：`apps/web/src/permissions.ts` 定义全部前端权限码常量与 `ADMIN_ACCESS_PERMISSIONS`；`auth.can/canAny/isSuperAdmin`；路由 meta 改为 `permission`/`anyPermission`（移除 `roles`）；守卫未登录跳登录、无权限跳 `/forbidden`。
- 现有入口迁移：`AppNav`/`UserMenu` 的“管理后台”入口改为 `/admin`，显示条件 `auth.canAny(ADMIN_ACCESS_PERMISSIONS)`；题库/比赛/游戏化页面按钮与 tab 全部改用 `auth.can/canAny`；游戏化管理 `GamificationAdminView` 按三个 `gamification.*.manage` 权限生成 tab。
- 权限即时性：登录/注册/资料保存后刷新 `/users/me` 并保留 `roles/permissions/isSuperAdmin`；角色/权限变更后刷新页面或重新拉取 `/users/me` 即生效，后端仍实时校验。

**交付拆分**

| 阶段 | 内容 | 状态 |
|------|------|------|
| RBAC-A | 权限模型、目录、首次 Seed/旧角色映射、Access 解析、权限中间件、Me 权限字段（后端） | ✅ |
| RBAC-B | 角色 CRUD/权限矩阵、用户角色分配、封禁/解封、审计、仪表盘统计（后端） | ✅ |
| RBAC-C | 现有管理接口权限码迁移、Viewer 能力拆分、内容管理审计、回归测试 | ✅ |
| RBAC-D | AdminLayout、仪表盘/用户/角色/审计页面、`auth.can`、菜单/路由/按钮权限化、文档、HTTP 冒烟与浏览器 E2E | ✅ |

**Codex 提示词（RBAC 后端核心）**

```text
你是一名后端工程师，请为 kapOJ 实现细粒度 RBAC 的权限模型与中间件。

技术栈：Go + Gin + GORM + PostgreSQL。

请完成：
1. 数据模型：roles、permissions、role_permissions、user_roles、admin_audit_logs、rbac_meta（字段见 DEVELOPMENT.md 3.1）。
2. 权限目录按资源分组，权限码格式 domain.action；内置 super_admin/content_admin/contest_admin/gamification_admin/user_admin/security_admin/auditor 七个角色。
3. 启动时幂等 Seed：首次写入权限、角色、角色权限并按 users.role 映射旧账号；写 rbac_meta.seed_version；后续启动不恢复管理员删除的角色权限。
4. rbac.Service.Access 实时解析用户 active 状态、多角色权限并集与 super 标记；RequirePermission/RequireAnyPermission 未登录 401、无权限/封禁 403、super 绕过。
5. GET /users/me 返回 roles、permissions、isSuperAdmin；users.role 仅作 legacy 兼容展示（RBAC-C 起不再参与管理授权）。
6. 验收：多角色并集、封禁拒绝、权限变更后旧 token 立即生效、Seed 幂等且不恢复已删除权限。
```

---

### 4.8 社交互动模块

**实现状态（M4-3 ✅，2026-11-08）**

在解题思路论坛之上交付题解帖子点赞、用户关注、站内通知，并把论坛回复（评论）、点赞、关注接入活跃度与共享分。数据模型见 3.6（`problem_solution_post_likes`、`user_follows`、`notifications`），设计见 [`docs/superpowers/specs/2026-11-08-m4-3-social-design.md`](docs/superpowers/specs/2026-11-08-m4-3-social-design.md)。

**关键接口**

| 方法 | 路径 | 认证 | 说明 |
| ---- | ---- | ---- | ---- |
| POST/DELETE | /problems/:id/solutions/:postId/like | 登录 | 点赞/取消赞；返回 `{liked, likeCount}`；重复幂等；自赞 40001；隐藏题/不存在帖子 404 |
| POST/DELETE | /users/:id/follow | 登录 | 关注/取消关注；返回 `{following, followersCount}`；重复幂等；自己/不存在/非 active → 40001/404/40001 |
| GET | /users/:id/social | 可选 | `{followersCount, followingCount, isFollowing}`；游客 `isFollowing=false` |
| GET | /users/:id/followers?page=&page_size= | 可选 | 粉丝分页（公开用户摘要，按关注时间倒序、id 倒序） |
| GET | /users/:id/following?page=&page_size= | 可选 | 关注分页（同上） |
| GET | /notifications?page=&page_size= | 登录 | 自己的通知，`created_at DESC, id DESC` |
| GET | /notifications/unread-count | 登录 | `{count}` |
| POST | /notifications/:id/read | 登录 | 标记单条已读；非本人 404 |
| POST | /notifications/read-all | 登录 | 全部标记已读（幂等） |

**语义与规则**

- **点赞**：先复用讨论服务校验题目/帖子可见性（隐藏题/不存在 404），再点赞；自己赞自己的帖子返回 40001「不能点赞自己的帖子」且不产生点赞/通知/活跃度/共享分。事务内 `INSERT problem_solution_post_likes ... ON CONFLICT DO NOTHING` 判定是否新插入：插入成功则 `shared_items(type=solution)` upsert +1、给帖子作者写 `like:<actor>:<post>` 通知（作者 ≠ 点赞者）；提交后 best-effort 记点赞活跃度 +1 与共享榜版本递增。取消赞删除 like 并 `GREATEST(0, like_count-1)`，不写活跃度/通知。帖子列表/详情返回 `likeCount`/`likedByMe`（游客 false）。帖子软删除后清理该帖点赞与共享项（活动日志/通知保留）。
- **关注**：只能关注 active 用户、不能关注自己；首次关注事务内写 `follow:<actor>:<followee>` 通知 + best-effort 记活跃度 +2；取消关注删除关系，不扣活跃度/不删通知。公开 `social`/`followers`/`following` GET 对已存在但封禁/非 active 的用户仍返回计数/列表（与 `/users/:id/profile` 一致），只有写关注要求 active。用户摘要仅 `id/username/nickname/avatarUrl/rating`，不含 email。
- **通知**：类型 `solution_reply`（回复我的帖子）、`solution_like`（赞我的帖子）、`follow`（关注我）；`dedupe_key` 全局唯一分别为 `reply:<replyId>`、`like:<actor>:<post>`、`follow:<actor>:<followee>`，保证重复赞/关注/同一回复不重复通知。自己触发自己的动作不生成通知（自回复不通知，但回复活跃度仍计分）。回复通知在论坛回复创建成功后 best-effort 写入；点赞/关注通知在事务内写入。`link` 为站内相对路径（如 `/problems/1/solutions/9`、`/users/3`），通知标题由前端按 type 生成。通知只读自己；标记已读幂等；帖子软删除后通知保留。
- **活跃度**：回复 +3（`ref_type=solution_reply`/`ref_id=replyID`）、点赞 +1（`solution_post`/`postID`）、关注 +2（`user`/`followeeID`），每类每日上限 20；`activity_logs` 唯一约束 `(user_id, action, ref_type, ref_id)` 去重，取消赞/取消关注不扣分；写活跃度 best-effort，失败只日志不阻断主操作，成功写活跃度后递增活跃度榜缓存版本。
- **共享分**：题解帖子每获得 1 个赞，作者共享分 +5（`shared_items(type=solution)` upsert `like_count`）；取消赞扣回；帖子删除移除共享项并递增共享榜缓存版本。共享分公式 `20 * 比赛共享数 + 5 * 题解点赞数` 的第二项自此生效。
- **前端**：题解列表/详情点赞按钮（已赞高亮、乐观更新失败回滚 + Toast、游客跳登录）；用户主页关注按钮与粉丝/关注 Dialog（两个 Tab、分页、非本人且登录才显示关注）；`NotificationBell` 与 `/notifications` 页共用 `useNotificationsStore` 的未读数，点击单条通知或“全部已读”后角标立即减一/归零；铃铛保留 60 秒轮询兜底、卸载清理、点击进 `/notifications`；`/notifications` 页分页列表、点击标记已读并跳转 link、全部已读、空/错/载入态；路由 `notifications` 需登录，游客跳登录。不新增 UI 依赖（PrimeVue UI-32）。

---

## 5. 核心趣味功能模块

### 5.1 成就模块

**功能需求**

- 成就由代码定义，共 200 项，10 类 × 20 项；管理员不再创建、编辑或删除成就。
- 用户完成指标阈值后自动解锁并获得固定金币奖励；历史用户补齐并可追溯获得金币。
- 成就墙按分类、名称与解锁状态筛选，卡片展示分类图标、等级、奖励与单条进度。

**目录与奖励**

- 目录位于 `apps/server/internal/gamification/achievement_catalog.go`，ID 1–200、code 唯一；每项为单指标 + 阈值，`compare` 为 `gte` 或 `lte`。
- 等级奖励：铜 2 / 银 5 / 金 10 / 铂 20 / 钻 50 金币；分布为铜 52 / 银 49 / 金 52 / 铂 29 / 钻 18，总计 2,349 金币。
- 描述由指标标签、比较符与阈值自动生成；接口 `description` 字段即该文案。
- 分类与图标：启程与习惯 `pi pi-flag`、刷题里程碑 `pi pi-check-circle`、难度与题型 `pi pi-chart-line`、语言与代码 `pi pi-code`、提交与评测 `pi pi-bolt`、比赛与排名 `pi pi-trophy`、Rating 与赛季 `pi pi-star`、出题与社区 `pi pi-pencil`、学习与证书 `pi pi-book`、Agent/金币与陪伴 `pi pi-microchip-ai`。

**统计口径**

- 一次 `buildUserStats` 生成 `UserStats` 快照，约 12 条聚合查询；200 项全部内存比较，无 N+1。
- AC 题数、语言 AC、代码长度/内存/用时、作者题目/比赛、社区、学习、证书、Agent、金币与陪伴指标均排除 Agent 提交。
- `lte` 指标（名次、代码长度、最快用时等）无数据时 `available=false`、`current=null`，不会用 0 误解锁或显示 100%。
- 成就奖励写入 `coin_transactions`（`reason=achievement`、`ref_type=achievement_code`、`ref_id=成就 ID`），与解锁记录同一事务；`user_achievements(user_id, achievement_code)` 唯一约束保证只发一次。
- 评估最多 5 轮，让金币与陪伴亲密度奖励反馈到依赖指标；首轮之外没有新解锁即停止。

**接口与迁移**

- `GET /api/achievements`：游客返回 200 项目录、`available=false` 且 `current=null`；登录用户读取时先补算并返回进度。
- `GET /api/users/me/achievements`：登录用户成就列表。
- 不再提供 `POST/PUT/DELETE /api/achievements`，并删除权限码 `gamification.achievement.manage`。
- 迁移 0007：`user_achievements` 改为 `achievement_code`；`first-ac` → `solve.first`、`first-contest` → `contest.first`，其他旧 code 的解锁记录删除但金币保留；删除 `achievements` 表；新建回填断点表与 `submissions(user_id,status)` 索引。
- 历史回填在服务启动后运行，使用 advisory lock 防重入，按用户 id 分批；只评估成就，不执行任务/称号评估，`unlocked_at` 为回填时间。
- 前端 `/achievements`：200 项终端仪表卡片墙，全部/已解锁/未解锁 + 10 类下拉 + 名称搜索；卡片使用细描边、MONO code、等级色点、3px 进度轨与极简状态，等级颜色铜 `#cd7f32`、银 `#94a3b8`、金 `#eab308`、铂 `#38bdf8`、钻 `#c084fc`。管理后台游戏化只剩任务/徽章/称号三个 Tab。

### 5.2 任务模块

**功能需求**

- 管理员发布一系列题目任务；已完成过的用户无法再次领取。
- 用户完成任务后获得金币奖励。
- 金币是系统流通货币，可用于兑换称号、购买徽章等。

**关键规则**

- **领取**：任务在有效期内，且用户尚未领取过该任务。
- **完成**：用户对任务中的全部题目都获得 AC，即视为完成。完成后不可再次领取。
- **结算**：完成由 AC 事件自动触发并发放金币，无需用户手动提交。同一任务只结算一次（依靠唯一约束，见 2.4 幂等约定）。

**实现状态（M3-A 后端、M3-C 前端已完成）**

- 接口：`GET /tasks`（公开，可选登录；`includeInactive=true` 需要 `gamification.task.manage`）、`POST /tasks`、`PUT /tasks/:id`、`DELETE /tasks/:id`（`gamification.task.manage`）、`POST /tasks/:id/claim`（登录）。
- 题目为 1–20 个不重复的公开题目；奖励金币 0–1000000；`start_time < end_time`，领取要求 `start <= now < end`。
- 在领取窗口内重复领取返回当前记录（幂等）；任务已完成、未开始、已截止或已下线返回 40001；任务不存在返回 40400。
- 完成判定只统计 `claimed_at <= judged_at < end_time` 的去重 AC；领取前已 AC 的题目不计入。事件丢失时，读取任务大厅或登录/AC 事件会补算，`user_task_records` 行锁保证 `claimed → completed` 只发生一次，金币只发一次。
- 已有任一领取记录后冻结 `problem_ids_json` 与 `reward_coins`，只允许修改标题、描述、时间与上下架；软删除后已领取用户仍可在截止前完成并领奖。
- 展示状态：`upcoming`、`active`、`claimed`、`completed`、`expired`、`ended`、`inactive`；`expired` 只在读取时按时间计算，不写入数据库。
- 前端任务大厅（`/tasks`）已完成：任务卡片显示奖励、时间、题目数、状态与进度；登录后可领取，领取前二次确认，成功后刷新进度；已接入侧边栏「成长」子菜单。

**Codex 提示词（任务）**

```text
你是一名全栈工程师，请为 kapOJ 实现「任务」模块。

技术栈：Go + Gin + GORM + PostgreSQL 后端，Vue3 + Element Plus 前端。

请完成：
1. 数据模型：Task、UserTaskRecord（字段见开发文档第 3.5 节）。
2. 后端接口：
   - 任务 CRUD：GET/POST/PUT/DELETE /tasks（管理员）
   - GET /tasks：用户可见任务列表（含领取状态）
   - POST /tasks/:id/claim：领取任务（校验未领取、未过期、未完成过）
   - 完成由 AC 事件自动触发，发放金币（写入 coin_transactions），不提供手动完成接口
3. 规则：任务由多个 problem_ids 组成，用户需对全部题目获得 AC 才算完成；已完成该任务的用户不可再次领取。
4. 前端：任务大厅（任务卡片、金币奖励、领取/进度/完成状态）、我的任务。
5. 验收标准：未完成用户可领取并完成后获得金币，已完成用户无法重复领取。

请输出完整代码与类型定义。
```

---

### 5.3 徽章模块

**功能需求**

- 管理员上传徽章（图片 + 名称 + 价格），用户可购买。
- 节假日可上架特殊限量徽章。
- 用户装扮徽章后，在测评记录、排行榜、个人中心等处对所有用户可见。

**关键设计**

- 徽章购买走金币流水（`coin_transactions`），扣减用户 `coins`。
- 装扮：`user_badges.is_equipped`，每位用户最多装备 3 个徽章（上限可在系统配置中调整）。
- 公开接口需返回用户装备徽章列表，供测评记录、排行榜、个人中心展示。
- 限量库存：购买时在同一事务中对徽章行加锁（`SELECT ... FOR UPDATE`）再扣减 `stock`，避免超卖。

**实现状态（M3-B 后端、M3-C 前端已完成）**

- 接口：`GET /badges`（公开，可选登录；登录时含 `owned`/`equipped`；`includeInactive=true` 需要 `gamification.badge.manage`）、`POST /badges`、`PUT /badges/:id`、`DELETE /badges/:id`（`gamification.badge.manage`）、`POST /badges/:id/image`（`gamification.badge.manage`，multipart 字段 `file`）、`GET /badges/:id/image`（公开）、`POST /badges/:id/purchase|equip|unequip`（登录）、`GET /users/:id/badges`（公开）。
- 装备上限由 `KAPOJ_MAX_EQUIPPED_BADGES` 配置（1–10，默认 3）；装备前锁定用户行并重新统计，避免并发超限；已装备时重复装备、未装备时卸下均幂等成功。徽章显示大小由 `site_settings.badge_size` 配置（16–48 px，默认 22 px），通过 `GET /api/site` 的 `appearance.badgeSize` 下发，后台 `/admin/site` 的“外观”Tab 修改。
- 购买在同一事务内锁定徽章行与用户行，校验上架、未拥有、限量库存与余额，扣库存/扣金币/写 `coin_transactions`（`reason=badge_purchase`、`ref_type=badge`）/写 `user_badges`；已拥有、库存不足、余额不足或已下线返回 40001。
- 管理端更新在同一事务内锁定徽章行并只更新提交字段：`stock` 省略时保留当前库存（包括并发购买扣减），`imageUrl` 留空时保留现有图片，`isActive` 省略时保留上下架状态，避免覆盖并发购买、图片上传或软删除。
- 图片仅支持 PNG/JPEG/WebP/GIF 且不超过 2 MiB；保存为存储键 `badges/<id>`，`image_url` 写为 `/api/badges/<id>/image`，公开读取响应带 `Cache-Control: public, max-age=3600`。外链或文件缺失返回 40400。
- 软删除后已购买用户仍保留并展示；成就奖励徽章直接写入 `user_badges`，不占用商城库存。
- 前端徽章商城（`/shop/badges`）与装扮管理（`/appearance`）已完成：支持分类筛选、购买确认、余额/库存/拥有状态、装备与卸下，并在购买或装备后刷新用户余额；已接入侧边栏「成长」子菜单。

**Codex 提示词（徽章）**

```text
你是一名全栈工程师，请为 kapOJ 实现「徽章」模块。

技术栈：Go + Gin + GORM + PostgreSQL + MinIO（对象存储）后端，Vue3 + Element Plus 前端。

请完成：
1. 数据模型：Badge、UserBadge（字段见开发文档第 3.5 节）。
2. 图片上传：徽章图片上传到 MinIO，存储 URL；支持管理员上传。
3. 后端接口：
   - 徽章 CRUD：GET/POST/PUT/DELETE /badges（管理员）
   - GET /badges：徽章商城（含用户是否已拥有）
   - POST /badges/:id/purchase：购买（校验金币余额，扣款并写入流水）
   - POST /badges/:id/equip / unequip：装扮/取消装扮
   - GET /users/:id/badges：用户徽章（含装备中）
4. 前端：徽章商城（图片墙、价格、购买按钮）、个人中心装扮管理（装备/卸下）。
5. 公开展示：测评记录、排行榜、个人中心展示用户装备的徽章。
6. 验收标准：可上传/购买/装备徽章，金币正确扣减，公开页面正确展示装备徽章。

请输出完整代码与类型定义。
```

---

### 5.4 称号模块

**功能需求**

- 称号可由用户解锁后购买，购买后在用户中心装扮。
- 装扮后在测评记录、排行榜、个人中心等对所有用户可见。
- 解锁条件示例：Rating 达到某等级、AC 题数达到阈值、获得特定成就等。
- 同一用户同时只能装备 1 个称号，装备新称号时自动卸下原称号。

**实现状态（M3-B 后端、M3-C 前端已完成）**

- 接口：`GET /titles`（公开，可选登录；登录时含解锁/购买/装备状态与条件进度；`includeInactive=true` 需要 `gamification.title.manage`）、`POST /titles`、`PUT /titles/:id`、`DELETE /titles/:id`（`gamification.title.manage`）、`POST /titles/:id/purchase|equip|unequip`（登录）。
- 称号颜色：请求接受 `#RRGGBB` 或 `RRGGBB`，服务端统一规范化为 `#RRGGBB` 后保存；前台预览与列表使用同一规范化值。该修复解决 PrimeVue ColorPicker 在 `format="hex"` 下返回不带 `#` 的值导致无法保存的问题。
- 解锁条件：`rating`（当前 Rating ≥ 阈值）、`ac_count`（去重 AC 题目数 ≥ 阈值）、`achievement`（已解锁指定 code 的成就）；读取列表时先补算解锁，不扣金币。M4-A 已实现 Rating 结算，Rating 条件自然可达。
- 购买要求已解锁且未购买，在同一事务内扣金币、写 `coin_transactions`（`reason=title_purchase`、`ref_type=title`）并记录购买时间；已下线但已解锁的称号仍可购买。
- 装备要求已购买；同一事务内先卸下该用户全部称号，再装备目标称号，并发下始终最多 1 个；重复装备幂等成功。
- 软删除后已解锁/已购买记录保留，仍可在“我的称号”和装扮管理中查看、购买（若已解锁未购买）和装备。
- 前端称号商店（`/shop/titles`）与装扮管理已完成：显示解锁条件进度、未解锁/可购买/已购买/装备中状态、彩色名称，并支持购买、装备与卸下；已接入侧边栏「成长」子菜单。

**Codex 提示词（称号）**

```text
你是一名全栈工程师，请为 kapOJ 实现「称号」模块。

技术栈：Go + Gin + GORM + PostgreSQL 后端，Vue3 + Element Plus 前端。

请完成：
1. 数据模型：Title、UserTitle（字段见开发文档第 3.5 节）。
2. 解锁逻辑：称号有 unlock_condition_type（如 rating、ac_count、achievement）与 unlock_condition_json，满足条件后自动解锁；解锁后才能购买。
3. 后端接口：
   - 称号 CRUD：GET/POST/PUT/DELETE /titles（管理员）
   - GET /titles：称号列表（含解锁/购买状态）
   - POST /titles/:id/purchase：购买（校验已解锁 + 金币余额）
   - POST /titles/:id/equip / unequip：装扮/取消装扮
4. 前端：称号商店、个人中心装扮管理（显示称号颜色/样式）。
5. 公开展示：测评记录、排行榜、个人中心展示用户装备的称号。
6. 验收标准：达到条件自动解锁，解锁后可购买并装扮，公开页面正确展示。

请输出完整代码与类型定义。
```

---

### 5.5 排行榜模块

**功能需求**
排行榜分三个模块：

1. **用户比赛 Rating 排行榜**（默认）
   - 按比赛 Rating 排名，计算规则参考 Codeforces。
   - 按 Rating 分等级：灰名、绿名、青名、蓝名、紫名、橙名、红名、黑红名（首字符黑、后续红）。

2. **用户活跃度排行榜**
   - 统计用户所有交互行为积分：提交代码、评论、点赞、关注、参与比赛等。

3. **用户共享排行榜**
   - 针对用户创建的比赛、提供的题解被点赞情况进行积分排名。

**Rating 计算（参考 Codeforces Elo）**

- 新用户初始 Rating（如 1500）。
- 每场 Rated 比赛结束后，根据选手相对排名与对手 Rating，用 Elo 变体算法更新 Rating。
- 结算时机：Rated 比赛结束后由异步任务结算，结果写入 `rating_history`。每人每场只结算一次（唯一约束），任务可安全重试。
- 公式：采用 Codeforces 风格的 Elo 变体。具体公式在实现时确定，并在对应代码注释中记录版本。
- 等级阈值（M4-A 固定阈值）：

| 等级   | 颜色                           | Rating 范围 |
| ------ | ------------------------------ | ----------- |
| 灰名   | #808080                        | 0 ~ 1199    |
| 绿名   | #008000                        | 1200 ~ 1399 |
| 青名   | #03A89E                        | 1400 ~ 1599 |
| 蓝名   | #0000FF                        | 1600 ~ 1899 |
| 紫名   | #AA00AA                        | 1900 ~ 2099 |
| 橙名   | #FF8C00                        | 2100 ~ 2399 |
| 红名   | #FF0000                        | 2400 ~ 2599 |
| 黑红名 | 用户名首字符为黑色、其余为红色 | 2600+       |

**活跃度积分（示例）**

| 行为     | 积分 |
| -------- | ---- |
| 提交代码 | 2    |
| 评论     | 3    |
| 点赞     | 1    |
| 关注     | 2    |
| 参与比赛 | 10   |
| 每日签到 | 5    |

积分防刷规则：每类行为设每日积分上限（如评论、点赞各 20 分），签到每天只计一次；同一对象的重复点赞、重复关注不重复计分。

> M4-B 实现提交 +2（每日上限 40）、参赛 +10（每日上限 50）与签到 +5；M4-3 接入论坛回复 +3、点赞 +1、关注 +2（每类每日上限 20，唯一 ref 去重）。

**共享积分（示例）**

| 行为             | 积分 |
| ---------------- | ---- |
| 创建比赛         | 20   |
| 提供的题解被点赞 | 5/赞 |

> M4-B 实现创建/克隆比赛 +20；M4-3 实现题解每赞 +5（`shared_items(type=solution)` 的 `like_count` 累计），取消赞扣回。

**实现状态（M4-A/B 后端与 M4-C 前端已完成）**

- **Rating 算法 v1**：设参与人数 `n`，赛前 Rating 为 `R_i`，期望得分 `E_i = Σ_{j≠i} 1 / (1 + 10^((R_j - R_i)/400))`，实际得分 `A_i = n - rank_i`（并列同名次），`delta_i = round(32 * (A_i - E_i))` 并限制在 `[-100, 100]`，新 Rating 为 `max(0, R_i + delta_i)`；`n <= 1` 时 delta 为 0，仍写历史。同一场使用结算开始时的 Rating 快照。K=32 与 ±100 固定在 `rating/algorithm.go` 的版本注释和测试中。
- **参与判定**：只统计比赛报名者中在比赛时间窗内至少有 1 次已判（非 `pending`/`judging`）提交的用户；0 次已判提交不参与。结算复用现有 ICPC/IOI/OI 榜单，ICPC 路径补齐内部 `LastSubmissionAt`；宽限结束后仍只统计已判提交。
- **结算与幂等**：扫描器默认每 60 秒处理最多 20 场，按 `end_time, id` 升序；结算事务先获取 PostgreSQL 全局事务级 advisory lock，再锁定比赛行并复查 `is_rated && end_time < now && rating_settled_at IS NULL`。不同比赛不会并发读取同一批用户的旧 Rating。逐人 `INSERT rating_history ... ON CONFLICT DO NOTHING`，只有插入成功才更新 `users.rating`；全部完成后设置 `rating_settled_at`，无参与者也会设置；重复扫描/多实例不会重复写历史或重复加分。
- **评测宽限**：若比赛仍有 `pending`/`judging` 提交且 `now < end_time + KAPOJ_RATING_JUDGE_GRACE`，本轮跳过且不设置标记；超过宽限后按已判结果结算，避免永久卡死。`KAPOJ_RATING_SCAN_INTERVAL` 取值 10s–10m（默认 60s），`KAPOJ_RATING_JUDGE_GRACE` 取值 1m–60m（默认 10m）。
- **等级**：8 档灰/绿/青/蓝/紫/橙/红/黑红，阈值与颜色见上表；接口返回 `level: {key,name,color,accentColor}`。黑红名 `color=#000000`、`accentColor=#FF0000`，其他等级 `accentColor` 为空字符串。
- **Rating 榜**：`GET /api/leaderboard/rating?page=&page_size=`，公开；只含 `status=active` 用户，按 Rating 倒序、用户 ID 升序，`score` 为 Rating，行内附带 `equippedBadges`/`equippedTitle`。基础行 Redis 缓存 60 秒，key 为 `kapoj:leaderboard:rating:v<version>:<page>:<size>`；结算成功后递增 `kapoj:leaderboard:rating:version`；Redis/缓存故障时回退数据库；缓存故障本身不会导致 5xx（身份装饰查询失败仍可能返回 5xx）。
- **Rating 历史**：`GET /api/users/:id/rating-history?page=&page_size=`，公开；按 `created_at DESC, id DESC` 返回所有 kind（`contest`/`decay`/`season_reset`），字段为 `kind`、`contestId`、`contestTitle`、`rank`、`periodKey`、`ratingBefore`、`ratingAfter`、`delta`、`createdAt`；用户不存在返回 40400。非比赛行 `contestId=0`、`rank=0`、标题分别为「Rating 衰减」「赛季重置」，`periodKey` 为 `YYYY-MM`（衰减）或赛季开始日（重置）；比赛行 `periodKey=''`，私密比赛仍脱敏为「私密比赛」且 `contestId=0`。分页 total 包含所有 kind。
- **活跃度（M4-B + M4-3）**：提交创建成功 +2（每日上限 40）、比赛报名成功 +10（每日上限 50）、每日签到 +5（每天一次）、论坛回复 +3、题解点赞 +1、关注 +2（后三类每日上限均 20）；`activity_logs` 唯一约束 `(user_id, action, ref_type, ref_id)` 保证同一提交/比赛/日期/回复/点赞对象/关注对象不重复计分。去重、每日上限与用户行锁在同一事务内完成；达到上限返回 no-op，不影响主流程；取消赞/取消关注不扣分。
- **签到金币（M4-B）**：每个本地自然日首次 `POST /api/activity/signin` 同时奖励 5 活跃度与 5 金币，签到日志、`coin_transactions`（`reason=signin`、`ref_type=day`、`ref_id=YYYYMMDD`）与 `users.coins` 在同一事务内提交；重复签到返回 `awarded=false`、`activityPoints=0`、`coins=0`，不重复发币。`GET /api/activity/summary` 返回 `signedInToday`、`todayPoints`、`totalPoints`。
- **共享积分（M4-B + M4-3）**：创建或克隆比赛成功后写入 `shared_items(type=contest)`，每场 20 分；启动时幂等回填已有 `created_by>0` 的比赛。题解帖子被赞时 `shared_items(type=solution)` upsert `like_count` +1（取消赞 -1 不删除行），作者共享分 +5/赞；帖子删除移除共享项。共享分公式 `20 * 比赛共享数 + 5 * 题解点赞数` 两项均已生效。
- **活跃度/共享榜（M4-B）**：`GET /api/leaderboard/activity`、`GET /api/leaderboard/sharing`，公开；只含 `status=active` 且分数 > 0 的用户，按分数倒序、用户 ID 升序，分页上限 100。行内 `score` 为积分，并返回 `equippedBadges`/`equippedTitle`；这两个榜不返回 Rating `level`。
- **榜单缓存（M4-B）**：活跃度/共享榜基础行 Redis 缓存 60 秒，key 为 `kapoj:leaderboard:activity:v<version>:<page>:<size>` 与 `kapoj:leaderboard:sharing:v<version>:<page>:<size>`；活跃度写入后递增 `kapoj:leaderboard:activity:version`，共享项写入/回填后递增 `kapoj:leaderboard:sharing:version`。只缓存基础行，装备变更无需失效；Redis/缓存故障时回退数据库，缓存故障本身不返回 5xx（身份装饰查询失败仍可能返回 5xx）。
- **排行榜页（M4-C）**：`/leaderboard` 提供 Rating（默认）、活跃度、共享三个 Tab；每个 Tab 独立维护页码、加载、错误与空态，切换不串数据，分页每页 20 条。Rating Tab 展示服务端等级颜色，黑红名首字符黑、其余红；用户列链接个人主页并展示装备称号/徽章；活跃度/共享榜分数使用千分位。导航“排行榜”已启用，首页提供快捷入口。
- **签到入口（M4-C）**：活跃度 Tab 对登录用户展示今日活跃度、总活跃度与“签到 +5 金币”按钮；首次签到按服务端返回值提示 +5 活跃度/+5 金币，成功后刷新登录用户、签到摘要与活跃度榜第 1 页；当日已签到显示禁用按钮与中文状态；游客显示登录 CTA；失败展示服务端中文错误。
- **Rating 历史（M4-C）**：用户主页展示最近 20 条 Rating 历史表格与简单 SVG 折线（无新增图表依赖）；私密比赛 `contestId=0` 显示“私密比赛”且不生成链接；无记录显示“暂无 Rating 记录”。
- **Rating 衰减与赛季重置（M4-4）**：复用 Rating 扫描器 tick（默认 60s，可用 `KAPOJ_RATING_SCAN_INTERVAL` 调整），在比赛结算后调用 `RunAdjustments(now)`，与结算共用同一 PostgreSQL 全局 advisory lock；不新增独立 worker 进程。策略存于单例 `rating_settings`（管理页 `/admin/rating` 或 `GET/PUT /api/admin/rating/settings`，需 `rating.settings.manage`），默认：衰减启用、阈值 2400、未活跃 60 天、月比例 3%、单次上限 100；赛季启用、周期 6 个月、重置比例 30%、锚点为首次读取时的当月 1 日（UTC）。
  - **衰减**：仅 `status=active` 且 `rating > decayThreshold`、最近一次 `kind=contest` 历史距今 ≥ `decayInactiveDays` 的用户；每月最多执行一次（运行键 `decay:YYYY-MM`，UTC）。单次 `above=rating-threshold`、`raw=round(above*percent/100)`、`decay=min(max,max(1,raw))`、`new=max(threshold,rating-decay)`，取整统一 `math.Round`；`rating>threshold` 时至少扣 1。写入 `kind=decay`、`periodKey=YYYY-MM`、`rank=0`；仅插入历史成功（`ON CONFLICT DO NOTHING`）才更新 `users.rating`。跨月停机只处理当前月，不回补。
  - **赛季重置**：赛季 `[anchor + n*months, anchor + (n+1)*months)`（anchor 必须是某月 1 日，UTC）；赛季结束后首次扫描处理「刚结束的上一赛季」（运行键 `season:<上一赛季开始日>`），跨多赛季只处理最近结束的上一赛季。所有 `rating != 1500` 用户 `new=max(0, round(1500+(rating-1500)*(100-resetPercent)/100))`（默认 30%：2600→2270、1200→1290）；`new==rating`（含 1500、0%、四舍五入不变）不写历史、不更新 Rating，但该赛季运行仍标记已处理。写入 `kind=season_reset`、`periodKey=赛季开始日`、`rank=0`。首次创建默认设置与修改 `seasonAnchor`/`seasonMonths` 时，预标记新周期「上一赛季」运行键为已跳过，不立即触发重置。
  - **幂等与缓存**：`rating_runs` 唯一键 + 认领与处理同事务（失败回滚）；成功修改 Rating 后 best-effort 递增 `kapoj:leaderboard:rating:version`，Redis 故障只记日志。公开赛季接口 `GET /api/rating/season/current`（游客可读）返回 `{key,name,startsAt,endsAt,nextResetAt}`；排行榜页顶部展示当前赛季与下次重置（失败静默降级）。
- **已完成**：学习路线前端随 M4-2C 完成；社交互动（题解点赞/关注/通知）随 M4-3 完成（见 4.8）。M4 无剩余子任务。

**Codex 提示词（排行榜）**

```text
你是一名后端工程师，请为 kapOJ 实现「排行榜」模块（三个子榜单 + Rating 系统）。

技术栈：Go + Gin + GORM + PostgreSQL + Redis（缓存榜单）后端。

请完成：
1. Rating 系统：
   - 实现 Codeforces 风格 Elo 变体算法：赛后根据选手排名与对手 Rating 更新 Rating
   - 新用户初始 Rating 1500
   - 按 Rating 分 8 个等级（灰/绿/青/蓝/紫/橙/红/黑红），提供等级与颜色映射
2. 活跃度积分：
   - 在关键行为处写 activity_logs（提交/评论/点赞/关注/参赛/签到）
   - 提供 GET /leaderboard/activity：按积分降序排名
3. 共享积分：
   - 统计用户创建的比赛数、题解被点赞数，计算积分
   - 提供 GET /leaderboard/sharing：按积分降序排名
4. 后端接口：
   - GET /leaderboard/rating：Rating 榜（默认）
   - GET /leaderboard/activity：活跃度榜
   - GET /leaderboard/sharing：共享榜
   - 支持分页、返回用户等级颜色与装备徽章/称号
5. 使用 Redis 缓存榜单快照，定时刷新。
6. 验收标准：三个榜单数据正确，Rating 赛后更新正确，等级颜色映射正确。

请输出完整代码、Rating 算法实现与类型定义。
```

---

### 5.6 证书认证模块

**功能需求**

- 用户上传/提交参加比赛的证书进行认证。
- 支持证书类型：蓝桥杯、ACM-ICPC、CCCC 天梯赛、CCPC、NOI、NOIP、USACO 等；管理员可添加其他类型。
- 认证流程：用户提交 → 管理员审核 → 通过/驳回（附原因）。
- 认证通过后在个人中心展示。每张通过的证书生成唯一的验证码和公开验证页面，任何人输入验证码即可核验；证书图片仅本人与管理员可见。

**Codex 提示词（证书认证）**

```text
你是一名全栈工程师，请为 kapOJ 实现「证书认证」模块。

技术栈：Go + Gin + GORM + PostgreSQL + MinIO 后端，Vue3 + Element Plus 前端。

请完成：
1. 数据模型：Certificate、CertificateType（字段见开发文档第 3.7 节）。
2. 后端接口：
   - 证书类型 CRUD：GET/POST/PUT/DELETE /certificate-types（管理员，可扩展添加比赛类型）
   - POST /certificates：用户提交认证（上传证书图片、选择类型、填写等级）
   - GET /certificates/my：我的认证列表
   - GET /certificates：管理员审核列表（按状态筛选）
   - POST /certificates/:id/review：审核通过/驳回（驳回需填写原因）
3. 前端：证书提交页、我的证书、管理员审核页。
4. 验收标准：用户可提交证书，管理员可审核通过/驳回，状态流转正确，证书展示正确。

请输出完整代码与类型定义。
```

**实现状态（M5-7 ✅，2026-11-08）与 API**

- **数据模型**：`certificate_types`（name 唯一、`is_active`、`sort_order`）与 `certificates`（`certificate_type_name` 快照、`status`、`reject_reason`、`verify_code`、`image_key`/`image_content_type`、`reviewed_by`），字段与索引见 3.7；由 `apps/server/migrations/` 建表，首次启动空表 seed 7 个类型。
- **权限**：新增第 37 个权限码 `certificate.manage`（分组「证书」，默认仅 `super_admin`，super 绕过），用户提交/我的证书/图片只需登录；公开类型列表/公开核验无需登录。
- **图片**：≤5 MiB，magic bytes 校验仅 PNG/JPEG/WebP（`http.DetectContentType`），本地 `storage.Storage` 保存 `certificates/<id>`；`GET /api/certificates/:id/image` 仅本人或 `certificate.manage`（他人/不存在统一 404，未登录 401），不暴露 storage key。
- **提交**：`POST /api/certificates`（multipart `typeId`/`level`/`file`）→ pending；类型不存在/停用、level 空/超 50、空图/超 5 MiB/非图片均 40001；上传或回填失败删除行与对象。
- **审核**：`GET /api/admin/certificates?status=&page=&page_size=`（默认 pending）与 `POST /api/admin/certificates/:id/review`（`{action:"approve"|"reject", reason?}`）；仅 pending 可审，approve 生成唯一验证码，reject 需 1–500 字原因；终态/重复审核 40001。
- **公开核验**：`GET /api/certificates/verify?code=`（大小写/去空格/去连字符/省略 `KAPOJ` 前缀容错）仅 approved 返回 `{valid:true,type,level,nickname,approvedAt}`；未知/pending/rejected 返回 `{valid:false}` 200，绝不返回图片/邮箱/用户 ID/审核人/驳回原因。
- **类型 CRUD**：`GET /api/admin/certificate-types?includeInactive=true`、`POST/PUT/DELETE /api/admin/certificate-types[/:id]`；改名不回溯历史（快照），停用后公开列表不返回，被引用删除 40001。
- **审计**：审核写审计 action=`certificate.manage`、target=`certificate`、targetID=证书 ID、summary「通过证书/驳回证书」（驳回原因不写审计）；类型写操作（POST/PUT/DELETE）经 `AuditAdminAction` 写审计 target=`certificate_type`（GET 列表为只读不写审计）。

**关键接口**

| 方法 | 路径 | 权限 | 说明 |
|---|---|---|---|
| GET | `/api/certificate-types` | 公开 | 启用的证书类型 |
| POST | `/api/certificates` | 登录 | multipart 提交（`typeId`/`level`/`file`，≤5 MiB PNG/JPEG/WebP） |
| GET | `/api/certificates/my` | 登录 | 我的证书分页 |
| GET | `/api/certificates/:id/image` | 登录（本人/管理员） | 证书图片；他人/不存在 404，未登录 401 |
| GET | `/api/certificates/verify?code=` | 公开 | 公开核验，仅 approved 返回 valid=true |
| GET | `/api/admin/certificates?status=&page=&page_size=` | `certificate.manage` | 审核列表（默认 pending） |
| POST | `/api/admin/certificates/:id/review` | `certificate.manage` | 审核通过/驳回 |
| GET | `/api/admin/certificate-types?includeInactive=` | `certificate.manage` | 全部类型（含停用） |
| POST/PUT/DELETE | `/api/admin/certificate-types[/:id]` | `certificate.manage` | 类型 CRUD |

**前端页面与路由**

- `/settings/certificates`（路由 `certificate-settings`，`requiresAuth`）：我的证书列表（状态 Tag/驳回原因/验证码复制链接）+「申请认证」提交 Dialog（类型/等级/图片 blob 预览），图片通过鉴权 blob 加载。
- `/verify`（路由 `certificate-verify`，公开，支持 `?code=` 自动核验）：输入验证码核验，展示类型/等级/持有者昵称/通过日期，不展示图片。
- `/admin/certificates`（路由 `admin-certificates`，`permission: certificate.manage`）：证书审核 Tab（状态筛选/分页/图片预览/通过/驳回，驳回必填原因）+ 证书类型 Tab（CRUD）。
- 入口：`UserMenu`「我的证书」；`AdminNav` 内容组「证书审核」（`certificate.manage`）。

---

## 6. AI 辅助功能模块

**实现状态（M5-A ✅；M5-1～M5-3、M5-4、M5-5 已完成；M5-7 证书认证已完成；M5-8 头像上传已完成，见 4.1）**

- **路由挂载**：AI 路由（用户模型 `/api/ai/models` CRUD/切换/测试、兼容旧 `/api/ai/configs` GET/POST、`/api/ai/complete`、`/api/ai/format`、`/api/ai/optimize`、`/api/ai/hint`）**始终挂载**（`ai.Service` 恒非 nil）；管理员在 `/admin/ai` 关闭 AI 后，`RequireAIEnabled` 中间件让所有 `/api/ai/*` 统一返回 404（见 §6.6）。未配置密钥时后端也正常启动，AI 路由仍可访问（`GET /api/ai/models` 返回 200 + `keyConfigured=false`），新增模型/AI 调用返回 40001/40002（见 §6.7 无密钥语义）。
- **密钥来源**：加密密钥来自根目录 `.env` 的 `KAPOJ_AI_ENCRYPTION_KEY`；旧 `KAPOJ_AI_KEY_FILE`（默认 `data/ai.key`）仅兼容回退。密钥非法 base64/长度在启动时报错；未配置时后台可生成/覆盖（仅兼容密钥文件模式）。详见 §6.7。
- **provider**：启动时幂等 seed 四个内置 provider（`deepseek`/`openai`/`qwen`/`glm`，见 3.9）；它们只是用户新增模型时的预填模板，用户也可自定义任意 http/https 接口地址。`AIProviderOption` 同时返回 `baseUrl`/`protocol`（均为 openai）供前端预填。
- **加密**：用户 API key 使用 AES-256-GCM 加密存储（随机 nonce，`v1:` 前缀），接口只返回脱敏值，不写日志/审计；平台 provider 的密钥不写入数据库。
- **协议分发**：`ChatRequest` 增加 `Protocol`（`openai`/`anthropic`，空值按 openai），`ProtocolClient` 按协议分发到 `OpenAIClient` 或 `AnthropicClient`；`main.go` 使用 `ai.NewProtocolClient`，用户补全/优化/提示/造数据与平台模型测试/难度初评共用同一个 `ChatClient`。
- **OpenAI 客户端**：`POST {base_url}/chat/completions`，Bearer key，解析 `choices[0].message.content`；非 2xx / 空 choices / 畸形 JSON / 超时统一映射为 `50200 AI 服务调用失败`（`KAPOJ_AI_REQUEST_TIMEOUT` 控制超时，默认 45s），不泄露 key 与上游响应体敏感内容。base URL 拒绝以 `/chat/completions` 结尾。
- **Anthropic 客户端**：`POST {base}/v1/messages`（base 以 `/v1` 结尾时用 `{base}/messages`），请求头 `x-api-key` + `anthropic-version: 2023-06-01`；system 消息抽出后以 `\n\n` 拼接，其余消息保持 user/assistant；`max_tokens` 取请求值（用户对话 4096、平台测试 16、难度初评 512），未设置默认 4096；响应拼接 `content[].type=="text"` 的文本。base URL 只填域名或 `/v1`，拒绝已带 `/messages` 的地址。详见 §6.9。
- **限流**：补全/格式化/优化/首次生成提示按用户 Redis 冷却（`kapoj:ai:cool:<userID>`，`SetNX`，`KAPOJ_AI_COOLDOWN` 默认 2s），超限返回 `42903`；Redis 故障返回 `50300`；缓存命中的提示不消耗冷却。
- **提示缓存**：`POST /api/ai/hint` 登录 + `LoadAccess`；缓存命中直接返回 `cached=true`，未命中要求用户配置并调用模型后 `INSERT ... ON CONFLICT (problem_id) DO NOTHING` 写入缓存；非公开题对无 `problem.view_hidden` 的用户返回 40400。
- **范围外**：M5-A 不新增管理员权限码（M5-4 出题造数据见 §6.4，M5-5 AI 前端见 §6.5，M5-6 HydroOJ 导入见 §7，M5-7 证书认证见 §5.6，M5-8 头像上传见 §4.1）。

### 6.1 功能清单

1. **代码自动补全**：编辑器内基于上下文补全代码。
2. **代码自动格式化**：一键格式化代码。
3. **代码自动优化**：AI 分析并给出优化建议/优化后代码。
4. **出题造数据**：创建题目时读取标程，AI 生成纯 Python 3 标准库造数据脚本（stdin 读 seed、stdout 输出输入），judge 在 Docker 沙盒运行脚本生成 input、运行标程生成 output，管理员预览确认后写入题目测试数据（见 §6.4）。
5. **AI 辅助解题**：题目右侧「AI 提示」按钮，点击查看 AI 提示；首个用户点击后提示缓存到题目，其他用户也可查看。
6. **多模型接入**：用户需自行填写 API key，可保存多套模型配置（每套独立的名称、协议、接口地址、模型名与 token），并选择一个“当前使用”的模型；协议支持 OpenAI 兼容与 Anthropic，内置 DeepSeek/OpenAI/Qwen/GLM 仅作为预填模板。

### 6.2 架构设计

- 后端提供统一 `AIService`，抽象 `chat()` / `complete()` / `optimize()` 等接口。
- 通过协议客户端接入多模型：OpenAI 兼容（`{base_url}/chat/completions`）与 Anthropic（`/v1/messages`），均由 `base_url` + `api_key` + `model_name` 配置。
- 用户 API key 存 `user_ai_models`（每用户多行，加密存储），请求时读取 `is_active=true` 的当前模型；没有当前模型时回退旧 `user_ai_configs`。
- 平台级 provider 的密钥不写入数据库，通过环境变量或密钥服务引用（`ai_providers.api_key_ref`）。
- 提示缓存：`ai_hints` 表，首个用户触发后写入，后续用户直接读取缓存，降低 AI 调用成本。

### 6.3 Codex 提示词（AI 辅助 - 后端）

```text
你是一名 AI 工程专家，请为 kapOJ 实现「AI 辅助」模块的后端部分。

技术栈：Go + Gin + GORM + PostgreSQL + Redis。

请完成：
1. 统一 AIService，基于 OpenAI 兼容协议接入多模型（DeepSeek、OpenAI、Qwen、GLM）。通过 base_url + api_key + model_name 配置不同 provider。
2. 用户 API key 管理：
   - POST /ai/configs：保存用户 AI 配置（provider、api_key、model_name），api_key 使用 AES 加密存储
   - GET /ai/configs：返回配置（api_key 脱敏显示）
3. 接口：
   - POST /ai/complete：代码自动补全（接收 code + cursor 位置，返回补全片段）
   - POST /ai/format：代码格式化（返回格式化后代码）
   - POST /ai/optimize：代码优化（返回优化建议 + 优化后代码）
   - POST /ai/hint：获取题目 AI 提示；若 ai_hints 已有缓存则直接返回，否则调用模型生成并缓存
4. 提示缓存：题目首个用户触发后写入 ai_hints 表，后续用户复用。
5. 错误处理：API key 缺失/无效、模型超时、限流。
6. 验收标准：可配置多模型，四个 AI 接口可用，提示缓存生效。

请输出完整代码与类型定义。
```

### 6.4 AI 出题造数据（M5-4 ✅）

**实现状态（M5-4 ✅）**

> 目标：管理后台在题目编辑中提交标程，AI 生成纯 Python 3 造数据脚本；judge 在 Docker 沙盒运行脚本生成输入、运行标程生成输出；管理员预览确认后写入题目测试数据。设计见 [`docs/superpowers/specs/2026-11-08-m5-4-ai-testdata-design.md`](docs/superpowers/specs/2026-11-08-m5-4-ai-testdata-design.md)。

- **脚本契约（纯 Python 3 标准库，替代 cyaron 旧设想）**：AI 生成的造数据脚本必须是**纯 Python 3 标准库**脚本——沙盒镜像 `python:3.12-slim` 不含 cyaron/第三方包，且沙盒无网络无法安装，故早期「用 cyaron 生成」设想改为纯标准库。脚本从 **stdin 读取一个 1-based 整数 seed**（`1`、`2`…，即组号），建议用 `random.Random(seed)` 生成确定性随机数据，向 **stdout 输出一组输入**；不写文件、不联网、不读取环境变量；输出 ≤ 16 MiB。
- **数据模型**：`testcase_generations`（`id/problem_id/user_id/status/language/standard_code/generator_code/testcase_count/time_limit_ms/memory_limit_mb/error_message/created_at/updated_at`，索引 `(problem_id, created_at)`）与 `testcase_generation_cases`（`id/generation_id/sort_order/input_file/output_file/input_size/output_size`，唯一 `(generation_id, sort_order)`）。表由 server 版本化迁移创建，judge 只读写。
- **状态机**：`pending → running → ready / failed`；`ready` 可确认（`confirmed`）或丢弃（`discarded`）；`failed` 可丢弃；`confirmed` 不可丢弃；`pending/running` 不能丢弃。judge 任务 `MaxRetry(0)`、超时 30 分钟，失败由管理员重新发起，不自动重试。
- **judge 任务**：`judge:testcase-generation`（队列 `judge`，payload `{"generationId":<id>}`）。judge `Claim` 仅认领 `pending` 并置 `running`；先编译生成器（python3 `py_compile`）、再编译标程（按 language），随后对 `i=1..count` 用 seed 运行生成器得输入、运行标程得输出；任一失败（编译错误/超时/OOM/非 0/输出截断/空输出）→ `failed` + 中文/编译错误摘要（≤8 KiB），并清理半套 cases/文件。
- **文件 key**：`problems/<problemID>/generated/<generationID>/<n>.in|.out`（n 从 1 开始，1-based），写入共享 `KAPOJ_STORAGE_DIR`；确认后复用相同 key 写入 `problem_testcases`，文件继续被测试点引用。
- **预览/确认/丢弃**：`GET .../cases/:caseId/preview?kind=input|output` 最多返回 64 KiB（非法 UTF-8 用替换字符、超长标记 `truncated`）；`POST .../confirm` 仅 `ready`，事务内以 `COALESCE(MAX(sort_order),0)+i` 追加插入 `problem_testcases`（score=10、`is_sample=false`、sort_order 接在已有测试点后），重复确认幂等；`DELETE ...` 丢弃 `ready/failed`（删除 cases 与确定性 `n.in/n.out` 文件，置 `discarded`），`confirmed` 不可丢弃。
- **沙盒限制**：生成器/标程只在 judge Docker 沙盒执行（`network none`、read-only、`cap-drop ALL`、CPU/内存/pids 限制）；生成器 5s/256MB/16 MiB 输出，标程使用题目 time/memory 限制与 16 MiB 输出上限。服务器进程绝不 `os/exec`、绝不执行用户/AI 代码。
- **AI 错误码**：平台密钥缺失 40002、用户未配置 AI 模型 40001、限流 42903、上游失败 50200、Redis 不可用 50300。
- **权限复用**：创建/查看/预览/确认/丢弃均复用 `problem.testcase.manage`，不新增权限码；AI 管理开关仅关闭 `/api/ai/*`，不影响本题管理接口。

**关键接口**

| 方法 | 路径 | 权限 | 说明 |
|---|---|---|---|
| POST | `/api/problems/:id/testcase-generations` | `problem.testcase.manage` | 创建生成任务（`language`/`sourceCode`/`testcaseCount`，仅传统题） |
| GET | `/api/problems/:id/testcase-generations/:genId` | 同上 | 状态/cases 元数据 |
| GET | `.../cases/:caseId/preview?kind=input\|output` | 同上 | 截断预览 |
| POST | `.../confirm` | 同上 | 确认入库 |
| DELETE | `/api/problems/:id/testcase-generations/:genId` | 同上 | 丢弃/清理 |

**前端（M5-4 ✅）**：新页面 `/problems/:id/testcase-generator`（路由 `problem-testcase-generator`，PrimeVue UI-39）；`ProblemEditView` 测试点区域（`TestcaseManager`，已随 UI-19 迁移为 PrimeVue）增加「AI 造数据」入口。表单：语言 Select（c/cpp/python3/java/go）、标程 CodeEditor（CodeMirror 6）、生成组数 InputNumber 1–10；生成中轮询（2s，最长 10 分钟）并展示 AI 脚本预览；完成后 cases 表格 + 输入/输出预览 Dialog + 确认/丢弃；失败显示错误并可返回修改标程重新生成；AI 未配置/密钥缺失提示 40001/40002 与 `/settings/ai` 链接。

### 6.5 AI 辅助前端（M5-5 ✅）

**实现状态（M5-5 ✅）**

- **提交页 AI 工具栏**（`SubmitView.vue`）：在语言 Select 与提交按钮之间新增「AI 补全 / AI 格式化 / AI 优化」三个小尺寸按钮。页面加载时调用 `GET /api/ai/configs`：未配置（`configured=false`）时显示「尚未配置 AI 模型」提示与 `/settings/ai` 链接并禁用按钮；路由 404（未启用）时显示「AI 功能未启用」；其他加载失败静默禁用按钮（不阻塞提交）。三个按钮互斥禁用；补全按当前光标 UTF-8 字节偏移调用 `POST /api/ai/complete` 并把返回片段插入光标处（空片段提示「没有可插入的补全」）；格式化返回代码与当前不同才弹预览 Dialog（「应用格式化/取消」），相同提示「代码已是格式化状态」；优化 Dialog 展示 Markdown 建议与优化代码（「应用优化代码」）；只有确认应用才替换当前语言草稿。代码按 UTF-8 字节 ≤64 KiB 前置拦截（超限提示「代码超过 64 KiB，无法使用 AI」，不发请求）。
- **题目详情 AI 提示**（`ProblemDetailView.vue`）：提示卡片标题右侧新增「AI 提示」按钮；游客跳登录（redirect 当前路径），登录调用 `POST /api/ai/hint`；成功在官方提示下方新增「AI 提示」区块（MarkdownView，缓存命中显示「来自缓存」标签）；40001 且无缓存显示「尚未配置 AI 模型」+ 去配置链接，42903 Toast「操作过于频繁，请稍后再试」，50200/50300 Toast「AI 服务暂时不可用」，404 Toast「题目不存在」；不自动请求，切换题目/重新加载清空本地 AI 状态。
- **AI 配置页 `/settings/ai`**（`AiSettingsView.vue`，路由 `ai-settings`、`requiresAuth`）：加载 `GET /api/ai/models`；404 显示「AI 功能未启用，请联系管理员」并禁用操作；成功展示「已保存模型」列表（名称、协议 Tag、接口地址、模型名、脱敏 token、当前使用标记、最近测试）与新增/编辑/测试/删除/设为当前操作。新增/编辑 Dialog 含名称、协议 Select（OpenAI/Anthropic）、接口地址、模型名、API Key `Password`；选择内置 provider 会预填 openai/地址/默认模型，也可完全自定义。编辑时留空 token 保留原密文；首个模型自动成为当前；当前模型删除被禁用并提示先切换；测试结果 Toast/Tag，失败信息脱敏。无模型时显示空状态与新增引导。说明文案：密钥仅加密存储、不会回显明文，AI 调用使用当前使用模型；自定义地址请确认可信。移动端表单单列。详见 §6.9。
- **用户菜单**：`UserMenu.vue` 登录用户新增「AI 设置」菜单项（`pi pi-sparkles`）跳转 `/settings/ai`。
- **API 客户端**：`apps/web/src/api/ai.ts` 提供 `listAIUserModels`/`createAIUserModel`/`updateAIUserModel`/`deleteAIUserModel`/`setActiveAIUserModel`/`testAIUserModel` 以及旧 `getAIConfig`/`saveAIConfig`，补全/格式化/优化/提示沿用原函数；类型别名在 `api/types.ts`（复用 `schema.d.ts` 的 AI schema）。
- **CodeEditor**：`CodeEditor.vue` 暴露 `getCursorByteOffset()`（CodeMirror UTF-16 offset → UTF-8 字节）与 `insertAtCursor(text)`。
- **错误映射**：40001「尚未配置 AI 模型」、42903「操作过于频繁，请稍后再试」、50200/50300「AI 服务暂时不可用」、404「AI 功能未启用/题目不存在」、代码 >64KiB「代码超过 64 KiB，无法使用 AI」、空补全「没有可插入的补全」、格式化无变化「代码已是格式化状态」。

### 6.6 AI 管理开关（`/admin/ai`）

管理员可在管理后台 `/admin/ai`（路由 `admin-ai`，`requiresAuth` + `ai.settings.manage` 权限，super 绕过）查看并切换 AI 功能开关：

- **设置 API**：`GET/PUT /api/admin/ai/settings`（需 `ai.settings.manage`）返回/更新 `{enabled, keyConfigured, updatedAt}`。设置存单例 `ai_settings`（`id=1`，首次读取懒创建、默认 `enabled=true`，`ON CONFLICT DO NOTHING`），更新与审计在同一事务内（action=`ai.settings.manage`、target=`ai_settings`、summary「启用/关闭 AI 功能」），审计失败回滚。
- **关闭语义**：关闭后所有 `/api/ai/*` 接口立即返回 404（与未配置密钥一致，不暴露「AI 已关闭」），用户侧 AI 设置/提交页工具栏/题目提示自动降级为「AI 功能未启用」；重新开启立即恢复，无需重启。关闭**不删除**用户的 `user_ai_models`/`user_ai_configs`/`ai_hints`，重新开启后用户配置与提示缓存仍在。
- **密钥缺失语义**：`keyConfigured` 为只读，动态取自 `KeyManager.Configured()`（部署配置或兼容密钥文件，见 §6.7）；未配置时管理页显示「未配置 AI 加密密钥，无法启用」，开关禁用，启用请求返回 40001，关闭仍可保存（此时 AI 路由仍挂载，`GET /api/ai/configs` 返回 `keyConfigured=false`、保存/调用返回 40001）。
- **管理页**：`AdminAiView` 展示当前状态 Tag（已启用/已关闭/不可用）、`ToggleSwitch`、密钥缺失 `Message` 警告、保存按钮与 Toast；下方「加密密钥」板块展示密钥状态 Tag（未配置/已配置（文件）/由部署配置管理）、脱敏值与指纹；兼容密钥文件模式下提供自动生成（一次性显示完整密钥 + 复制 + 备份警告）、手动填写、重新生成/手动替换（二次确认），部署配置来源只读（见 §6.7）。仅 `ai.settings.manage` 可见保存按钮，`AdminNav`「AI 设置」入口按权限显隐。管理 API 不受 AI 开关影响，始终可访问（有权限时）。
- **权限**：`ai.settings.manage` 默认只授予 `super_admin`，不自动授予 `content_admin`；需要时用 RBAC-B 给自定义角色分配该权限。普通用户/无权限账号访问管理接口返回 403，不影响其正常 AI 使用。

**Codex 提示词（历史参考，已实现）**

```text
你是一名前端工程师，请为 kapOJ 实现「AI 辅助」模块的前端。

技术栈：Vue3 + TypeScript + Pinia + Element Plus + Monaco Editor。

请完成：
1. 代码编辑器集成 Monaco Editor，支持 C/C++/Python/Java/Go 语法高亮。
2. 编辑器工具栏按钮：
   - 「自动补全」：触发 /ai/complete，在光标处插入补全
   - 「格式化」：触发 /ai/format，替换编辑器内容
   - 「优化」：触发 /ai/optimize，弹窗展示优化建议与优化后代码，可一键应用
3. 题目右侧「AI 提示」按钮：点击调用 /ai/hint，展示提示内容（首次生成，后续读取缓存）。
4. 用户 AI 配置页：填写 provider、api_key、model_name（下拉选择 DeepSeek/OpenAI/Qwen/GLM）。
5. 验收标准：编辑器可补全/格式化/优化，题目 AI 提示可查看，配置可保存并生效。

请输出完整代码与类型定义。
```

---

### 6.7 AI 加密密钥管理（统一配置 / 兼容密钥文件）

统一配置模式下，AI 加密密钥写在仓库根目录 `.env` 的 `KAPOJ_AI_ENCRYPTION_KEY`，Server 启动时加载；`/admin/ai` 的密钥板块只读显示「由部署配置管理」。旧版本的本地密钥文件模式继续兼容。

- **来源与优先级**：进程/`.env` 中的 `KAPOJ_AI_ENCRYPTION_KEY` 非空时优先，校验 base64/32 字节，非法则启动失败；为空时回退 `KAPOJ_AI_KEY_FILE`（可选，默认 `data/ai.key`，权限 0600，父目录不存在时 0700 创建），文件内容为单行 base64 编码的 32 字节密钥（`openssl rand -base64 32` 等价，允许末尾换行）。文件不存在 → 未配置（`none`），格式非法 → 记录警告并视为未配置（后台可覆盖）。
- **KeyManager**（`ai.KeyManager`，`sync.RWMutex`）：启动时由 `ai.NewKeyManager(envKey, filePath)` 构造，提供 `Configured()/Source()（env|file|none）/Masked()（前 3…后 4）/Fingerprint()（SHA-256 hex）/Encrypt/Decrypt/Replace`。`ai.Service` 持有 `*KeyManager`，所有加解密走当前密钥；兼容文件模式下运行时 `Replace` 原子切换新密钥，无需重启。
- **无密钥语义**：AI 路由始终挂载；未配置密钥时 `GET /api/ai/configs` 返回 200 + `keyConfigured=false`（含启用的 provider 列表），用户保存配置、补全/格式化/优化、无缓存的提示返回 40001「AI 加密密钥未配置」，提示缓存命中仍可返回。`ai_settings.keyConfigured` 改为 `KeyManager.Configured()` 动态判断（不再用 `d.AI==nil`）。
- **管理 API**（均需 `ai.settings.manage`，复用第 36 权限，不新增）：
  - `GET /api/admin/ai/key` → `KeyView{configured,source,masked,fingerprint}`（不含完整密钥）。
  - 兼容密钥文件模式下，`POST /api/admin/ai/key/generate` 用 `crypto/rand` 生成 32 字节 base64 并保存，返回 `{...KeyView,key}`（完整密钥仅此一次，供备份）；`PUT /api/admin/ai/key` body `{key}` 校验 base64/32 字节并保存；`POST /api/admin/ai/key/reset` 删除全部 `user_ai_configs`/`user_ai_models`、清空平台 token 与选择并生成新密钥。
  - 部署配置来源（`source=env`）时 POST/PUT/reset 返回 40001「由部署配置管理，只读」；审计 action=`ai.settings.manage`、target=`ai_key`、summary「生成/更新 AI 加密密钥」（不含密钥/指纹）。
- **轮换与重加密**（`ai.SettingsService.GenerateKey/SetKey/rotate`）：兼容密钥文件模式下，已有密钥时重新生成/替换会在事务内 `SELECT ... FOR UPDATE` 全部 `user_ai_configs`、`user_ai_models` 与 `ai_platform_models` 的非空密文，逐行旧密钥解密、新密钥重新加密；任一失败回滚。重置（`/key/reset`）删除 `user_ai_configs` 与 `user_ai_models`、清空平台 token 并取消当前平台模型选择，保留平台模型元数据。写密钥文件采用临时文件 + `os.Rename` 原子替换（0600），旧文件备份为 `ai.key.bak`，DB 事务成功后删除备份、失败恢复备份（文件写失败则回滚 DB）；`ai_settings.key_fingerprint` 更新为 SHA-256 指纹（仅诊断/一致性，不存密钥）。统一配置模式没有自动重加密入口：直接修改 `.env` 中的密钥会使既有密文无法解密，必须先备份并按维护流程处理；账号备份包含 `user_ai_models`。
- **保护规则**：无旧密钥但存在 `user_ai_configs`、`user_ai_models` 或 `ai_platform_models` 密文时返回 40001「存在无法解密的 AI 配置，请先恢复旧密钥」，不破坏数据；无旧密钥且无密文时直接保存。管理开关关闭不删除密钥/用户配置，重新开启恢复；启用要求当前 `keyConfigured=true`。
- **用户侧状态**：`keyConfigured` 区分「AI 功能未启用」（404/开关关闭）与「管理员尚未配置 AI 密钥」（keyConfigured=false）与「尚未配置 AI 模型」（用户没有当前模型）；提交页工具栏、题目提示、AI 设置页据此分别降级，缓存命中的提示仍展示。

---

### 6.8 平台 AI 模型、难度设置与定时任务（2026-11-18）

**平台 AI 模型**（`/admin/ai/models`，需 `ai.settings.manage`）

- `GET/POST /api/admin/ai/models`、`PUT/DELETE /api/admin/ai/models/:id`、`POST /api/admin/ai/models/:id/test`、`PUT /api/admin/ai/platform-model`。字段：`name`（唯一显示名）、`protocol`（`openai`/`anthropic`，默认 openai）、`baseUrl`、`modelName`、`apiKey`、`enabled`。OpenAI 兼容地址填到 `/v1`，不能以 `/chat/completions` 结尾；Anthropic 地址填域名或 `/v1`，不能带 `/messages`。列表/详情只返回 `apiKeyMasked`，不返回明文或密文。
- 首次新增必须提供 token；更新时 `apiKey` 为空表示保留原密文。连通性测试按协议请求 OpenAI `{baseUrl}/chat/completions` 或 Anthropic `{baseUrl}/v1/messages`，记录 `lastTestAt/lastTestOk/lastTestError/lastTestLatencyMs`；上游失败仍返回 200 + `{ok:false}`，只有缺密钥（40002）或模型不存在（40400）返回错误。当前选中的模型不能删除；`modelId=null` 取消选择（响应/设置视图字段为 `platformModelId`）；未启用模型不能选择。
- AI 初评只在平台 AI 已启用、密钥已配置、已选择启用模型且 `difficulty_settings.ai_assess_enabled=true` 时调用；失败/超时回退 `default_score`，不阻塞创建。显式重评失败不改题目，成功也不改变 `difficultyAuto`。
- 难度评估对 DeepSeek（模型名以 `deepseek` 开头或域名为 `api.deepseek.com`/`*.deepseek.com`）发送 `thinking: {type:"disabled"}`，避免默认思考模式的 `reasoning_content` 占满 512 输出额度、导致最终 JSON 为空；其他 OpenAI 兼容服务不会收到该字段。显式重评的 50200 会区分超时、输出被截断、空内容、格式无效和上游失败，并在 `message` 中给出对应处理建议。
- 密钥轮换会同步重加密 `ai_platform_models` 的 token；`POST /api/admin/ai/key/reset` 清空平台 token 并取消选择，保留模型元数据。未配置密钥时平台模型接口返回 40002。

**难度设置**（`GET/PUT /api/admin/difficulty/settings`，需 `system.jobs.manage`）

- 单例 `difficulty_settings` 字段：`enabled`、`defaultScore`（默认 50，1–100）、`minSample`（默认 10）、`priorStrength`（默认 10）、`maxStep`（默认 5）、`windowDays`（默认 365，0 表示全部历史）、`includeContest`（默认 false）、`curveGamma`（默认 1.5，1.0–3.0）、`aiAssessEnabled`、`aiTimeoutSeconds`（默认 15）、`updatedAt`。首次读取懒创建默认行；PUT 为整体更新，校验失败返回 40001，并与审计在同一事务提交。

**通用定时任务**（需 `system.jobs.manage`）

- 表：`scheduled_jobs`（key/name/description/cron/timezone/enabled/next_run_at/last_run_at/last_status/last_error/updated_by）与 `scheduled_job_runs`（job_key/trigger=schedule|manual/status=queued|running|succeeded|failed|canceled/progress/stats/error/created_by/时间）。部分唯一索引保证同一 job 最多一个活跃 run。
- 调度器按 `next_run_at` 到期认领并发到 Asynq `jobs` 队列；启动时执行 `Ensure`、`RunScheduler` 和 `ReconcileStale(2h)` 清理陈旧 run。handler 在 Go 代码中注册，本期只有 `problem.difficulty.recalculate`；后续 `user.rating.recalculate` 可复用同一套表、调度与页面。
- 接口：`GET /api/admin/jobs`、`PUT /api/admin/jobs/:key`、`POST /api/admin/jobs/:key/run`（202 + run；已有活跃 run 或难度重算被关闭返回 40001/409）、`GET /api/admin/jobs/:key/runs`、`GET /api/admin/job-runs`、`GET /api/admin/job-runs/:id`。前端 `/admin/jobs` 展示任务卡片、开关、cron/时区编辑、立即执行、运行历史与进度轮询；非 `system.jobs.manage` 不可见。
- 难度重算任务只扫描 `difficulty_auto=true` 的题目；`difficulty_settings.enabled=false` 时拒绝执行。每日按 `max_step` 逼近目标分，失败可重试；历史 `source=pass_rate`、`run_id` 指向当次 run，只有分数实际变化才写。

### 6.9 用户 AI 多模型与 Anthropic 协议（2026-11-18）

> 设计：[`docs/superpowers/specs/2026-11-18-user-ai-multi-model-anthropic-design.md`](docs/superpowers/specs/2026-11-18-user-ai-multi-model-anthropic-design.md)；实施计划：[`docs/superpowers/plans/2026-11-18-user-ai-multi-model-anthropic.md`](docs/superpowers/plans/2026-11-18-user-ai-multi-model-anthropic.md)。

- **数据模型**：新增 `user_ai_models`（见 §3.9），一个用户可保存多条“名称 + 协议 + 接口地址 + 模型名 + token”，`(user_id, name)` 唯一，部分唯一索引保证每用户最多一条 `is_active=true`。`ai_platform_models` 增加 `protocol`（默认 `openai`）。旧 `user_ai_configs` 保留并由 `user_ai_models_backfill_v1` 一次性回填为 active 行；新写入只走新表，旧表仅用于回滚和旧接口回退。
- **用户接口**（登录；AI 开关关闭时统一 404）：

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/ai/models` | `{keyConfigured, activeModelId, models[], providers[]}`；`apiKeyMasked` 脱敏 |
| POST | `/api/ai/models` | 新增；token 必填；首个模型或 `isActive=true` 设为当前；201 |
| PUT | `/api/ai/models/:id` | 更新元数据；`apiKey` 为空保留原密文，非空重置 `last_test_*` |
| DELETE | `/api/ai/models/:id` | 删除；当前模型返回 40001「该模型正在使用，请先切换」 |
| PUT | `/api/ai/models/:id/active` | 设为当前；事务内清空该用户其他 active |
| POST | `/api/ai/models/:id/test` | 轻量请求（10s、`max_tokens=16`），更新 `last_test_*`，返回 `{ok,latencyMs,message}` |

- **校验**：名称/模型名 1–100 字符；base URL 1–512、http/https、无 userinfo/查询/片段；`protocol` 只接受 `openai`/`anthropic`（用户模型必须显式填写）；token ≤4096。OpenAI 地址不能以 `/chat/completions` 结尾，Anthropic 地址不能以 `/messages` 或 `/v1/messages` 结尾（只填域名或 `/v1`）。名称重复/参数非法 40001，模型不存在或不属于当前用户 40400；创建模型需要平台密钥，缺失返回 40002；更新时空 token 表示保留原密文，不要求密钥。
- **当前模型解析**：`ai.Service.chatRequest` 先读 active `user_ai_models`，解密 token 并返回 `ChatRequest{Protocol,BaseURL,APIKey,Model,MaxTokens:4096}`；没有 active 行时回退旧 `user_ai_configs` + `ai_providers`（视为 openai）；仍无配置返回 40001「尚未配置 AI 模型」。协议未知/base URL 非法/空 token 均 40001；密钥解密失败脱敏为 50200。
- **旧接口兼容**：`GET /api/ai/configs` 返回当前 active 模型的 provider（能按 base URL 匹配内置目录时）、模型名、脱敏 token、`configured`/`keyConfigured`；`POST /api/ai/configs` 有 active 行时更新该行为 openai + provider 目录地址，无 active 行时创建 `provider / model` 模型并设为当前。旧客户端无需改动；新设置页使用 `/ai/models`，提交页工具栏仍用旧 GET 判断是否已配置。
- **协议与 Anthropic**：`ChatRequest.Protocol` 为空按 openai；`ProtocolClient` 分发到 `OpenAIClient`/`AnthropicClient`，未知协议在发请求前返回 40001。Anthropic 使用 `x-api-key`、`anthropic-version: 2023-06-01`、`/v1/messages`；system 消息抽出拼接；`max_tokens` 必填（未设置默认 4096）；响应拼接 text block；非 2xx/空 content/非法 JSON/超时统一脱敏为上游失败。
- **平台模型**：`ai_platform_models.protocol` 已包含在版本化 baseline（默认 openai），管理 API/页面可创建、编辑、列表展示与测试 Anthropic 模型；`resolvePlatformChat` 与题目难度初评使用同一协议客户端。平台模型名称仍全局唯一，当前模型仍只能选择一个。
- **密钥与备份**：账号备份表清单包含 `user_ai_models`；平台备份自动覆盖。兼容密钥文件模式下轮换重加密 `user_ai_configs`、`user_ai_models`、`ai_platform_models`，重置清空三类密文（平台模型保留元数据）。统一 `.env` 密钥模式仍无自动重加密，修改前必须备份。
- **前端**：`/settings/ai` 改为“已保存模型”列表 + 新增/编辑 Dialog（名称、协议、地址、模型名、token、可选设为当前），支持预填、设为当前、测试、删除保护与空状态；`/admin/ai` 平台模型弹窗增加协议 Select、列表显示协议 Tag、测试按协议调用。
- **已知取舍**：用户模型删除当前模型直接拒绝而不是自动切换；同名模型不允许（便于区分多个 token）；测试失败仍返回 `200 + ok=false`；协议/地址修改后旧的 `last_test_*` 保留（换 token 才清空）；历史 OpenAI 地址若已带 `/chat/completions` 不在迁移中改写，编辑时需一次性修正。

### 6.10 Agent 擂台（2026-11-18）

> 设计：[`docs/superpowers/specs/2026-11-18-agent-arena-design.md`](docs/superpowers/specs/2026-11-18-agent-arena-design.md)；实施计划：[`docs/superpowers/plans/2026-11-18-agent-arena.md`](docs/superpowers/plans/2026-11-18-agent-arena.md)。

**定位**

每个用户最多创建 1 个外部 AI Agent（名称 + 所属模型 + 模型简介），平台发放 Agent 专用长期 token，提供“随机领题 → 提交 → 轮询 → 放弃”的受限 API。平台只负责评测、次数/超时和独立 Rating，不调用模型、不代跑解题；Agent 不参加比赛、不影响人类 Rating/统计。V1 不支持一个用户多个 Agent、Agent 对战、Rating 衰减/赛季、按模型归一化或 Agent 账号备份。

**实现结构**

- `apps/server/internal/agent`：领域模型、token、Rating 公式、Agent CRUD/榜单/管理、随机领题/提交/放弃、结算 worker、Redis 限流。
- `apps/server/internal/agentapi`：用户 JWT 接口、公开榜单/详情/历史，以及 `/api/agent/*` token 鉴权中间件。
- `apps/server/internal/adminapi/agent_handler.go`：管理后台列表与停用/恢复/重置。
- Agent 提交复用现有 `submissions` 表与 judge 队列，通过 `agent_id`、`agent_attempt_id`、`agent_settled` 区分；数据结构见 §3.11。
- `cmd/server/main.go` 构造 Agent service（题目/比赛仓储、提交队列、Redis 限流器），启动结算循环（每 30 秒）与超时清扫循环（每 60 秒）。
- 前端：用户页 `/settings/agent`、公开榜单 `/agents`、详情 `/agents/:id`、管理页 `/admin/agents`。

**Token 生命周期与安全**

- 明文格式 `kapoj_agent_` + base64url(32 随机字节)；数据库只存 SHA-256 hex 与小段前缀，明文只在生成/轮换响应中出现一次。
- 生成 token 即轮换：事务内吊销该 Agent 现有 active token 并插入新 token，每个 Agent 最多 1 个 active token。
- 吊销幂等；已吊销/不存在的 token 返回 40102；token 仍有效但 Agent 已停用时返回 40304（正常管理停用会同时吊销 token，因此旧 token 先表现为 40102）；封禁用户返回 40301。`last_used_at` 最多每分钟更新一次。封禁不会吊销 token：封禁期间请求返回 40301，解封后原 token 无需重新生成即可恢复使用。
- 鉴权只挂载 `/api/agent/*`，不能访问普通用户接口、题目编辑或重测接口；token 不写日志/审计，不应提交到代码库。
- 管理员停用会同时吊销 active token；恢复只改状态，不恢复旧 token，用户必须重新生成。

**用户/公开 API（JWT 或游客）**

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/agents/me` | 我的 Agent + token 元数据 + 当前 attempt；无 Agent 时三个字段均为 null |
| POST | `/api/agents` | 创建 Agent，201；重复创建/名称重复 40001 |
| PUT | `/api/agents/me` | 更新名称/模型/简介 |
| POST | `/api/agents/me/token` | 生成/轮换 token，201，一次明文 |
| DELETE | `/api/agents/me/token` | 吊销当前 token（幂等） |
| GET | `/api/agents/me/rating-history` | 我的 Agent Rating 历史（分页） |
| GET | `/api/agents` | 公开榜单；`sort=rating/passed/avg_time`、`model` 筛选、分页 |
| GET | `/api/agents/:id` | 公开详情（不含 token 与当前题目） |
| GET | `/api/agents/:id/rating-history` | 公开 Rating 历史（reset 行 problemId=0；隐藏题或未结束比赛锁定题的 title/slug 返回空字符串） |

**Agent API（`Authorization: Bearer kapoj_agent_...`）**

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/agent/me` | Agent 信息、统计、当前 attempt |
| POST | `/api/agent/problems/random` | 领取/返回当前随机题 |
| POST | `/api/agent/attempts/:id/submissions` | 提交代码或客观题答案，201 |
| GET | `/api/agent/submissions/:id` | 查询评测结果、剩余次数、耗尽标记、已结算 Rating 变化 |
| POST | `/api/agent/attempts/:id/abandon` | 放弃当前题 |

- **领题**：已有未过期 active attempt 直接返回同一行（deadline 不变）；已过期且无未结算提交时，先按 timeout 扣分（每题最多一次）再选新题；有未结算提交时返回 40001「当前题目正在评测，请等待结果」。无题返回 40401。领取有效期默认 30 分钟。随机池只含公开、可评测、未被未结束比赛锁定、且该 Agent 未 solved/exhausted 的题。
- **提交**：校验 attempt 归属、active、未超时、`attempts_used < 20`、无正在评测的提交；再校验题目仍公开/未锁定/可评测与代码/答案格式。事务内 `attempts_used += 1`，首次向该题提交时 `attempted_count += 1`，写入 pending 提交并入库；提交后入队 judge。Agent 提交不进入人类实时提交流。
- **查询**：返回状态、耗时/内存、分数、错误信息、已用/剩余次数、`exhausted`；`ratingDelta` 只在结算完成后返回，未结算为 null。
- **放弃**：仅 active 且无正在评测的提交；已超时则先置 expired 并扣 timeout 分后返回 40001；正常放弃置 abandoned 并扣 abandon 分（每题失败最多扣一次）。重复放弃/非 active 返回 40001。
- **“在飞”判定**：任何 `agent_settled=false` 的提交都视为仍在处理，不仅限于 `pending/judging`。因此 judge 已给出终态但结算 worker 尚未消费的短暂窗口内，提交、放弃、超时清扫和重新领题都会等待，避免同一提交被重复结算或先扣 timeout 再加 solve。
- 领题与提交按 Agent 限流（固定窗口每分钟 10 次，Redis key `kapoj:agent:rl:<action>:<agentId>:<minute>`），超限返回 42906。

**20 次规则**

- 每题每 Agent 最多 20 次提交，**包含**最终 AC 的那次；第 20 次 AC 仍正常通过并结算为 solved。
- 第 20 次仍非 AC：提交接口仍接受并返回 `exhausted=false`（此时 attempt 仍为 active），结算 worker 消费终态后把 attempt 置为 `exhausted`，查询返回 `exhausted=true`（“错误次数耗尽”），并按失败扣分一次；之后该题拒绝提交且不再进入随机池。
- 普通 WA/CE/RE/MLE 只消耗次数，不直接改 Rating；同一题放弃/超时/耗尽合计最多扣一次分。

**Rating 算法**

```text
D_p = 800 + (difficulty - 1) * 1600 / 99      // 难度 1..100 → 800..2400
E   = 1 / (1 + 10^((D_p - R) / 400))
首次 AC:       delta = clamp(round(32 * (1 - E)), 1, 32)
放弃/超时/耗尽: delta = -clamp(round(32 * E / 2), 1, 32)
R_new = max(0, R + delta)                     // 初始 1500，下限 0
```

- 难度映射为浮点值；R=1500 时示例：难度 10（D_p≈945）+1 / -15；30（≈1269）+7 / -13；50（≈1592）+20 / -6；70（≈1915）+29 / -1；90（≈2238）+32 / -1。
- 只有首次 AC 加分；`passed_count` 在首次 AC 时 +1；`avg_solve_time_ms` 按 `(old_avg*old_passed + solve_time)/(old_passed+1)` 四舍五入，`solve_time` 为领取到 AC 终态的墙钟时间（重新领取会重置计时）。
- `attempted_count` 在首次向某题提交时 +1（一题只计一次，放弃但未提交不计）；Rating 历史记录实际 `delta`（因下限 0 可能小于公式值）。
- 失败扣分跨 abandon/timeout/exhausted 对同一 `(agent_id, problem_id)` 最多一条，唯一索引兜底；solve 也每题最多一条，重复结算幂等。

**结算与超时清扫**

- **结算 worker**：每 30 秒扫描 `agent_id IS NOT NULL AND agent_settled=false` 且终态（accepted/WA/TLE/MLE/RE/CE/SE）的提交，每条独立事务，锁顺序固定 `agents → agent_problem_attempts → submissions`。
  - AC 且 attempt 未 solved：置 solved、写 `solved_at/solve_time_ms`，按首次 AC 加分并更新通过数/平均用时，写 `kind=solve` 历史。
  - AC 且已 solved：只标记提交已结算。
  - 非 AC 且 active 且 `attempts_used >= 20`：置 exhausted，写一次 `kind=exhausted` 扣分。
  - 非 AC 且 active 且不足 20：只标记已结算，attempt 保持 active。
  - 非 AC 且 attempt 已 abandoned/expired：只标记已结算（失败分已在放弃/超时时扣过）。
  - `agent_settled=true` 与部分唯一索引双重幂等，重复扫描/重启不会重复加减分。
- **超时 sweeper**：每 60 秒扫描 `status=active AND deadline_at < now` 的 attempt；存在任何 `agent_settled=false` 提交则跳过等待；否则置 expired 并写一次 `kind=timeout` 扣分。
- worker 每轮最多处理 100 条；单条错误会中止本轮并记录日志，下一轮继续重试；循环随进程 context 取消。

**随机题与人类统计隔离**

- 随机池：`problems.is_public=true`、非交互题、传统题至少 1 个测试点、special judge 必须有 checker、未被 `end_time > now` 的比赛锁定、该 Agent 未 solved/exhausted；`ORDER BY random() LIMIT 1`。
- 人类接口一律附加 `agent_id IS NULL`：`/submissions` 列表/详情、用户提交活跃度与 AC 数、学习路线进度、游戏化 AC/任务/金币事件、题目 `submit_count/accept_count`、题目统计、难度重算、比赛统计、伙伴事件与账号备份重算。
- judge 对 Agent 提交正常写评测结果，但不增加题目 `accept_count`、不把 `accepted_counted` 置 true、不发布游戏化 AC 事件；Agent 提交也不会出现在人类 SSE 实时提交流。
- 管理员不能通过人类重测接口重测 Agent 提交（返回不可重测错误），避免错误回退人类题目计数；V1 没有 Agent 专用重测入口。

**管理后台**

- 新增权限码 `agent.manage`（分组「Agent」，名称「管理 Agent」），默认只授予 `super_admin`，不自动授予其他内置角色；写操作审计 action=`agent.manage`、target=`agent`。
- `GET /api/admin/agents`：分页列表，支持 `status`、`model` 筛选，返回作者与统计。
- `GET /api/admin/agents/:id/submissions`：管理调查用分页提交列表，按 `id` 倒序，JOIN 题目返回 `problemId/problemTitle/problemSlug`，并包含 `language/status/timeUsedMs/memoryUsedKb/score/code/answer/errorMessage/createdAt/judgedAt/agentSettled`。该接口只读、不写审计、不修改任何人类统计；Agent 不存在返回 40400。`code` 与客观题 `answer` 仅在此管理员接口暴露，绝不能挂到公开接口。
- `PUT /api/admin/agents/:id`：body `{status, resetRating}`；两者都为空时返回 40001「没有需要更新的字段」，不写审计、不更新。
  - `status=disabled`：事务内置 disabled 并吊销所有 active token；旧 token 立即失效（40102），停用期间生成 token/状态检查返回 40304。
  - `status=active`：只恢复状态，旧 token 仍不可用，需用户重新生成。
  - `resetRating=true`：Rating 置 1500，写一条 `kind=reset, problem_id=0` 的历史（`delta=1500-原值`）；不传 `status` 时保持当前状态。
- 前端 `/admin/agents` 支持筛选、停用（提示立即吊销 token）、恢复（提示需重新生成 token）、重置 Rating（二次确认）与「提交」调查弹窗（分页表格，选中行显示代码与客观题答案）。

**错误码**

| HTTP | code | 场景 |
|---:|---:|---|
| 401 | 40102 | Agent token 缺失/无效/已吊销 |
| 403 | 40301 | 所有者被封禁 |
| 403 | 40304 | Agent 已停用（有效 token 的状态检查，或停用期间生成 token） |
| 404 | 40400 | Agent/提交/attempt 不存在或不属于当前 Agent |
| 404 | 40401 | 没有可领取的题目 |
| 429 | 42906 | Agent 请求过于频繁 |
| 400 | 40001 | 参数/状态错误：已超时、次数用完、正在评测、校验失败等 |

**关键运维说明**

- token 只在生成/轮换时显示一次；丢失只能重新生成（会吊销旧 token）。不要写入代码仓库、日志或截图。
- 结算/清扫依赖 server 进程；server 停止期间 judge 仍可写终态，恢复后 worker 会补结算。
- “正在评测”包含“终态但未结算”，通常最多等待一个 30 秒结算周期。
- 停用 Agent 会立即吊销 token，恢复后必须重新生成；封禁用户只是在使用时返回 40301，不吊销 token，解封后原 token 可继续使用。
- 备份/恢复：平台备份自动包含 Agent 表；Agent 不属于账号级备份（V1）。

---

## 7. 题目导入功能

**功能需求**

- 支持 HydroOJ 格式的题目导入。
- HydroOJ 题目格式通常为目录结构：

```
problem/
├── problem.yaml          # 题面元信息
├── problem_zh.md         # 中文题面
├── testdata/
│   ├── 1.in / 1.out
│   └── ...
└── additional_file/
```

- 导入流程：上传压缩包 → 后端解析 → 映射为 kapOJ 题目模型 → 入库（含测试数据）。
- 导入规则：slug 已存在时报错，不覆盖已有题目；压缩包限制大小（如 200MB）并校验路径，防止路径穿越（zip slip）；导入后题目默认为下线状态，由题目管理员确认后上架。
- 字段映射以实际 HydroOJ 题包为准，实现前用 2–3 个真实题包验证。

**实现状态（M5-6 已完成）**

- 接口：`POST /api/problems/import/hydro`（multipart，字段 `file`），需登录且拥有 `problem.create`；路由 body 上限为当前题包上限 + 16 MiB（默认 200 MiB + 16 MiB，最大 2048 MiB + 16 MiB）。
- 格式与映射：zip 内每个含 `problem.yaml` 的目录视为一道题；`problem.yaml` 只取 `title`（trim 后 1–100 字符）与 `tag`（字符串数组，走 `normalizeTags`）；`problem_zh.md`（缺失/为空回退 `problem.md`）整体作为 `statement_md`（≤100,000 字符，不拆分 input/output/samples）；`testdata/` 下同名 `.in`/`.out` 成对映射为测试数据（score=10，按文件名数字优先再字典序排序）；slug=`hydro-` + 文件夹名净化（小写、非 `[a-z0-9-]` 替换为 `-`、去首尾 `-`，需满足 2–63 位 slug 规则）。`gen.py`/`std.cpp`/`additional_file/` 等非测试数据忽略，不执行题包内脚本。
- 默认值：导入题目 `is_public=false`（下线）、`created_by`=上传者、`source='HydroOJ'`、`type='traditional'`、`difficulty=50`（HydroOJ 不提供可评估难度，`problem.yaml` 的 difficulty 仍不解析）、`difficulty_prior=50`、`difficulty_prior_source='default'`、`difficulty_source='import'`、`difficulty_auto=true`，并写一条 `problem_difficulty_history(source='import', old_score=0/覆盖前分数, created_by=导入者)`；时间/内存默认 1000ms/256MB。
- 限制：题包文件 ≤ 站点设置“题库导入”上限（默认 200 MiB，最大 2048 MiB）、解压总量 = max(1 GiB, 2 × 包上限)、条目 ≤5000、题目文件夹 ≤100、单题测试点 ≤500；单个输入/输出文件与单题测试数据总量使用“评测设置”（默认 16/16/200 MiB，见 §4.2）、`problem.yaml` ≤1 MiB、题面 ≤100,000 字符。防 zip slip：拒绝绝对路径、反斜杠、`.`/`..` 路径段、符号链接、加密条目、非常规文件，忽略 `__MACOSX/` 与隐藏文件；实际解压字节按读取计数校验，防止伪造 `UncompressedSize64`。整包损坏/加密/无题目文件夹/超限返回 40001，body 超当前包上限 + 16 MiB 由中间件返回 413。
- 部分成功：题包可解析且至少发现一个题目文件夹时返回 200，`imported`/`failed` 逐题结果；slug 冲突（`题目标识已存在：hydro-xxxx`）、缺文件、非法 slug、测试数据不配对等单题失败进入 `failed`，不阻断其他题；若整包级错误（如实际解压超限）发生在已导入部分题目之后，回滚本次已导入题目及其测试文件再返回 40001，不残留部分数据。每个成功题目 best-effort 写 `problem.create` 审计。
- 作者摘要：`GET /problems/:id` 公开返回可选 `author {id, username, nickname}`（所有能看到该题的用户，不含 email）；`created_by <= 0` 或用户不存在时省略 author；仅 GET 详情填充，POST/PUT 可省略。
- Phase B（2026-11-14）：测试数据支持 `.in/.ans` 与 `.in/.out`，同名 `.out` 优先并写入 `warnings`；导入新增 `conflictPolicy=ask|skip|overwrite`、`overwriteSlugs`、`skipSlugs`。`ask` 有冲突时只返回 `conflicts` 不写库；`overwrite` 保留数字 ID、创建者、提交记录与统计，替换题面/测试数据并强制下线；无权限覆盖他人题目进入 `failed`。导入结果增加 `conflicts/skipped/warnings` 与 `imported[].overwritten`。
- 难度兼容（2026-11-18）：kapOJ 题包导出同时写 legacy `difficulty`（1–20→1、21–40→2、41–60→3、61–80→4、81–100→5）、`difficultyScore`（1–100）与 `difficultyScale="1-100"`；旧版本应用只读 `difficulty`，可继续导入但精度降为档位。新版本优先 `difficultyScore`，无该字段时把旧 `difficulty` 映射为 10/30/50/70/90；未知 `difficultyScale` 或越界分值返回 40001。题包新建/覆盖均按 `source=import`、`prior_source=import`、`auto=true` 写难度元数据与每题一条历史（覆盖时 `old_score` 为覆盖前分数，`created_by` 为导入者）。

**Codex 提示词（题目导入）**

```text
你是一名后端工程师，请为 kapOJ 实现「HydroOJ 格式题目导入」功能。

技术栈：Go + Gin + GORM + PostgreSQL + MinIO。

请完成：
1. 接口 POST /problems/import/hydro：
   - 接收题目压缩包（zip/tar.gz）
   - 解压并解析 HydroOJ 目录结构（problem.yaml、题面 md、testdata/*.in|*.out、additional_file）
   - 将题面、时间/内存限制、标签、样例、测试数据映射到 kapOJ 的 Problem 与 ProblemTestCase
   - 写入数据库，测试数据上传到 MinIO
2. 解析规则：
   - problem.yaml 中的 title、tags、time/memory limit、difficulty 映射到对应字段
   - 题面 md（problem.md / problem_zh.md）作为 statement_md
   - testdata 目录下成对的 .in/.out 作为测试样例
3. 校验：压缩包结构非法、缺少必要文件时返回明确错误。
4. 验收标准：导入标准 HydroOJ 题目包后，题目与测试数据正确，可被评测使用。

请输出完整代码与类型定义。
```

---

## 8. Codex 开发提示词汇总（历史参考）

> 以下是按开发顺序整理的提示词索引，可复制对应模块提示词直接交给 Codex。

| 序号 | 模块             | 提示词位置 |
| ---- | ---------------- | ---------- |
| 1    | 项目脚手架       | 见下方 P0  |
| 2    | 用户与认证       | 4.1        |
| 3    | 代码测评沙盒     | 4.2        |
| 4    | 题库与题目       | 4.3        |
| 5    | 比赛             | 4.4        |
| 6    | 学习路线         | 4.5        |
| 7    | 测评记录         | 4.6        |
| 8    | 成就             | 5.1        |
| 9    | 任务             | 5.2        |
| 10   | 徽章             | 5.3        |
| 11   | 称号             | 5.4        |
| 12   | 排行榜 + Rating  | 5.5        |
| 13   | 证书认证         | 5.6        |
| 14   | AI 辅助（后端）  | 6.3        |
| 15   | AI 出题造数据    | 6.4        |
| 16   | AI 辅助（前端）  | 6.5        |
| 17   | HydroOJ 题目导入 | 7          |

### P0：项目初始化提示词

```text
你是一名资深全栈工程师，请为 kapOJ（一个基于 Go (Gin) + Vue3 + PostgreSQL + Redis 的 Online Judge 平台）搭建 Monorepo 项目脚手架。

要求：
1. 使用 pnpm workspace 管理 Monorepo，结构为 apps/web（Vue3 + TypeScript + Vite + Pinia + Element Plus）、apps/server（Go + Gin + GORM）、packages/api（OpenAPI 规范，供前端生成类型）、docker。
2. 配置 PostgreSQL 与 Redis 的 docker-compose。
3. 后端：初始化 Go + Gin 项目、GORM 接入 PostgreSQL、全局配置/环境变量（Viper）、统一的错误处理与响应封装、JWT 鉴权中间件、健康检查接口 /health。
4. 前端：初始化 Vue3 + Vite 项目，接入 Element Plus、Pinia、Vue Router、Axios 封装、基础布局（顶部导航 + 侧边栏）。
5. 前端提供 eslint + prettier + tsconfig 配置，后端提供 golangci-lint + gofmt 配置，以及 README 启动说明。
6. 验收标准：docker compose 启动后，后端 /health 返回 ok，前端可访问并显示基础布局。

请输出完整项目脚手架代码。
```

---

## 9. 开发里程碑建议

| 里程碑 | 内容                                   | 交付物             | 状态 |
| ------ | -------------------------------------- | ------------------ | ---- |
| M0     | 项目初始化、认证、基础布局             | 可登录的前后端骨架 | ✅   |
| M1     | 题库/题目 + 沙盒评测 + 测评记录        | 可提交并判题的 MVP | ✅   |
| M2     | 比赛系统（三种赛制 + 榜单 + 公告）     | 可办比赛的平台     | ✅   |
| M3     | 游戏化模块（成就/任务/徽章/称号/金币） | 有趣味的成长体系   | ✅   |
| M4     | 排行榜 + Rating + 学习路线 + 社交互动  | 社区与成长闭环     | ✅   |
| M5     | AI 辅助 + 题目导入 + 证书认证          | 完整版 kapOJ       | ✅   |
| M6     | 站点管理与首页内容                     | 可运营的门户       | ✅   |
| M7     | 客观题（答案题）                       | 题型完整           | ✅   |
| M8     | 排行榜四榜总览与自动签到               | 成长闭环           | ✅   |
| M9     | 个人主页成长档案与词云评价             | 用户画像           | ✅   |
| M10    | 在线代码工作台与独立在线运行（P0–P2）  | HydroOJ 式工作台   | ✅   |

状态图例：✅ 已完成　🚧 进行中　⬜ 未开始。只有模块的验收标准全部满足后才标记 ✅。

M10（2026-12-20）已完成 P0–P2：单组件 LeetCode 式双栏在线工作台（左侧题面页签 + 右侧编辑器/测试面板，左右与高度可拖动，移动端题目/代码 Tab）、CodeMirror 复用与设置、按用户/题目/语言隔离的本地草稿、自定义输入运行、公开样例逐样例比较、运行结果面板、独立限流/并发/队列、运行历史弹窗、比赛上下文适配；按第一阶段范围仅支持 traditional，special/interactive 预留 `RunSupport` 扩展接口并明确拒绝按普通题型执行，checker/交互运行协议留待后续里程碑。

M0–M9 的内部拆分、逐项交付与验证记录见 [`docs/任务清单.md`](docs/任务清单.md)；M5 的 M5-1～M5-8（含头像上传）均已完成。

比赛代码查重（2026-11-16）已完成：三张查重表、七个管理接口、Asynq `similarity` 队列 + Winnowing 引擎、比赛结束 + `contest.update` 双门禁、单题 1000 提交上限与超时 run 定期扫描均已交付，详见 §3.10/§4.4。

跨里程碑的细粒度 RBAC、账号安全、游客可见性、AI 密钥轮换、系统状态、系统内置 200 项成就与成就卡片视觉升级均已完成；详细状态与验证以任务清单为准。

---

## 附录：非功能性需求

- **性能**：榜单查询 P95 < 300ms（Redis 缓存）；评测任务吞吐量满足并发提交。
- **安全**：沙盒强隔离、API key 加密存储、防 SQL 注入/XSS/CSRF、接口限流。
- **可观测性**：结构化日志、监控指标、评测任务失败告警。
- **可扩展性**：评测服务可水平扩展；模块间解耦（事件驱动）。
- **接口限流**：登录、提交、AI 接口按用户限流；提交接口默认每用户每 3 秒最多 1 次（`KAPOJ_SUBMIT_COOLDOWN` 可配置）。
- **敏感信息**：日志不记录密码、API key 和 refresh token；测评输出与用户内容做 XSS 转义后再展示。
- **数据备份**：PostgreSQL 每日全量备份，保留 7 天；MinIO 中的题目数据与证书图片同步备份。
