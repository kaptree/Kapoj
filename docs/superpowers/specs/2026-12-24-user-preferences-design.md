# 用户偏好设置（账号同步）设计

## 目标

在右上角用户菜单增加「偏好设置」入口，进入 `/settings/preferences` 页面，可设置：

- 日夜间主题（`dark` / `light`）
- 默认编程语言（`c` / `cpp` / `python3` / `java` / `go`）
- 按语言自定义代码模板（每种语言独立编辑，可恢复默认）

偏好数据保存到后端并随账号同步，登录后跨设备生效；未登录用户仍可继续使用本地主题切换。

## 非目标

- 不新增界面语言/i18n 切换（当前项目没有 i18n 系统）。
- 不改变判题、提交、在线运行的后端业务逻辑。
- 不新增模板变量/占位符语法，模板就是提交页与在线编写页首次打开时的初始代码。
- 自定义模板不会覆盖浏览器里已有的代码草稿；只在没有草稿时作为初始内容。

## 方案选择

1. **后端 `user_preferences` 表 + `GET/PUT /api/users/me/preferences`（采用）**：满足账号同步；主题、默认语言为结构化列，代码模板为 `jsonb`（语言 → 模板字符串）。
2. 单列 JSON 存全部偏好：实现少，但主题/默认语言无法直接约束和查询；不采用。
3. 只存浏览器 `localStorage`：不需要后端，但用户明确要求账号同步；不采用。

## 后端设计

- 新迁移 `0015_user_preferences`：`user_preferences(user_id PK FK users ON DELETE CASCADE, theme varchar(10) default 'dark', default_language varchar(20) default 'cpp', code_templates jsonb default '{}', created_at, updated_at)`。
- 新 `internal/preferences` 包（model / repository / service）：
  - 未创建记录时返回默认偏好 `{ theme: 'dark', defaultLanguage: 'cpp', codeTemplates: {} }`。
  - 更新校验：`theme ∈ {dark, light}`；`defaultLanguage ∈ {c, cpp, python3, java, go}`；模板 key 必须是上述语言；单模板 UTF-8 字节 ≤ 16 KiB，总模板 ≤ 64 KiB；空模板回退默认模板（存储可省略该 key）。
  - `PUT` 为完整替换，返回最新偏好。
- 新 `internal/preferencesapi`：`GET /users/me/preferences`、`PUT /users/me/preferences`，均要求登录（`RequireAuth`），接入 `router.go`。
- 更新 `packages/api/openapi.yaml` 并运行 `pnpm gen:api` 生成 `schema.d.ts`。

## 前端设计

- 新增 `api/preferences.ts` 与 `utils/codeTemplates.ts`：集中 5 种语言的默认模板、语言列表与字节长度校验。
- 新增 Pinia `stores/preferences.ts`：
  - 默认值来自集中常量；登录后调用 `load()` 拉取并应用主题；退出登录清空为默认值，避免账号间串用。
  - `save()` 调用 `PUT` 并同步本地状态与主题。
  - `setTheme()` 供右上角主题切换复用：本地立即生效，已登录时异步同步到账号。
  - `templateFor(language)` 返回自定义模板或默认模板。
- `App.vue` 监听登录用户变化触发 `preferences.load()`；`AppThemeToggle` 改用偏好 store 的 `setTheme()` 以同步账号。
- 新增 `PreferencesView.vue`（`/settings/preferences`，`requiresAuth`，表单页隐藏悬浮伙伴）：
  - 外观：亮色 / 暗色选择。
  - 代码偏好：默认编程语言下拉。
  - 代码模板：按语言切换编辑区（等宽 `Textarea`），显示字节计数/上限，每语言「恢复默认」，保存时校验并提示。
  - 保存按钮调用 store 保存并 toast 成功/失败。
- `UserMenu.vue` 增加「偏好设置」菜单项（`pi pi-cog`）。
- `SubmitView.vue` / `WorkspaceView.vue`：
  - 默认语言改为读取偏好 store（保证合法值，加载完成后若用户未手动切换则应用默认语言）。
  - 初始模板改为 `preferences.templateFor(language)`，去掉两处重复的硬编码模板。
  - 已有 localStorage 草稿保持不变，不受模板变更影响。

## 文件影响

- 后端：`apps/server/migrations/0015_*`、`internal/preferences/*`、`internal/preferencesapi/*`、`internal/router/router.go`、对应测试。
- API：`packages/api/openapi.yaml`、`apps/web/src/api/schema.d.ts`。
- 前端：`api/preferences.ts`、`utils/codeTemplates.ts`、`stores/preferences.ts`、`views/PreferencesView.vue`、`views/{SubmitView,WorkspaceView}.vue`、`components/UserMenu.vue`、`components/ui/AppThemeToggle.vue`、`App.vue`、`router/index.ts` 及测试。
- 文档：`DEVELOPMENT.md`、`docs/开发日志.md`。

## 验证

- 后端 Go 单测：默认值、保存/读取、非法主题/语言/模板大小校验、鉴权。
- 前端 vitest：偏好 store（加载/保存/主题同步/模板回退）、偏好页表单与校验、提交页/工作区默认语言与模板、用户菜单入口。
- 手动：登录后修改主题/默认语言/模板 → 保存 → 刷新与重新登录仍生效；提交页/工作区首次打开使用默认语言与模板；已有草稿不被覆盖。
- 全量 `go test`、前端 `vitest run`、`lint`、`build`。
