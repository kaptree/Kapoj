# 用户端页面视觉统一设计（批次 B）

日期：2026-12-31
状态：已确认（修订后范围：只补齐缺口，不新建组件）

## 意图

批次 A 已经把公共组件统一为靛蓝主题。批次 B 把这套视觉用到用户端的登录后页面上，让题库、比赛、排行榜、个人设置等页面的页面头、区块、表格和状态反馈保持一致。用户日常使用最多的是这些页面，最能看出整体质感是否协调。

## 目标

核对结果：用户端页面的共享骨架已经存在，不需要新建组件。

- `components/ui/AppPageHeader.vue`（页面头）已用于 50 个 view/component，题库、比赛、通知、设置、代理、学习路径、徽章商店等页面都在使用。
- `AppSurface`（区块卡片）、`AppEmptyState`、`AppLoadingState`、`AppErrorState` 都已存在，并被广泛复用。
- 因此本批次的真正缺口是少数几个页面没有复用这些组件，或仍写死了颜色。

已确认的缺口：
- `LeaderboardView.vue`：四个榜单的 accent 色写死为青/绿/黄/紫的十六进制值，已改为主题 token。
- `AchievementsView.vue`：五个成就等级（青铜到钻石）的颜色是稀有度的固定色板，有意保留，不改为 token。
- `ContestDetailView.vue`：没有使用 `AppPageHeader`，而是使用 `ContestHero`。这是有意的详情页大头图，保留。
- `LeaderboardView.vue` 中的奖牌渐变（金、银、铜）与评级用户名的浅色底色，属于语义固定色，保留。

## 范围

纳入（用户端登录后页面）：
- 题库：`ProblemListView`、`ProblemDetailView`、`ProblemSolutionsView`、`ProblemStatisticsView`、`ProblemContestsView`
- 比赛：`ContestListView`、`ContestDetailView`
- 排行与记录：`LeaderboardView`、`RatingView`（`/rating`）、`SubmissionsView`（`/submissions`）、`AchievementsView`
- 用户与设置：`NotificationsView`、`PreferencesView`、`ProfileEditView`、`AgentSettingsView`、`CertificateSettingsView`、`AiSettingsView`（用户侧部分）
- 其他：`AgentsView`、`AgentDetailView`、`LearningPathListView`、`LearningPathDetailView`、`BadgeShopView`

有条件纳入（只改页面外壳，不动编辑器或提交逻辑）：
- `ProblemSubmitView`、`ProblemWorkspaceView`（题目工作区）：只调整外层页面头与面板边框，代码编辑器、运行和提交流程不动。

不纳入：
- 所有 `/admin/*` 后台页面（批次 C 单独设计）。
- 登录、注册、找回密码等认证页（已有独立样式，留待后续）。

## 非目标

- 不改业务逻辑、接口、路由、权限判断。
- 不新增第三方依赖。
- 不改 `EditorView` 内部的代码编辑行为，只改其周边样式。

## 约束

- 所有颜色、间距、圆角、阴影使用 `tokens.css` 中的变量，不写死色值。
- 深浅两套主题都要完整可用。
- 修改共享组件时，必须检查每个使用它的页面，避免全局副作用。
- 减少动效设置下，页面切换和卡片悬停不得产生位移动画（沿用批次 A 的全局规则）。

## 方案

**修订（我的决定）：不新建共享组件，只补齐缺口。** 原方案的 `PageHeader` 与 `SectionCard` 与已有的 `AppPageHeader`、`AppSurface` 重复，新建会造成两套骨架。修订后只改有缺口的页面。

- 备选一：逐页单独调整样式。改动快，但每个页面的页面头会慢慢分叉，违背"不重复 CSS"的要求。
- 备选二：全面重写每个页面的布局。改动大、风险高，容易破坏已有交互，不符合"不随意改业务"的约束。
- 采用的方案：先建 `PageHeader` 与 `SectionCard`，用它们替换页面头和区块容器的重复样式，再修正间距和层级。这样改动可控，也能保证页面之间一致。

## 验证

- `corepack pnpm --filter web test`、`lint`、`build` 全部通过。
- 每个模块改完后，用浏览器检查代表页面（题库列表、题目详情、比赛详情、排行榜、通知、设置）的深浅两套主题截图。
- 检查空状态、加载状态和错误状态是否都有可见的反馈。

## 留给实施者的事项

- `PageHeader` 与 `SectionCard` 的具体 props 和插槽，由实施者根据各页面现有结构确定，但需要在计划中写明。
- 哪些页面已有合适的空状态组件，由实施者在审计时确认，不重复新增。
