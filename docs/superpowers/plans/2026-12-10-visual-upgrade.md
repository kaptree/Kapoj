# kapOJ 全站 UI 视觉升级（第一阶段）· 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在不动后端/业务逻辑的前提下，先建立 kapOJ 的品牌层（tokens + PrimeVue preset + 背景光晕），再打磨首页 / 题库 / 题目详情 / 比赛 / 排行榜五个代表页面，各赋予一个视觉签名。

**Architecture:** 纯前端 CSS/组件增强。颜色与动效全部走 `tokens.css` 变量 + `preset.ts`；每页在其 SFC `<style scoped>` 内落地签名，复用 `AppSurface` / `AppPageHeader` / `AppDifficultyTag` 等共享组件，不改信息架构与数据流。

**Tech Stack:** Vue 3 + TypeScript + Vite + Pinia + PrimeVue 4.5.5 + CodeMirror 6（本阶段不碰编辑器）; Vitest + @vue/test-utils（组件/源码断言）。

**Spec:** `docs/superpowers/specs/2026-12-09-visual-upgrade-design.md`（本计划据此展开，执行者两份一起读）

## Global Constraints

以下每一条对所有任务隐式生效，任务内不再重复：

- 版本锁定 PrimeVue `4.5.5`；不引入任何新依赖（组件库、图表库、图标库一律禁止）。
- 颜色只写在 `apps/web/src/styles/tokens.css`；`preset.ts` 与其同步；SFC 内不写散落 hex（`--kapoj-*` 之外的颜色禁止新增）。
- 主题系统沿用 `theme.ts` + `.app-dark` + localStorage `kapoj.theme`，不另建切换系统。
- 每个新增样式必须同时有暗色与亮色两套（tokens 的 `:root` 与 `:root:not(.app-dark)`）。
- 动画 140–240ms；新增任何位移/过渡/闪烁必须包在 `@media (prefers-reduced-motion: reduce)` 内关闭。
- 不改路由 path/name/meta、Pinia store、API 请求/响应、权限判断、SSE、localStorage 草稿、分页/筛选 query 同步。
- 移动端 ≤640px 不得出现页面级横向滚动（表格继续走 `.p-datatable-table-container { overflow: visible }` + 外层滚动容器模式）。
- 验收命令（每个任务收尾都要跑，且必须全绿）：
  - `corepack pnpm --filter web test`
  - `corepack pnpm --filter web lint`
  - `corepack pnpm --filter web build`

## Review Focus

以下是最可能"咬到真人用户"、但任何单个任务测试都没直接覆盖的输入类/失败模式。每条在对应任务里补一个测试钉住它。

1. **亮色模式可读性**：任何新 token/样式缺亮色变体，或切主题后卡片残留旧色 → 任务 1 的 tokens.spec 断言每个新 token 在两种主题各出现 ≥2 次；各页任务用 `var(--kapoj-*)` 而非硬编码色。
2. **移动端横向溢出**：新区域（难度快捷筛选、比赛 spotlight、码榜终端窗格）在 390px 宽下换行/折叠，不产生页面级横向滚动 → 任务 5/7/8 各补一条 `find('.problem-page/.contests-page/.leaderboard-page').classes()` 与容器结构断言 + 手动浏览器验收记录。
3. **"已通过"标记缺数据**：`ProblemListItem` 没有"当前用户是否已通过"字段（见 schema.d.ts `ProblemListItem`），按约束禁止改后端 → 任务 5 把"已通过勾选"明确标记为 **deferred**，不实现、不伪造，只落地其余可用项。
4. **业务回归**：题库的 URL query 同步/批量管理、比赛的管理员操作、排行榜的懒加载与失败重试，不得因改样式被破坏 → 每个页任务的验收步骤明确要求"该页既有 spec 全部保持绿色"。
5. **prefers-reduced-motion**：光晕、倒计时、码榜光标闪烁在减弱动效下必须静止 → 每个页任务在 SFC 内新增的动画都要有 reduce 分支，码榜闪烁（任务 8）尤其点名。

---

## 阶段一：品牌层

### Task 1: 补全设计 tokens

**Files:**
- Modify: `apps/web/src/styles/tokens.css`
- Test: `apps/web/src/styles/tokens.spec.ts`

**Interfaces:**
- Produces（后续任务引用）: `--kapoj-radius-xl`、`--kapoj-shadow-xs`、`--kapoj-shadow-lg`、`--kapoj-aura-primary`、`--kapoj-aura-kapo`、`--kapoj-grid-dot`（每个都在 `:root` 与 `:root:not(.app-dark)` 各定义一次）

- [ ] **Step 1: 写失败测试**

在 `tokens.spec.ts` 现有 `describe` 内新增一个 `it`（沿用已读 `tokens` 源码变量的既有模式）：

```ts
it('defines the visual-upgrade tokens in both themes', () => {
  const required = [
    '--kapoj-radius-xl:',
    '--kapoj-shadow-xs:',
    '--kapoj-shadow-lg:',
    '--kapoj-aura-primary:',
    '--kapoj-aura-kapo:',
    '--kapoj-grid-dot:',
  ]
  for (const token of required) {
    expect(tokens.split(token).length - 1).toBeGreaterThanOrEqual(2)
  }
})
```

- [ ] **Step 2: 跑测试确认失败**

Run: `corepack pnpm --filter web test -- src/styles/tokens.spec.ts`
Expected: FAIL — `--kapoj-radius-xl:` 等未定义，`split(...).length - 1` 为 0。

- [ ] **Step 3: 在 `tokens.css` 补 token**

`--kapoj-radius-xl: 16px`（追加到 Radii 块）；`--kapoj-shadow-xs`、`--kapoj-shadow-lg`（追加到 Effects 块）；`--kapoj-aura-primary`、`--kapoj-aura-kapo`、`--kapoj-grid-dot`（新增 Background 装饰块）。暗色为径向光晕（品牌青约 10%、kAPO 红约 7%），亮色对应降为约 5% / 3%；`--kapoj-grid-dot` 暗色 `rgb(148 163 184 / 5%)`、亮色 `rgb(23 43 77 / 4%)`。两套都写，缺一不可。

- [ ] **Step 4: 跑测试确认通过**

Run: `corepack pnpm --filter web test -- src/styles/tokens.spec.ts`
Expected: PASS

- [ ] **Step 5: 收尾 + 提交**

Run: `corepack pnpm --filter web build`（确认 vue-tsc 不因 CSS 报错）
Commit:
```bash
git add apps/web/src/styles/tokens.css apps/web/src/styles/tokens.spec.ts
git commit -m "feat(ui): add visual-upgrade design tokens (radius-xl, elevation, aura)"
```

### Task 2: 补全 PrimeVue preset

**Files:**
- Modify: `apps/web/src/theme/preset.ts`
- Test: `apps/web/src/theme/preset.spec.ts`（新建）

**Interfaces:**
- Consumes: 无（preset 引用 `@primeuix/themes` 语义 token）
- Produces: `KapojPreset.components` 下新增 `datatable` / `dialog` / `inputtext` / `select` / `textarea` / `tag` / `tabs` / `paginator` / `drawer` / `tooltip` / `message` / `toast` / `menu` / `avatar`；`dialog.root.borderRadius = '14px'`，`inputtext`/`select`/`textarea` 的 `root.borderRadius = '8px'`，`tag.root.borderRadius = '6px'`

- [ ] **Step 1: 写失败测试**

新建 `apps/web/src/theme/preset.spec.ts`：

```ts
import { describe, expect, it } from 'vitest'
import { KapojPreset } from './preset'

describe('KapojPreset', () => {
  it('extends the component tokens', () => {
    expect(KapojPreset.components.button.root.borderRadius).toBe('8px')
    for (const key of [
      'datatable', 'dialog', 'inputtext', 'select', 'textarea', 'tag',
      'tabs', 'paginator', 'drawer', 'tooltip', 'message', 'toast', 'menu', 'avatar',
    ]) {
      expect(KapojPreset.components[key]).toBeDefined()
    }
    expect(KapojPreset.components.dialog.root.borderRadius).toBe('14px')
    expect(KapojPreset.components.inputtext.root.borderRadius).toBe('8px')
    expect(KapojPreset.components.tag.root.borderRadius).toBe('6px')
  })
})
```

- [ ] **Step 2: 跑测试确认失败**

Run: `corepack pnpm --filter web test -- src/theme/preset.spec.ts`
Expected: FAIL — `KapojPreset.components.dialog` 等为 `undefined`（或 radius 非 14px）。

- [ ] **Step 3: 在 `preset.ts` 的 `components` 补组件**

沿用文件内 `button`/`card` 的 token 路径写法（`components.<name>.<section>.<token>`），新增：`dialog`（`root.borderRadius: '14px'`、圆角/阴影取语义 token）；`inputtext`/`select`/`textarea`（`root.borderRadius: '8px'`）；`tag`（`root.borderRadius: '6px'`）；`tabs`（激活条背景指向 `{primary.color}`）；`datatable`（表头底色、行 hover 指向 `{surface.*}`）；`paginator`/`drawer`/`tooltip`/`message`/`toast`/`menu`/`avatar` 各补最小圆角/背景/过渡（过渡 180ms）。颜色一律用 `{primary.*}` / `{surface.*}` 语义引用，不写 hex。若某组件的确切 token 子键在 PrimeVue 4.5.5 下与假设不同，以 `button`/`card` 在文件中的实际结构为准调整，并保持测试断言值（radius）不变。

- [ ] **Step 4: 跑测试确认通过**

Run: `corepack pnpm --filter web test -- src/theme/preset.spec.ts`
Expected: PASS

- [ ] **Step 5: 收尾 + 提交**

Run: `corepack pnpm --filter web build`（preset 类型须通过 vue-tsc）
Commit:
```bash
git add apps/web/src/theme/preset.ts apps/web/src/theme/preset.spec.ts
git commit -m "feat(ui): extend PrimeVue preset across core components"
```

### Task 3: 全局背景光晕层

**Files:**
- Modify: `apps/web/src/components/layout/AppShell.vue`
- Test: `apps/web/src/components/layout/AppShell.spec.ts`（新建，源码存在性断言，仿 `tokens.spec.ts`）

**Interfaces:**
- Consumes: `--kapoj-aura-primary`、`--kapoj-aura-kapo`（Task 1）

- [ ] **Step 1: 写失败测试**

新建 `apps/web/src/components/layout/AppShell.spec.ts`：

```ts
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

const src = readFileSync('src/components/layout/AppShell.vue', 'utf8')

describe('AppShell background', () => {
  it('adds a brand aura layer referencing the aura tokens', () => {
    expect(src).toContain('.app-shell::after')
    expect(src).toContain('--kapoj-aura-primary')
    expect(src).toContain('--kapoj-aura-kapo')
  })
})
```

- [ ] **Step 2: 跑测试确认失败**

Run: `corepack pnpm --filter web test -- src/components/layout/AppShell.spec.ts`
Expected: FAIL — 源码不含 `.app-shell::after` / aura token。

- [ ] **Step 3: 在 `AppShell.vue` 加光晕层**

在 `<style scoped>` 里、现有 `.app-shell::before`（网格）旁新增 `.app-shell::after`：`position: fixed; inset: 0; z-index: -1; pointer-events: none;`，`background` 由 `var(--kapoj-aura-primary)` 与 `var(--kapoj-aura-kapo)` 两段 radial-gradient 叠加（品牌青在右上、kAPO 红在左下，暗/亮强度由 token 决定，本文件不再写具体色值）。确保与既有网格层不互相覆盖、不遮挡内容。

- [ ] **Step 4: 跑测试确认通过**

Run: `corepack pnpm --filter web test -- src/components/layout/AppShell.spec.ts`
Expected: PASS

- [ ] **Step 5: 收尾 + 提交**

Run: `corepack pnpm --filter web test`（确认 DefaultLayout/AdminLayout 等既有布局 spec 仍绿）
浏览器手验：暗/亮各看一次首页，光晕可见但不刺眼、不挡字。
Commit:
```bash
git add apps/web/src/components/layout/AppShell.vue apps/web/src/components/layout/AppShell.spec.ts
git commit -m "feat(ui): add brand aura background layer to app shell"
```

---

## 阶段二：五个代表页面

### Task 4: 首页「个人竞技控制台」增强

**Files:**
- Modify: `apps/web/src/views/HomeView.vue`
- Test: `apps/web/src/views/HomeView.spec.ts`（扩展）

**Interfaces:**
- Consumes: `--kapoj-aura-*`（可选）、既有 `site.home` / `homeData` 数据结构（不变）

- [ ] **Step 1: 写失败测试**

在 `HomeView.spec.ts`（沿用其现有 mount 辅助函数）新增：

```ts
it('renders the hero code-art decorative layer', () => {
  // 断言首页 Hero 区出现 data-test="hero-code-art" 装饰层元素
  expect(wrapper.find('[data-test="hero-code-art"]').exists()).toBe(true)
})
```

- [ ] **Step 2: 跑测试确认失败**

Run: `corepack pnpm --filter web test -- src/views/HomeView.spec.ts`
Expected: FAIL — 找不到 `[data-test="hero-code-art"]`。

- [ ] **Step 3: 增强 Hero + Rating 曲线**

在 `HomeView.vue` 的 Hero 区新增一个 `data-test="hero-code-art"` 的装饰层（`aria-hidden="true"`），用等宽字体/抽象代码行/算法路径符号做视觉层次，颜色只引 `--kapoj-*`（`--kapoj-primary-soft`、`--kapoj-border`、`--kapoj-font-mono`）；给 Rating 趋势 SVG 的 polyline 之下补一条面积填充 path（fill 用 `color-mix(in srgb, var(--kapoj-brand) 18%, transparent)`），不改 `ratingChart` 计算逻辑、不改任何数据字段。游客态保持完整。所有新增位移/入场动画加 `prefers-reduced-motion` 分支。

- [ ] **Step 4: 跑测试确认通过**

Run: `corepack pnpm --filter web test -- src/views/HomeView.spec.ts`
Expected: PASS（新测试 + 既有 HomeView 3 条测试全绿）

- [ ] **Step 5: 收尾 + 提交**

Run: `corepack pnpm --filter web build`
浏览器手验：暗/亮各看首页；记录"平台状态面板是否更像终端读数、Hero 层次是否增强"。
Commit:
```bash
git add apps/web/src/views/HomeView.vue apps/web/src/views/HomeView.spec.ts
git commit -m "feat(ui): deepen home hero and rating chart visual layering"
```

### Task 5: 题库「算法竞技场」

**Files:**
- Modify: `apps/web/src/views/ProblemListView.vue`
- Test: `apps/web/src/views/ProblemListView.spec.ts`（扩展）

**Interfaces:**
- Consumes: `DIFFICULTY_BANDS`（`@/utils/difficulty`，含 `value/label/min/max`）、`ProblemListItem`（字段：`id/title/tags/difficulty/submitCount/acceptCount/isPublic`）
- Produces: 难度快捷筛选把 `difficultyMin`/`difficultyMax` 映射到某个 band 的 `min`/`max` 并写回 route query（复用既有 `go()`）；通过率细进度条 `pct = submitCount ? round(accept/submit*100) : 0`

- [ ] **Step 1: 写失败测试**

在 `ProblemListView.spec.ts`（沿用其既有 mount/mock 模式）新增：

```ts
it('renders the difficulty quick filter and acceptance progress bar', () => {
  // 5 个 band 芯片（入门/普及/提高/省选/NOI）都出现
  for (const label of ['入门', '普及', '提高', '省选', 'NOI']) {
    expect(wrapper.find('[data-test="difficulty-quick"]').text()).toContain(label)
  }
  // 通过/提交列出现进度条元素（可对某行断言 .accept-progress 存在）
  expect(wrapper.find('.accept-progress').exists()).toBe(true)
})
```

- [ ] **Step 2: 跑测试确认失败**

Run: `corepack pnpm --filter web test -- src/views/ProblemListView.spec.ts`
Expected: FAIL — 无 `[data-test="difficulty-quick"]` / `.accept-progress`。

- [ ] **Step 3: 落地题库签名**

`ProblemListView.vue`：① 筛选区加一行 `data-test="difficulty-quick"` 的 5 个 band 芯片（标签取 `DIFFICULTY_BANDS[].label`，点击把 `difficultyMin=band.min`、`difficultyMax=band.max` 写入并通过既有 `go({ page: 1 })` 同步 query；当前命中 band 高亮）。② "通过/提交"列加 `.accept-progress` 细进度条（`pct` 值、颜色 `--kapoj-primary`、`role="progressbar"` + `aria-valuenow`）。③ 表格行左侧/编号用难度档色（复用 `difficultyBand()` 映射到 `--kapoj-difficulty-1..5`）做一条细色带。④ hover 轻反馈、移动端题目卡片保持。⑤ **"已通过勾选"标记为 deferred**：`ProblemListItem` 无 solved 字段，本轮不实现（见 Review Focus 3），其余项照做。

- [ ] **Step 4: 跑测试确认通过**

Run: `corepack pnpm --filter web test -- src/views/ProblemListView.spec.ts`
Expected: PASS（新测试 + 既有 6 条测试全绿，query 同步/批量管理/空态/错误重试不被破坏）

- [ ] **Step 5: 收尾 + 提交**

Run: `corepack pnpm --filter web build`
浏览器手验：暗/亮；390px 下难度芯片换行不横向溢出；记录"已通过勾选 deferred"。
Commit:
```bash
git add apps/web/src/views/ProblemListView.vue apps/web/src/views/ProblemListView.spec.ts
git commit -m "feat(ui): problem list difficulty quick filter + acceptance progress"
```

### Task 6: 题目详情「双栏工作台」细化

**Files:**
- Modify: `apps/web/src/views/ProblemDetailView.vue`
- Test: `apps/web/src/views/ProblemDetailView.spec.ts`（扩展）

**Interfaces:**
- Consumes: `ProblemDetail`（含 `samples`）、既有 `AppDifficultyTag`、`useTheme().isDark`（Markdown 主题，不变）

- [ ] **Step 1: 写失败测试**

在 `ProblemDetailView.spec.ts`（沿用其既有 mount 模式）新增：

```ts
it('renders sample blocks with a copy affordance', () => {
  // 每组样例输出为独立代码区：断言 .sample-block 存在且每组含复制按钮（.sample-copy）
  expect(wrapper.find('.sample-block').exists()).toBe(true)
  expect(wrapper.find('.sample-copy').exists()).toBe(true)
})
```

- [ ] **Step 2: 跑测试确认失败**

Run: `corepack pnpm --filter web test -- src/views/ProblemDetailView.spec.ts`
Expected: FAIL — 无 `.sample-block` / `.sample-copy`（若现状已有等价结构，改断言为现有类名，此处以落地后的新类名为准）。

- [ ] **Step 3: 细化工作台视觉**

`ProblemDetailView.vue`：① 元信息条改为精致信息 chip（难度用 `AppDifficultyTag`、时限/内存/来源/标签各一个 chip，颜色引 `--kapoj-*`，不堆普通文字）。② 样例输入/输出做成 `.sample-block` 独立代码区：代码字体 `--kapoj-font-mono`、独立底色、每组 `.sample-copy` 复制按钮（复用既有复制 + Toast 反馈逻辑，不新增复制实现）。③ 双栏 68/32 与右侧 sticky 保持，不重置断点行为。④ Markdown/KaTeX 明暗兼容不变。

- [ ] **Step 4: 跑测试确认通过**

Run: `corepack pnpm --filter web test -- src/views/ProblemDetailView.spec.ts`
Expected: PASS（新测试 + 既有 3 条全绿）

- [ ] **Step 5: 收尾 + 提交**

Run: `corepack pnpm --filter web build`
浏览器手验：暗/亮；样例代码区明暗可读；`<=1024px` 堆叠、`<=700px` 样例单列不溢出。
Commit:
```bash
git add apps/web/src/views/ProblemDetailView.vue apps/web/src/views/ProblemDetailView.spec.ts
git commit -m "feat(ui): refine problem detail workspace meta chips and sample blocks"
```

### Task 7: 比赛「赛事竞技场」

**Files:**
- Modify: `apps/web/src/views/ContestListView.vue`
- Test: `apps/web/src/views/ContestListView.spec.ts`（扩展）

**Interfaces:**
- Consumes: `listContests({ status, pageSize })`（`@/api/contests`，`status?: ContestStatus | ''`）、`ContestListItem`（`startTime/endTime/status/mode/problemCount/participantCount/registerType`）
- Produces: 顶部 spotlight 区新增两个真实读取 `listContests({ status: 'running', pageSize: 3 })` 与 `listContests({ status: 'upcoming', pageSize: 3 })`；upcoming 卡片按 `startTime` 显示倒计时（1s ticker，卸载清理）

- [ ] **Step 1: 写失败测试**

在 `ContestListView.spec.ts`（沿用其既有 mount/mock 模式，`listContests` 已 mock）新增：

```ts
it('loads the running/upcoming spotlight and renders a countdown', () => {
  expect(listContests).toHaveBeenCalledWith(expect.objectContaining({ status: 'running' }))
  expect(listContests).toHaveBeenCalledWith(expect.objectContaining({ status: 'upcoming' }))
  expect(wrapper.find('[data-test="contest-spotlight"]').exists()).toBe(true)
})
```

- [ ] **Step 2: 跑测试确认失败**

Run: `corepack pnpm --filter web test -- src/views/ContestListView.spec.ts`
Expected: FAIL — `listContests` 未被以 `status:'running'/'upcoming'` 调用 / 无 spotlight。

- [ ] **Step 3: 落地竞技场签名**

`ContestListView.vue`：① 表格上方新增 `data-test="contest-spotlight"` 区，按状态分层（进行中 → live 脉冲；即将开始 → 倒计时 `HH:MM:SS`，用 `now` ref + 1s `setInterval` + `onBeforeUnmount` 清理；`now` 初始 `Date.now()`）。比赛卡片展示名称/状态/类型/起止时间/参赛人数/题目数/入口。② 下方保留既有完整 DataTable + 筛选 + 管理员操作，逻辑不动。③ 全部数据来自真实 API，不伪造；spotlight 读取失败静默隐藏该区（不打断主表）。④ 新增 live 脉冲/倒计时动效加 `prefers-reduced-motion` 分支。

- [ ] **Step 4: 跑测试确认通过**

Run: `corepack pnpm --filter web test -- src/views/ContestListView.spec.ts`
Expected: PASS（新测试 + 既有 7 条全绿，筛选/分页/克隆/删除/权限不被破坏）

- [ ] **Step 5: 收尾 + 提交**

Run: `corepack pnpm --filter web build`
浏览器手验：暗/亮；390px 下 spotlight 卡片折叠不横向溢出；倒计时正确递减。
Commit:
```bash
git add apps/web/src/views/ContestListView.vue apps/web/src/views/ContestListView.spec.ts
git commit -m "feat(ui): contest arena spotlight with live/upcoming countdown"
```

### Task 8: 排行榜「码榜」（Code Board）

**Files:**
- Modify: `apps/web/src/views/LeaderboardView.vue`
- Test: `apps/web/src/views/LeaderboardView.spec.ts`（扩展）

**Interfaces:**
- Consumes: 既有 `boardDefs`（`key/label/english/icon/accent/unit`）、`LeaderboardRow`（`rank/userId/username/nickname/score/level/equippedBadges/equippedTitle`）；`formatScore` 不变
- Produces: 四榜卡片渲染为"终端窗格"（等宽字体头部 `board.english`、行号 gutter `01`/`02`…、每榜 accent 高亮）；前三名金/银/铜表现为"代码冠军"徽章（保留 `is-podium/is-first` 类语义，测试仍靠 `data-board` 与 rank 断言）

- [ ] **Step 1: 写失败测试**

在 `LeaderboardView.spec.ts` 新增：

```ts
it('renders the code-board terminal panes with line-number gutters', () => {
  const card = wrapper.find('[data-board="rating"]')
  expect(card.classes()).toContain('board-card--terminal')
  expect(card.text()).toContain('RATING · TOP 10')
  // 前三名仍保留金/银/铜冠军徽章语义
  expect(card.find('.board-row.is-first').exists()).toBe(true)
})
```

- [ ] **Step 2: 跑测试确认失败**

Run: `corepack pnpm --filter web test -- src/views/LeaderboardView.spec.ts`
Expected: FAIL — 无 `board-card--terminal`。

- [ ] **Step 3: 落地码榜签名**

`LeaderboardView.vue`：① 四榜卡片加 `board-card--terminal` 类，头部改为等宽字体（`board.english` 保持），排名行加行号 gutter（等宽 `01`/`02`…）。② 前三名金/银/铜从"领奖台"改为"代码冠军"徽章：保留 `is-podium` / `is-first` 类与 `nth-child` 金/银/铜着色，但把底座样式换成 `#1` 高亮块 + 终端光标（`▌`）live 闪烁。③ Rating 榜暗色下加轻微扫描线/光标脉冲（`@keyframes`，必须含 `prefers-reduced-motion` 分支关闭）。④ 完整排名表格沿用既有 DataTable，表头/行样式统一到等宽代码列表语言。⑤ 不改懒加载、失败重试、赛季横幅、计分规则逻辑。

- [ ] **Step 4: 跑测试确认通过**

Run: `corepack pnpm --filter web test -- src/views/LeaderboardView.spec.ts`
Expected: PASS（新测试 + 既有 11 条全绿，尤其"四榜加载""失败重试""分页""计分规则弹窗"不被破坏）

- [ ] **Step 5: 收尾 + 提交**

Run: `corepack pnpm --filter web build`
浏览器手验：暗/亮；码榜终端感 + 前三名冠军徽章；390px 下不横向溢出；光标闪烁在减弱动效下静止。
Commit:
```bash
git add apps/web/src/views/LeaderboardView.vue apps/web/src/views/LeaderboardView.spec.ts
git commit -m "feat(ui): leaderboard code-board terminal panes + champion badges"
```

---

## 收尾（全部任务完成后）

- [ ] 全量验证：`corepack pnpm --filter web test`、`corepack pnpm --filter web lint`、`corepack pnpm --filter web build` 全绿。
- [ ] 暗/亮两主题走查五个页面 + 首页，记录"切换主题无残留旧色、无文字看不清"。
- [ ] 响应式走查 1920 / 1440 / 1024 / 768 / 390 宽度档。
- [ ] 在 `docs/primevue-migration.md` 末尾追加一节"视觉优化阶段（2026-12）"，列出改造页面、修改文件、主要变化，不篡改既有迁移记录。

## 已知遗留 / 风险

- **题库"已通过勾选"deferred**：`ProblemListItem` 无 solved 字段，需后端加字段，本轮不实现。
- 后续批次（本计划之外，设计文档 §8 第四轮）：提交页「在线 IDE」、学习路线、成就/任务、用户主页、测评记录、管理后台；`Agent 榜单`（`/agents`）不在 `美化工程1.md` 清单内。
- 视觉"美不美"由真人在运行中的应用验收，测试只钉结构与行为，不钉像素。
