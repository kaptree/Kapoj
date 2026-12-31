# 公共组件视觉统一 Implementation Plan

> **For agentic workers:** Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 以靛蓝/钴蓝为主色，统一公共组件的视觉与交互状态，深浅两套主题都完整可用。

**Architecture:** 扩展现有 `tokens.css`（CSS 变量）与 `theme/preset.ts`（PrimeVue 预设），全局补充在 `styles/base.css`。不新增依赖，不改业务代码。

**Tech Stack:** Vue 3、PrimeVue 4、`@primeuix/themes`、Vitest、CSS 变量。

**Spec:** `docs/superpowers/specs/2026-12-31-ui-components-design.md`

## Global Constraints

- 深色主色 `#5b8cff`，浅色主色 `#2563eb`（以实际对比度微调，文本对比度 ≥ 4.5:1）。
- 深浅两套主题保留；`tokens.css` 与 `preset.ts` 必须同步修改。
- 不改业务逻辑、接口、路由、权限。不新增依赖。
- `--kapoj-info` 必须与主色明显区分。判题状态色与难度色不变。

## Review Focus

1. 切换深浅主题时，主色按钮、链接、焦点环都要跟随主题变化（不能残留旧青色）。
2. 减少动效设置开启时，按钮按下、弹窗缩放、Toast 位移不产生位移动画。
3. 禁用态的按钮与输入框仍可读（对比度不低于 3:1）。
4. 表格斑马纹与悬停行在两种主题下都能区分当前行。
5. `--kapoj-info` 与主色并排出现时仍能区分语义。

---

### Task 1: 颜色 Token 改为靛蓝

**Files:**
- Modify: `apps/web/src/styles/tokens.css`（`:root` 深色与 `:root:not(.app-dark)` 浅色的 `--kapoj-brand`、`--kapoj-primary*`、`--kapoj-info`、`--kapoj-border-focus`、`--kapoj-focus-ring` 相关变量）
- Modify: `apps/web/src/theme/preset.ts`（`semantic.primary` 色阶，`colorScheme.light/dark.primary`）
- Test: `apps/web/src/styles/tokens.spec.ts`

**Interfaces:**
- Produces: 色阶以 `#5b8cff`（dark 400）和 `#2563eb`（light 700）为锚点；`--kapoj-primary` 深色 `#5b8cff`、浅色 `#2563eb`。

- [ ] **Step 1: 更新 tokens.spec.ts 的主色断言**，断言深色 `--kapoj-primary` 为 `#5b8cff`、浅色为 `#2563eb`。运行测试确认失败。
- [ ] **Step 2: 修改 tokens.css 中主色与 focus 相关变量**，并把 `--kapoj-info` 改为与主色区分的色相（如深色 `#38bdf8` 保持但浅色用 `#0e7490` 之类，以实际渲染为准）。
- [ ] **Step 3: 修改 preset.ts 的 `semantic.primary` 色阶**，使 400 为 `#5b8cff`，500 为 `#3b6fe8`，700 为 `#2563eb`，并调整 50–950 色阶保持单调。
- [ ] **Step 4: 运行 `corepack pnpm --filter web test -- tokens`**，期望 PASS。

### Task 2: 公共组件状态统一

**Files:**
- Modify: `apps/web/src/theme/preset.ts`（`components.button`、`inputtext`、`textarea`、`card`、`select`、`dialog`、`tabs`、`datatable`、`paginator`、`tag`、`toast`、`tooltip`、`skeleton` 等预设项）
- Modify: `apps/web/src/styles/base.css`（`.p-datatable*`、`.p-tag`、`.app-paginator` 等现有覆盖，颜色改用 token）

**Interfaces:**
- Consumes: Task 1 的主色变量。

- [ ] **Step 1: 逐项审计预设**，列出缺少的状态（hover、focus、active、disabled、loading）。
- [ ] **Step 2: 补齐预设**，所有颜色引用 `{primary.*}` 或 `--kapoj-*`，不写死旧青色值。
- [ ] **Step 3: 在 base.css 中把 `.p-tag`、`.p-datatable`、`.app-paginator` 的硬编码颜色替换为 token**。
- [ ] **Step 4: 运行 `corepack pnpm --filter web test`**，期望全部通过；有快照或样式断言失败时，更新为新主色。

### Task 3: 减少动效与过渡统一

**Files:**
- Modify: `apps/web/src/styles/base.css`

- [ ] **Step 1: 增加 `@media (prefers-reduced-motion: reduce)` 块**，将按钮、卡片、弹窗、Toast 的 `transition` 与 `transform` 动画关闭或缩短到 0。
- [ ] **Step 2: 确认 `useReducedMotion` 的使用处与 CSS 保持一致**。
- [ ] **Step 3: 运行测试，期望 PASS。**

### Task 4: 验证

- [ ] **Step 1: 运行 `corepack pnpm --filter web test`、`corepack pnpm --filter web lint`、`corepack pnpm --filter web build`**，全部通过。
- [ ] **Step 2: 浏览器检查**首页、题目列表、题目详情、后台用户管理四个页面，深色与浅色各一张截图，确认无旧青色残留、焦点环可见、禁用态可读。
- [ ] **Step 3: 更新 `docs/开发日志.md`** 记录本次变更与待办。
