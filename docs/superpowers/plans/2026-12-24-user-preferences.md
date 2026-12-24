# 用户偏好设置 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在右上角用户菜单增加「偏好设置」页面，主题、默认编程语言与按语言代码模板保存到账号并在提交页/在线编写页生效。

**Architecture:** 后端新增 `user_preferences` 表与 `GET/PUT /api/users/me/preferences`；前端新增 Pinia `preferences` store 与 `/settings/preferences` 页面，将两处硬编码代码模板抽到 `utils/codeTemplates.ts`，提交页和工作区读取 store 的默认语言与模板。

**Tech Stack:** Go + Gin + GORM + PostgreSQL + OpenAPI/TypeScript generator；Vue 3 + Pinia + PrimeVue 4 + Vitest。

**Spec:** `docs/superpowers/specs/2026-12-24-user-preferences-design.md`

## Global Constraints

- 默认语言仅支持 `c` / `cpp` / `python3` / `java` / `go`；主题仅支持 `dark` / `light`。
- 单个模板 UTF-8 字节 ≤ 16 KiB，模板总大小 ≤ 64 KiB；空模板回退默认模板。
- 偏好接口必须登录（`RequireAuth`），未登录用户主题切换继续使用本地 `kapoj.theme`。
- 自定义模板只在没有本地草稿时作为初始代码，不覆盖既有草稿。
- 不修改判题、提交、在线运行后端业务逻辑；不引入新的前端依赖。

## Review Focus

- 退出登录再登录另一个账号时，前一个账号的默认语言/模板不得残留在内存或草稿中。
- 刷新提交页/工作区时偏好接口尚未返回，加载完成后应切换到账号默认语言并补填无草稿语言的模板。
- 模板超长、非法语言或非法主题应由后端拒绝并返回 40001，前端预校验并提示。
- 已有 localStorage 草稿即使模板已修改也不能被覆盖。
- 未登录或偏好接口失败时，提交页仍应使用默认语言和默认模板正常工作。

---

### Task 1: 后端 migration + preferences 包

**Files:**
- Create: `apps/server/migrations/0015_user_preferences.up.sql`, `.down.sql`
- Create: `apps/server/internal/preferences/{model,repository,service,dto}.go`
- Test: `apps/server/internal/preferences/service_test.go`

**Interfaces:**
- Produces: `preferences.NewGormRepository(*gorm.DB) *Repository`、`preferences.NewService(*Repository) *Service`、
  `(*Service).Get(ctx, userID int64) (*View, error)`、`(*Service).Update(ctx, userID int64, in Input) (*View, error)`；
  `View{Theme string, DefaultLanguage string, CodeTemplates map[string]string}`。

- [ ] 写失败测试：默认值、PUT/GET 持久化、非法主题/默认语言/模板语言/单模板与总大小拒绝。
- [ ] 运行 `go test ./internal/preferences/ -run TestPreferences -v` 确认失败。
- [ ] 新增迁移与 service/repository/model 实现，更新 `get` 无记录返回默认值、`update` upsert。
- [ ] 运行测试通过（数据库测试需 `KAPOJ_TEST_DATABASE_URL`，未设置时跳过）。

### Task 2: 后端 API + OpenAPI + 路由接入

**Files:**
- Create: `apps/server/internal/preferencesapi/{handler.go,handler_test.go}`
- Modify: `apps/server/internal/router/router.go`
- Modify: `packages/api/openapi.yaml`，运行 `pnpm gen:api`

**Interfaces:**
- Produces: `GET/PUT /api/users/me/preferences`；OpenAPI `UserPreferences` / `UserPreferencesInput` / `UserPreferencesResponse`。

- [ ] 写失败 handler 测试：未登录 401、默认 GET、PUT 保存后 GET 一致、非法输入 40001。
- [ ] 接入路由与 OpenAPI，生成 `schema.d.ts`。
- [ ] `go test ./internal/preferencesapi/ ./internal/router/` 通过；`pnpm gen:api` 成功。

### Task 3: 前端模板常量 + preferences store + API

**Files:**
- Create: `apps/web/src/utils/codeTemplates.ts`、`apps/web/src/utils/codeTemplates.spec.ts`
- Create: `apps/web/src/api/preferences.ts`
- Modify: `apps/web/src/api/types.ts`
- Create: `apps/web/src/stores/preferences.ts`、`apps/web/src/stores/preferences.spec.ts`

**Interfaces:**
- `DEFAULT_CODE_TEMPLATES: Record<CodeSubmissionLanguage, string>`
- `MAX_CODE_TEMPLATE_BYTES = 16384`、`MAX_CODE_TEMPLATES_TOTAL_BYTES = 65536`
- `byteLength(value: string): number`、`customCodeTemplates(templates): Partial<Record<CodeSubmissionLanguage,string>>`
- `usePreferencesStore()`：`theme`、`defaultLanguage`、`templates`、`loaded`、`loading`、`saving`、`load()`、`save(input)`、`setTheme(mode)`、`toggleTheme()`、`templateFor(lang)`、`reset()`。

- [ ] 写失败测试：默认模板回退、custom 过滤、load 应用服务器偏好、save 调 PUT、setTheme 本地生效并同步已登录账号、reset 清空为默认。
- [ ] 实现并运行 `vitest run src/utils/codeTemplates.spec.ts src/stores/preferences.spec.ts` 通过。

### Task 4: 偏好设置页 + 路由 + 用户菜单 + 主题切换同步

**Files:**
- Create: `apps/web/src/views/PreferencesView.vue`、`PreferencesView.spec.ts`
- Modify: `apps/web/src/router/index.ts`、`apps/web/src/components/UserMenu.vue`、`UserMenu.spec.ts`、`apps/web/src/components/ui/AppThemeToggle.vue`、`apps/web/src/App.vue`

- [ ] 写失败测试：用户菜单包含「偏好设置」并可导航；偏好页加载/切换主题/改默认语言/编辑模板/恢复默认/保存/超限校验。
- [ ] 实现页面、路由（`/settings/preferences`，`requiresAuth`，`hideCompanionDock`）、菜单项、`App.vue` 登录态加载与登出重置、主题切换同步。
- [ ] 运行相关 vitest 通过。

### Task 5: 提交页与在线编写页使用偏好

**Files:**
- Modify: `apps/web/src/views/SubmitView.vue`、`apps/web/src/views/WorkspaceView.vue`
- Modify tests: `SubmitView.spec.ts`、`SubmitView.workspace.spec.ts`

- [ ] 写失败测试：已登录偏好指定 python3 与自定义模板时，首次进入提交页/工作区默认选中 python3 且使用自定义模板；已有草稿不被覆盖。
- [ ] 去掉两处硬编码模板，改用 `preferences.templateFor`，初始语言取 `preferences.defaultLanguage`，偏好加载完成后补填无草稿语言并应用默认语言（用户手动切换后不覆盖）。
- [ ] 运行 SubmitView/Workspace 相关测试通过。

### Task 6: 文档与全量验证

- [ ] 更新 `DEVELOPMENT.md`（§2 前端共享组件、§3 数据表、§4.1/4.2 或用户模块接口）、`docs/开发日志.md`。
- [ ] 后端 `go test ./...`（含数据库测试如可用）、`go vet ./...`；前端 `vitest run`、`lint`、`vue-tsc`/`build`。
- [ ] 本地重建并验证页面：登录后保存偏好、刷新仍生效、提交页/工作区使用默认语言与模板。
