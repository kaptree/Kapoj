# 评测题目搜索、Agent Rating 曲线、侧边栏收缩与系统状态设计

日期：2026-11-26
状态：已实现（2026-11-27）
关联：用户要求「评测记录支持按题目名称搜索」「Agent 详情简介卡片下增加 Rating 曲线」「左侧侧边栏可收缩为仅图标及完全隐藏」「管理后台概览展示服务器 CPU/内存/存储状态」。

## 1. 目标

1. 评测记录筛选栏支持按题目名称搜索，候选结果以下拉列表展示，每项附题目 ID；保留按题目 ID 直接筛选。
2. 每个 Agent 详情页在简介卡片下方展示 Rating 曲线，复用现有 Rating 曲线的视觉与计算方式。
3. 桌面端左侧侧边栏支持三种状态：展开、仅图标、完全隐藏；隐藏后左上角保留恢复按钮；移动端抽屉行为不变。
4. 管理后台概览新增系统状态卡：CPU 使用率/核心数/负载、内存、磁盘、运行时长、实例信息；定时刷新，不可用指标明确显示。

## 2. 非目标

- 不新增题目搜索专用接口，不改变现有题目列表的可见性规则。
- 不保存历史系统指标，不做趋势图、告警、容器维度拆分或远程多机监控。
- 不引入 gopsutil、prometheus 等新依赖。
- 不改变 Agent Rating 计算、历史记录口径或分页大小。
- 不重做移动端侧边栏，不增加侧边栏悬浮展开模式。
- 不改变管理后台现有业务统计卡和审计权限。

## 3. 总览

| 功能 | 后端 | 前端 | 权限/存储 |
|---|---|---|---|
| 题目名称搜索 | 复用 `GET /api/problems?keyword=` | `ProblemSearchInput.vue` + `SubmissionsView` | 登录用户；`problemId` URL 参数不变 |
| Agent Rating 曲线 | 复用 `GET /api/agents/:id/rating-history` | `RatingSparkline.vue`、`AgentRatingChart.vue`、`AgentDetailView` | 公开 |
| 侧边栏三态 | 无 | `useSidebarState`、`AppShell`、`AppNav`、`AdminNav`、`AppBrand` | `localStorage` |
| 系统状态 | 新增 `GET /api/admin/system`、`internal/systeminfo` | `AdminSystemStatus.vue`、`AdminDashboardView` | `admin.dashboard.view` |

无数据库迁移，无新增环境变量，无新增 RBAC 权限。

## 4. 评测记录按题目名称搜索

### 4.1 现状

- `SubmissionsView` 当前只有「题目 ID」数字输入，绑定 `filters.problemId`，最终写入 URL `problemId` 并传给 `listSubmissions`。
- 后端已有 `GET /api/problems?keyword=`，按标题或 slug 做大小写不敏感的模糊匹配，默认只返回公开且未被未结束比赛锁定的题目。
- 前端已有 `listProblems` 封装，返回 `Page<ProblemListItem>`，包含 `id`、`title`、`slug`。

### 4.2 交互

将「题目 ID」单选输入替换为「题目」自动完成输入，保留原有 `problemId` 筛选语义：

- 输入至少 1 个字符后，250ms 防抖查询题目；下拉最多 8 项。
- 下拉项左侧显示题目名称，右侧显示 `#ID`；选中后输入框显示题目名称，筛选使用该题目 ID。
- 输入纯数字时视为直接输入题目 ID，不请求标题候选；按「筛选」时用该 ID 查询。
- 清空输入框会清除 `problemId`。
- 选中后再次编辑文字会清除已选 ID，避免出现「输入框显示新文字、实际仍按旧题目筛选」。
- 从 URL 进入（如 `/submissions?problemId=3`）时，输入框没有标题可显示，回退显示 `#3`；筛选行为不受影响。
- 点击「重置」后输入框与 `problemId` 一起清空。

### 4.3 实现

新增 `apps/web/src/components/ProblemSearchInput.vue`，基于 PrimeVue `AutoComplete`：

- Props：`modelValue: number | null`。
- Emits：`update:modelValue(value: number | null)`。
- 内部维护查询字符串与候选列表；`@complete` 调用 `listProblems({ keyword, scope: 'public', pageSize: 8 })`。
- 使用请求序号丢弃过期响应，避免快速输入时旧结果覆盖新结果。
- 候选项使用自定义 `#option` 模板，展示 `title` 与 `#id`；设置 `emptySearchMessage="没有找到题目"`。
- 选中时设置 ID 并关闭候选；清空时发 `null`。
- 纯数字输入不发请求，直接发对应 ID。
- 外部 `modelValue` 变化（路由/重置）时同步输入框文本：已有标题则保留标题，否则显示 `#ID` 或空。

`SubmissionsView` 改动：

- 删除题目 `InputNumber`，改用 `ProblemSearchInput v-model="filters.problemId"`，标签改为「题目」，`input-id` 保持 `filter-problem` 便于测试与可访问性。
- `FilterState`、`queryFrom`、`listSubmissions` 参数均不变，仍只使用 `problemId`。
- 不新增 URL 参数，现有分享链接和分页链接继续有效。

### 4.4 边界

- 候选只来自公开且未锁定的题目；隐藏题、未结束比赛题可能搜不到标题，但直接输入数字 ID 仍可用。该限制在输入框提示「标题或 ID」中体现。
- 无结果时不阻塞提交，纯数字 ID 仍可筛选。
- 搜索请求失败时静默显示无候选，不覆盖页面主错误态；用户仍可按 ID 或刷新页面。
- 请求仍要求登录与邮箱验证，与评测记录页现有访问条件一致。

### 4.5 测试

- `ProblemSearchInput.spec.ts`：输入标题触发查询并渲染 `title + #ID`；选中后 emit 正确 ID；纯数字直接 emit；清空 emit `null`；外部 ID 显示 `#ID`；过期响应不会覆盖新结果。
- `SubmissionsView.spec.ts`：选中候选项后提交，URL 与 `listSubmissions` 都带 `problemId`；纯数字输入可筛选；从 `?problemId=1` 进入时显示 `#1`；重置清空。
- 现有题目 ID 筛选和分页测试保持通过。

## 5. Agent Rating 曲线

### 5.1 现状

- `AgentDetailView` 已有公开资料卡和「Rating 历史」表格，历史接口 `GET /api/agents/:id/rating-history` 返回 `AgentRatingRow[]`，倒序。
- `RatingHistoryCard` 已实现用户 Rating 的 SVG 曲线，但绘图逻辑内嵌在卡片中，且同时包含表格。
- Agent 详情页表格分页大小为 10，不适合直接作为「最近 20 条」曲线数据源。

### 5.2 方案

抽取通用 `RatingSparkline.vue`，Agent 详情页新增独立 `AgentRatingChart.vue`：

- `RatingSparkline`：只负责根据数值数组绘制 SVG 折线、圆点、可访问性标签；宽度 320、高度 80、内边距 10，与现有曲线一致；少于 2 个点时由调用方决定是否渲染。
- `RatingHistoryCard` 改为使用 `RatingSparkline`，保留现有标题、当前 Rating、表格与样式；现有测试查询的 `svg.rating-chart`、`polyline`、`viewBox` 保持不变。
- `AgentRatingChart` 独立请求 `getAgentRatingHistory(agentId, { page: 1, pageSize: 20 })`，将返回结果反转为时间正序，使用每条的 `ratingAfter` 作为曲线点；不修改用户 Rating 历史卡片的分页大小。

### 5.3 页面结构

在 `AgentDetailView` 的资料卡 `</AppSurface>` 之后、「Rating 历史」卡片之前插入：

```vue
<AgentRatingChart :agent-id="currentId()" :rating="agent.rating" />
```

组件内部为独立 `AppSurface`：

- 标题「Rating 曲线」，副标题「最近 20 条 Rating 变化」。
- 右侧显示当前 Rating。
- 有至少 2 条记录时渲染曲线；0 条时显示「暂无 Rating 变化」；1 条时显示「再完成一次 Rating 变化后显示曲线」。
- 加载失败显示「加载 Rating 曲线失败，请稍后再试」与重试按钮，不影响资料卡和下方历史表格。

### 5.4 边界

- 曲线与历史表格各自请求、各自错误态；任一失败不阻塞另一个。
- 快速切换 Agent 时使用请求序号丢弃过期响应。
- 不显示题目名称 tooltip，不在曲线中混入非 Rating 事件；保持与现有用户曲线一致的简洁度。
- 可访问性：SVG 使用 `role="img"` 与中文 `aria-label`，例如「Agent Rating 曲线：共 20 条 Rating 变化，Rating 从 1500 到 1682。」；同时提供 `<title>`。

### 5.5 测试

- `RatingSparkline.spec.ts`：2 个点生成正确 viewBox、折线与圆点；单点不渲染；`aria-label` 正确；数值全相同时不出现除零/NaN。
- `AgentRatingChart.spec.ts`：请求参数为 `page: 1, pageSize: 20`；时间正序绘图；空/单条状态；失败与重试；切换 `agentId` 重新加载。
- `AgentDetailView.spec.ts`：资料卡之后、历史卡之前存在 `AgentRatingChart`，并收到正确 ID/Rating；该 spec 中 stub 子组件，避免与历史表格请求互相干扰。
- `RatingHistoryCard.spec.ts` 现有曲线与表格测试全部保持通过。

## 6. 侧边栏收缩与隐藏

### 6.1 状态机

桌面端三态：

```text
expanded（默认，240px）
  ├─ 收起 → collapsed（仅图标，76px）
  └─ 隐藏 → hidden（0px，侧边栏移除）
collapsed
  ├─ 展开 → expanded
  └─ 隐藏 → hidden
hidden
  └─ 左上角恢复按钮 → expanded
```

- 状态持久化到 `localStorage`，键名 `kapoj.sidebar.mode`，值为 `expanded | collapsed | hidden`；读取时校验，非法值回退 `expanded`。
- 站点布局与管理后台共用同一偏好。
- 移动端（`max-width: 900px`）不使用三态，继续使用现有 Drawer；三态只影响桌面布局。

### 6.2 交互

- 侧边栏顶部品牌右侧提供两个按钮：
  - 收起/展开：展开态 `pi pi-angle-double-left`，仅图标态 `pi pi-angle-double-right`。
  - 隐藏：`pi pi-eye-slash`，两个桌面状态都可用。
- 仅图标态下两个按钮在品牌下方纵向居中排列，仍可操作。
- 隐藏后侧边栏从 DOM 移除；页面顶部 header 左侧出现恢复按钮 `pi pi-angle-double-right`，`aria-label="显示侧边栏"`，点击恢复为 `expanded`。
- 隐藏时把焦点移到恢复按钮；恢复时把焦点移回侧边栏展开/收起按钮，避免键盘焦点丢失。
- 品牌在仅图标态隐藏文字与徽标，保留 `K` 标记；若站点配置了自定义 logo，则缩小到 34px 显示，不溢出。
- 导航在仅图标态隐藏分组标题与文字，图标居中；每个链接增加 `title` 与 `aria-label`，保留可访问名称。
- 页脚在仅图标态只保留状态脉冲圆点，隐藏文字与版本号。

### 6.3 实现

- 新增 `apps/web/src/composables/useSidebarState.ts`：
  - 导出 `SidebarMode` 与 `useSidebarState()`。
  - 负责读取/写入 `localStorage`，捕获存储异常（隐私模式）后仅在内存中生效。
  - 返回 `mode`、`collapse()`、`expand()`、`hide()`、`toggleCollapsed()`。
- `AppShell.vue`：
  - 根据 `mode` 给根节点加 `app-shell--expanded|collapsed|hidden`。
  - `hidden` 时用 `v-if` 移除侧边栏，并切换 grid 为单列，防止 `.app-frame` 落入空的第一列。
  - `collapsed` 时 grid 第一列使用 `--kapoj-sidebar-width-collapsed: 76px`。
  - 桌面侧边栏插槽新增 `collapsed` 参数：`<slot name="nav" :navigate="closeMenu" :collapsed="sidebarMode === 'collapsed'" />`。
  - 移动端 Drawer 固定传 `:collapsed="false"`，保证文字导航完整。
- `AppNav.vue` 与 `AdminNav.vue`：
  - 新增可选 `collapsed?: boolean`。
  - 根节点加 `app-nav--collapsed` / `admin-nav--collapsed`，隐藏 label/text/soon，居中图标。
  - 链接与禁用项在 `collapsed` 时设置 `title` 与 `aria-label`。
- `AppBrand.vue`：
  - 新增可选 `compact?: boolean`，加 `app-brand--compact`；隐藏名称与徽标，logo 最大宽度 34px。
- `tokens.css` 增加 `--kapoj-sidebar-width-collapsed: 76px`。

### 6.4 响应式

- `@media (max-width: 900px)` 保持现有规则：侧边栏 `display: none`，显示汉堡按钮与 header 品牌。
- 恢复按钮仅在 `hidden` 且桌面端显示；移动端仍只显示汉堡按钮。
- 在桌面设为 `hidden` 后缩到移动端，Drawer 仍可正常打开；再回到桌面时继续使用持久化的 `hidden` 状态。

### 6.5 可访问性

- 收起/展开按钮：`aria-label` 随状态变化（「收起侧边栏」/「展开侧边栏」），`aria-controls="app-sidebar"`，`aria-expanded` 表示是否展开。
- 隐藏按钮：`aria-label="隐藏侧边栏"`。
- 恢复按钮：`aria-label="显示侧边栏"`。
- 图标仅作为视觉提示，所有按钮都有文字可访问名称。
- `prefers-reduced-motion` 下不增加过渡动画。

### 6.6 测试

- `useSidebarState.spec.ts`：默认 `expanded`；读取合法值；非法值回退；状态变化写入 storage；storage 抛错不影响内存状态。
- `AppShell.spec.ts`：点击收起后根节点为 `--collapsed`、侧边栏保留；点击隐藏后侧边栏移除、恢复按钮出现；点击恢复回到 `--expanded`；刷新式重新挂载读取持久化状态；移动 Drawer 行为保持；插槽收到 `collapsed` 参数。
- `AppNav.spec.ts` / `AdminNav.spec.ts`：`collapsed` 时根节点类正确，链接有 `title` 与 `aria-label`，展开态没有多余工具提示。
- `AppBrand.spec.ts`：`compact` 时保留标记并隐藏文字。
- 管理布局 `AdminLayout.spec.ts` 与站点 `DefaultLayout.spec.ts` 现有测试保持通过。

## 7. 管理后台系统状态

### 7.1 数据口径

系统状态展示「后端实例所在部署服务器」的资源情况：

- CPU：核心数、整体使用率、1/5/15 分钟负载。
- 内存：总量、已用量、使用率；存在有限 cgroup 限制时优先使用容器限制与容器用量，否则使用宿主机 `/proc/meminfo`。
- 磁盘：根分区 `/` 的总量、已用量、使用率，口径与 `df` 一致。
- 运行时长：宿主机 `/proc/uptime`。
- 实例信息：hostname、OS、架构。
- 说明：Docker 默认共享宿主机 `/proc`；内存优先 cgroup 限制可避免在设置了容器限制时显示宿主机总量。磁盘 `/` 为容器 overlay 所在宿主磁盘。

不采集：进程级 CPU、容器列表、网络流量、GPU、温度、磁盘 IO、历史序列。

### 7.2 后端采集

新增 `apps/server/internal/systeminfo`，仅使用标准库：

- `Snapshot` / `CPUSnapshot` / `MemorySnapshot` / `DiskSnapshot` DTO，字段使用指针表示不可用。
- 采集器支持注入 `procRoot`、`cgroupRoot`、`diskPath`、采样间隔、缓存 TTL、时间函数，便于测试；生产默认：
  - `procRoot=/proc`
  - `cgroupRoot=/sys/fs/cgroup`
  - `diskPath=/`
  - CPU 采样间隔 200ms
  - 结果缓存 5s
- CPU：
  - 读取 `/proc/stat` 第一行 `cpu`，解析 user/nice/system/idle/iowait/irq/softirq/steal。
  - 等待 200ms 后再次读取，使用两次差值计算使用率：`100 * (1 - idleDelta / totalDelta)`，保留 1 位小数并夹在 0–100。
  - 读取 `/proc/loadavg` 前三个浮点数。
- 内存：
  - 读取 `/proc/meminfo` 的 `MemTotal`、`MemAvailable`；缺失 `MemAvailable` 时用 `MemFree + Buffers + Cached`。
  - cgroup v2：读取 `memory.max` 与 `memory.current`；`max` 表示无限制，回退宿主机口径；有限限制时从 `memory.stat` 的 `inactive_file` 扣除可回收页缓存（若存在），得到已用量。
  - cgroup v1：回退读取 `memory/memory.limit_in_bytes` 与 `memory/memory.usage_in_bytes`。
- 磁盘：`syscall.Statfs(diskPath)`，`total = blocks * bsize`，`available = bavail * bsize`，`used = (blocks - bfree) * bsize`，使用率按 `used / (used + available)` 计算。
- 运行时长：读取 `/proc/uptime` 第一个浮点数并取整为秒。
- 非 Linux 或文件缺失：对应指标返回 `null`，不返回 500；hostname/OS/架构/核心数仍返回。
- 缓存：5 秒内重复请求直接返回上次快照；并发请求串行等待同一次采集，避免重复 200ms 采样。

### 7.3 API

新增 `GET /api/admin/system`：

- 权限：`admin.dashboard.view`（与 `/admin/stats` 相同，不新增权限）。
- 成功：200，`{ code: 0, message, data: AdminSystemStatus }`。
- 未登录 40100；无权限 40300。
- 响应 `Cache-Control: no-store`。
- 采集失败不报错，返回可用字段与 `null` 指标。

响应示例：

```json
{
  "hostname": "kapoj-server",
  "os": "linux",
  "arch": "amd64",
  "cpu": {
    "cores": 8,
    "usagePercent": 12.3,
    "load1": 0.41,
    "load5": 0.33,
    "load15": 0.28
  },
  "memory": {
    "totalBytes": 16777216000,
    "usedBytes": 4294967296,
    "usagePercent": 25.6
  },
  "disk": {
    "path": "/",
    "totalBytes": 107374182400,
    "usedBytes": 42949672960,
    "usagePercent": 40.0
  },
  "uptimeSeconds": 864000,
  "collectedAt": "2026-11-26T10:00:00Z"
}
```

OpenAPI 中数值指标允许 `nullable: true`，字段始终存在。

接入：

- `adminapi.Options` 增加可选 `System SystemReader`；为空时使用 `systeminfo.New()`。
- `handler` 增加 `system` 字段，新增 `systemStatus` handler。
- `RegisterRoutes` 挂载 `api.GET("/admin/system", ...)`，复用 `PermAdminDashboardView`。
- `router.go` 传入 `systeminfo.New()`。

### 7.4 前端

新增 `apps/web/src/components/admin/AdminSystemStatus.vue`：

- 挂载时及每 10 秒请求 `getAdminSystem()`；页面隐藏时跳过轮询，不叠加并发请求。
- 首次加载：卡片内 loading。
- 首次失败：卡片内错误与「重试」，不影响上方业务统计。
- 后续刷新失败：保留上次数据，显示「更新失败，显示上次数据」。
- 显示：
  - CPU：使用率大号数字 + 横向进度条；副文案「8 核 · 负载 0.41 / 0.33 / 0.28」。
  - 内存：使用率 + 进度条；副文案「已用 4.0 GiB / 15.6 GiB」。
  - 磁盘：使用率 + 进度条；副文案「已用 40.0 GiB / 100.0 GiB · /」。
  - 元信息：hostname、OS/架构、运行时长、最后更新时间。
- 任一指标为 `null` 时显示「不可用」，不显示 `0%`。
- 进度条颜色：`< 70%` 成功色，`70–89%` 警告色，`>= 90%` 危险色；仅视觉提示，文本始终给出百分比。
- 无数据时显示 `—`，不伪造数值。

`AdminDashboardView`：

- 在业务统计卡网格之后、「最近审计」之前插入 `<AdminSystemStatus />`，放在 `canViewDashboard` 且统计加载成功的区域。
- 组件自行请求，不复用 `getAdminStats` 的 loading/error。

API 与类型：

- `apps/web/src/api/admin.ts` 增加 `getAdminSystem()`。
- `apps/web/src/api/types.ts` 增加 `AdminSystemStatus` 等类型别名。
- `formatBytes` 扩展到 GiB/TiB，并新增 `formatUptime(seconds)`；补现有格式测试。
- 运行 `corepack pnpm gen:api` 重新生成 `schema.d.ts`。

### 7.5 安全与边界

- 仅 `admin.dashboard.view` 可见；不暴露环境变量、密钥、容器 ID、完整文件列表。
- 磁盘路径固定为 `/`，仅用于展示，不接受用户输入，避免任意路径探测。
- 指标为宿主机/容器级，不包含其他租户数据。
- 非 Linux 开发机返回 `null` 指标，前端显示「不可用」；生产部署为 Linux。
- 无历史数据，页面刷新后重新采集。

### 7.6 测试

- `internal/systeminfo`：
  - CPU 差值计算、全 idle、全 busy、总时间差为 0。
  - `/proc/meminfo` 解析、缺少 `MemAvailable` 的回退。
  - `/proc/loadavg`、`/proc/uptime` 解析。
  - cgroup v2 有限限制与 `max` 回退；v1 回退。
  - 文件缺失时指标为 `nil` 且不 panic。
  - 缓存命中不重复采样。
- `internal/adminapi`：
  - 权限矩阵把 `/api/admin/system` 加入现有未登录/无权限/仅审计/正确权限/super 测试。
  - 注入 fake `SystemReader`，校验 200 响应结构及 `Cache-Control`。
- `AdminSystemStatus.spec.ts`：
  - 加载并渲染 CPU/内存/磁盘/运行时长。
  - `null` 指标显示「不可用」。
  - 10 秒轮询与卸载清理；页面隐藏时不请求。
  - 首次失败显示重试；刷新失败保留旧数据。
- `AdminDashboardView.spec.ts`：有 dashboard 权限时渲染系统状态组件；无权限时不渲染且不调用系统接口。
- `format.spec.ts`：GiB/TiB 与运行时长格式。

## 8. 接口契约与文档同步

- `packages/api/openapi.yaml`：
  - 新增 `/admin/system` path 与 `AdminSystemStatus`、`AdminSystemStatusResponse` schema。
  - 标注权限、缓存、`nullable` 语义。
- 运行 `corepack pnpm gen:api` 更新 `apps/web/src/api/schema.d.ts`。
- 按 `skills/dev-docs-sync` 的项目约定同步：
  - `docs/开发日志.md` 追加本次功能记录。
  - `docs/任务清单.md` 如有对应条目则更新状态。
  - `DEVELOPMENT.md` / 运行手册如列出管理接口或监控说明则补充 `/admin/system` 与指标口径。
- 无数据库迁移、无环境变量变更、无 RBAC seed 变更。

## 9. 验收标准

1. 评测记录筛选栏输入题目名称后出现下拉候选，每项显示题目名称与 `#ID`；选中后筛选生效，URL 仅使用现有 `problemId`；纯数字 ID、清空、重置、分享链接均正常。
2. Agent 详情页资料卡下方出现 Rating 曲线，展示最近 20 条变化；加载失败/无数据/单条数据有明确状态，且不影响历史表格。
3. 桌面侧边栏可在展开、仅图标、隐藏之间切换；隐藏后左上角按钮可恢复；刷新页面保持偏好；移动端 Drawer 与现有行为一致。
4. 管理后台概览显示 CPU、内存、磁盘、负载、运行时长和实例信息；10 秒刷新；不可用指标显示「不可用」；无权限用户无法访问接口。
5. `packages/api/openapi.yaml` 与生成类型同步；Go 与前端相关测试、类型检查、构建通过；文档按项目约定更新。
