# 公共组件视觉统一设计（批次 A）

日期：2026-12-31
状态：已确认（主色改为靛蓝/钴蓝，深浅两套主题保留）

## 意图

Kapoj 全站页面的视觉统一，要先从公共组件层开始。组件统一后，后续的用户端和后台页面只需要套用，不必每个页面各自覆盖样式。

## 目标

- 以现有设计 token 为基础，统一 Button、Input、Select、Checkbox/Radio、Dropdown、Dialog、Tooltip、Tabs、DataTable、Paginator、Card、Tag/Badge、Toast、Skeleton、Empty State、Loading 的外观。
- 补齐每个组件的默认、悬停、聚焦、按下、禁用、加载状态。
- 动效统一使用现有 `--kapoj-transition` 变量，并在 `prefers-reduced-motion` 下关闭位移和缩放。
- 深色和浅色两套主题都要完整可用。

## 非目标

- 不改业务逻辑、接口、数据结构、路由和权限判断。
- 不新增第三方依赖（沿用 PrimeVue 4 与现有 `@primeuix/themes` 预设）。
- 本批次不改具体页面的布局，页面级改造放到后续批次。

## 约束

- 设计 token 已在 `apps/web/src/styles/tokens.css` 中定义，深色和浅色各一套。PrimeVue 预设在 `apps/web/src/theme/preset.ts`，两者需要保持同步。
- 全局样式在 `apps/web/src/styles/base.css`，已有对 DataTable、Tag、Paginator 的覆盖。
- 修改公共组件会影响所有使用它的页面，因此每次改动后都要跑全量前端测试，并在浏览器中抽查几个代表页面。

## 方案

**选定方案（我的决定）：在现有 token 和预设上扩展，不另起一套设计系统。**

- 备选一：重新定义一整套 token 并替换现有变量。风险高，会波及所有页面，不符合"不随意改动"的要求。
- 备选二：逐个页面覆盖样式。重复代码多，后续难维护，违反任务中"不得重复 CSS"的要求。
- 采用的方案：在 `tokens.css` 和 `preset.ts` 中补充缺失的 token（如组件高度、按下态、加载态），然后在 `base.css` 中只做必要的全局覆盖。

**品牌取向（已确认）：** 参考项里的 Apple、Claude、Linear、Vercel 只取其设计原则（克制、留白、层级清晰、细节精致），不照搬它们的配色。主色从青色改为靛蓝/钴蓝：深色主题约 `#5b8cff`，浅色主题约 `#2563eb`。石板色中性面保持不变。

**语义色调整：** 现有 `--kapoj-info`（`#38bdf8`）与新主色同属蓝色，会混淆。info 改为与主色明显区分的色相（实施时确定具体值）。判题状态色（AC/WA/TLE 等）和难度色保持不变。

## 验证

- `corepack pnpm --filter web test`、`lint`、`build` 全部通过。
- 浏览器中检查 3 到 4 个代表页面（首页、题目列表、题目详情、后台用户管理），分别截图看深色和浅色主题。
- 检查键盘焦点环、禁用态对比度和减少动效设置。

## 留给实施者的事项

- 组件高度和间距的具体数值，以实际渲染为准，由实施者在 token 中确定。
- 哪些组件需要自定义（如 Skeleton 的颜色）由实施者按现有预设判断。
