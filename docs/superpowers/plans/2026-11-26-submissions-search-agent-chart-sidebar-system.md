# 评测题目搜索、Agent Rating 曲线、侧边栏收缩与系统状态实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 交付评测记录题目名称搜索、Agent 详情 Rating 曲线、桌面侧边栏三态，以及管理后台服务器系统状态。

**Architecture:** 后端新增只读 `systeminfo` 采集包与 `GET /api/admin/system`，其余三项复用现有接口。前端抽取通用 Rating 曲线组件和侧边栏状态 composable，分别接入 Agent 详情与 AppShell；题目搜索使用 PrimeVue AutoComplete 复用题目列表接口。

**Tech Stack:** Go 1.26 + Gin + GORM；Vue 3 + TypeScript + PrimeVue 4 + Vitest；OpenAPI 3.0.3 + openapi-typescript。

**Spec:** `docs/superpowers/specs/2026-11-26-submissions-search-agent-chart-sidebar-system-design.md`

## Global Constraints

- 不新增 Go/npm 依赖；系统指标只用 Go 标准库与 `syscall`。
- 不新增数据库迁移、环境变量或 RBAC 权限。
- 题目搜索不新增接口，继续使用 `GET /api/problems?keyword=` 与 `problemId` URL 参数。
- 系统状态接口只使用 `admin.dashboard.view`，响应 `Cache-Control: no-store`。
- 所有系统指标允许 `null`；前端必须显示「不可用」，不得显示为 `0`。
- 移动端（`max-width: 900px`）侧边栏 Drawer 行为保持不变。
- 所有新增 UI 文案使用中文，按下文给出的精确文案。
- 保留现有测试通过；每个任务独立提交，不把无关本地文件带入提交。
- 在独立 worktree 中开发，完成后按项目既有流程本地合并到 `main` 并推送。

## Review Focus

- 选中题目后再编辑文字：`problemId` 必须立即清空，不能按旧题目筛选。由 Task 5 的「emits the selected id and clears it when the text is edited」测试覆盖。
- 快速输入题目：较早的搜索响应不能覆盖较新的候选列表。由 Task 5 的「out-of-order suggestions」测试覆盖。
- 隐藏题/未结束比赛题搜不到标题：直接输入数字 ID 仍必须可筛选。由 Task 5 的「numeric ID skips title search」测试覆盖。
- `localStorage` 不可用或抛错：侧边栏仍能在当前会话切换，不导致页面崩溃。由 Task 8 的 storage 抛错测试覆盖。
- 非 Linux 或 `/proc` 缺失：系统接口仍返回 200，指标为 `null`，前端显示「不可用」。由 Task 1 的缺失文件测试和 Task 4 的 null 渲染测试覆盖。

---

## Preflight: 独立 Worktree

- [x] 调用 `superpowers:using-git-worktrees` 技能，从 `main` 创建独立 worktree，建议分支 `feature/site-polish-2026-11-26`。
- [x] 在 worktree 根目录安装依赖：`corepack pnpm install --frozen-lockfile`（若已有可用依赖可跳过，但必须能运行前端测试）。
- [x] 确认基线：`git status --short` 干净；`corepack pnpm --filter web exec vitest run src/components/layout/AppShell.spec.ts` 通过。

---

### Task 1: 系统信息采集包

**Files:**
- Create: `apps/server/internal/systeminfo/systeminfo.go`
- Create: `apps/server/internal/systeminfo/proc.go`
- Create: `apps/server/internal/systeminfo/disk_unix.go`
- Create: `apps/server/internal/systeminfo/disk_other.go`
- Test: `apps/server/internal/systeminfo/systeminfo_test.go`

**Interfaces:**
- Consumes: 标准库 `os`、`runtime`、`time`、`syscall`。
- Produces:
  ```go
  type Snapshot struct {
      Hostname      string          `json:"hostname"`
      OS            string          `json:"os"`
      Arch          string          `json:"arch"`
      CPU           CPUSnapshot     `json:"cpu"`
      Memory        MemorySnapshot  `json:"memory"`
      Disk          DiskSnapshot    `json:"disk"`
      UptimeSeconds *int64          `json:"uptimeSeconds"`
      CollectedAt   time.Time       `json:"collectedAt"`
  }
  type CPUSnapshot struct {
      Cores        int      `json:"cores"`
      UsagePercent *float64 `json:"usagePercent"`
      Load1        *float64 `json:"load1"`
      Load5        *float64 `json:"load5"`
      Load15       *float64 `json:"load15"`
  }
  type MemorySnapshot struct {
      TotalBytes   *int64   `json:"totalBytes"`
      UsedBytes    *int64   `json:"usedBytes"`
      UsagePercent *float64 `json:"usagePercent"`
  }
  type DiskSnapshot struct {
      Path         string   `json:"path"`
      TotalBytes   *int64   `json:"totalBytes"`
      UsedBytes    *int64   `json:"usedBytes"`
      UsagePercent *float64 `json:"usagePercent"`
  }
  type Options struct {
      ProcRoot       string
      CgroupRoot     string
      DiskPath       string
      SampleInterval time.Duration
      CacheTTL       time.Duration
      Now            func() time.Time
  }
  func New(opts Options) *Collector
  func (c *Collector) Collect(ctx context.Context) Snapshot
  ```

- [x] **Step 1: 写失败测试覆盖解析与降级**

在 `systeminfo_test.go`（包名 `systeminfo`，可直接测未导出函数）中加入：

```go
func TestCPUUsage(t *testing.T) {
    got := cpuUsage(cpuTimes{total: 100, idle: 80}, cpuTimes{total: 200, idle: 120})
    require.NotNil(t, got)
    assert.InDelta(t, 60, *got, 0.01)
    assert.Nil(t, cpuUsage(cpuTimes{total: 100}, cpuTimes{total: 100}))
}

func TestParseMeminfo(t *testing.T) {
    total, available, ok := parseMeminfo([]byte("MemTotal: 16000000 kB\nMemAvailable: 8000000 kB\n"))
    require.True(t, ok)
    assert.EqualValues(t, 16_384_000_000, total)
    assert.EqualValues(t, 8_192_000_000, available)
}

func TestParseMeminfoFallsBack(t *testing.T) {
    data := []byte("MemTotal: 1000 kB\nMemFree: 100 kB\nBuffers: 50 kB\nCached: 250 kB\n")
    total, available, ok := parseMeminfo(data)
    require.True(t, ok)
    assert.EqualValues(t, 1_024_000, total)
    assert.EqualValues(t, 409_600, available)
}

func TestCgroupMemoryV2(t *testing.T) {
    dir := t.TempDir()
    require.NoError(t, os.WriteFile(filepath.Join(dir, "memory.max"), []byte("1000\n"), 0o644))
    require.NoError(t, os.WriteFile(filepath.Join(dir, "memory.current"), []byte("600\n"), 0o644))
    require.NoError(t, os.WriteFile(filepath.Join(dir, "memory.stat"), []byte("inactive_file 100\n"), 0o644))

    total, used, ok := readCgroupMemory(dir)
    require.True(t, ok)
    assert.EqualValues(t, 1000, total)
    assert.EqualValues(t, 500, used)
}

func TestCgroupMemoryUnlimitedFallsBack(t *testing.T) {
    dir := t.TempDir()
    require.NoError(t, os.WriteFile(filepath.Join(dir, "memory.max"), []byte("max\n"), 0o644))
    _, _, ok := readCgroupMemory(dir)
    assert.False(t, ok)
}

func TestCollectorUnavailableProc(t *testing.T) {
    dir := t.TempDir()
    c := New(Options{
        ProcRoot: dir, CgroupRoot: dir,
        DiskPath: filepath.Join(dir, "missing"),
        SampleInterval: time.Millisecond, CacheTTL: 0,
    })
    snap := c.Collect(context.Background())
    assert.NotEmpty(t, snap.Hostname)
    assert.Nil(t, snap.CPU.UsagePercent)
    assert.Nil(t, snap.Memory.TotalBytes)
    assert.Nil(t, snap.Disk.TotalBytes)
    assert.Nil(t, snap.UptimeSeconds)
}

func TestCollectorCache(t *testing.T) {
    first := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
    second := first.Add(time.Minute)
    dir := t.TempDir()
    times := []time.Time{first, second}
    calls := 0
    c := New(Options{
        ProcRoot: dir, CgroupRoot: dir, DiskPath: dir,
        SampleInterval: time.Millisecond, CacheTTL: time.Hour,
        Now: func() time.Time { t := times[min(calls, len(times)-1)]; calls++; return t },
    })
    assert.Equal(t, first, c.Collect(context.Background()).CollectedAt)
    assert.Equal(t, first, c.Collect(context.Background()).CollectedAt)
}
```

另加 `TestParseLoadavg`、`TestParseUptime`，分别断言 `0.41/0.33/0.28` 与 `864000`。

- [x] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/systeminfo -run 'Test(CPUUsage|ParseMeminfo|CgroupMemory|Collector)' -count=1`
Expected: FAIL，包内类型/函数未定义。

- [x] **Step 3: 实现类型与采集器**

实现要点：

- `New` 补默认值：`ProcRoot=/proc`、`CgroupRoot=/sys/fs/cgroup`、`DiskPath=/`、`SampleInterval=200ms`、`CacheTTL=5s`、`Now=time.Now`。
- `Collect` 使用互斥锁；缓存未过期直接返回；否则采集。每次采集只调用一次 `c.now()`，同一个时间值同时用于 `cachedAt` 和 `Snapshot.CollectedAt`（UTC），保证缓存测试可预测。
- `Snapshot.Hostname` 用 `os.Hostname()`，失败回退 `"unknown"`；`OS/Arch` 用 `runtime.GOOS/GOARCH`；`Cores` 用 `runtime.NumCPU()`。
- `/proc/stat` 解析第一行 `cpu` 的前 8 个计数；`idle = idle + iowait`。两次读取间隔 `SampleInterval`，用 `ctx` 中断等待；`totalDelta <= 0` 返回 `nil`。使用率保留 1 位小数并夹在 0–100。
- `/proc/meminfo` 的 kB 值乘 1024；`MemAvailable` 缺失时用 `MemFree+Buffers+Cached`。
- cgroup 优先 v2（`memory.max`/`memory.current`/`memory.stat` 的 `inactive_file`），`max` 或非法值回退；其次 v1（`memory/memory.limit_in_bytes`、`memory/memory.usage_in_bytes`）。v1 超大哨兵值（`>= 1<<60`）视为无限制。
- `parseLoadavg` 取前三个 float；`parseUptime` 取第一个 float 并取整。
- 磁盘使用率按 `used/(used+available)`，与 `df` 一致；不可用返回 `DiskSnapshot{Path: path}`。
- `disk_unix.go` 使用 `//go:build linux || darwin` 和 `syscall.Statfs`，把 `Bsize/Blocks/Bfree/Bavail` 转为 `uint64`；`disk_other.go` 使用 `//go:build !linux && !darwin` 返回不可用。

- [x] **Step 4: 运行测试确认通过**

Run: `cd apps/server && go test ./internal/systeminfo -count=1`
Expected: PASS。

- [x] **Step 5: 提交**

```bash
git add apps/server/internal/systeminfo
git commit -m "feat(server): add system status collector"
```

---

### Task 2: 管理后台系统状态接口与 OpenAPI

**Files:**
- Create: `apps/server/internal/adminapi/system_handler.go`
- Modify: `apps/server/internal/adminapi/coin_handler.go:20-28`
- Modify: `apps/server/internal/adminapi/role_handler.go:27-41,97-107`
- Modify: `apps/server/internal/router/router.go`（import 与 `adminapi.Options`）
- Modify: `apps/server/internal/adminapi/role_handler_test.go:43-64`（`newFixture` 支持注入）
- Modify: `apps/server/internal/adminapi/admin_handler_test.go:28-80,168-195`
- Create: `apps/server/internal/adminapi/system_handler_test.go`
- Modify: `packages/api/openapi.yaml`（`/admin/stats` 附近新增 path，`AdminStats` schema 附近新增 schema）
- Generated: `apps/web/src/api/schema.d.ts`

**Interfaces:**
- Consumes: `systeminfo.Snapshot`、`systeminfo.New`、`rbac.PermAdminDashboardView`。
- Produces:
  ```go
  type SystemReader interface {
      Collect(ctx context.Context) systeminfo.Snapshot
  }
  // adminapi.Options 新增：
  System SystemReader
  // handler 新增：
  system SystemReader
  ```
  `GET /api/admin/system` 返回 `AdminSystemStatusResponse`。

- [x] **Step 1: 写失败测试**

在 `system_handler_test.go` 中：

```go
type fakeSystem struct{ snap systeminfo.Snapshot }

func (f fakeSystem) Collect(context.Context) systeminfo.Snapshot { return f.snap }

func TestAdminSystemStatus(t *testing.T) {
    usage := 12.3
    total := int64(1000)
    used := int64(400)
    percent := 40.0
    f := newFixture(t, adminapi.Options{System: fakeSystem{snap: systeminfo.Snapshot{
        Hostname: "kapoj-test", OS: "linux", Arch: "amd64",
        CPU: systeminfo.CPUSnapshot{Cores: 8, UsagePercent: &usage},
        Memory: systeminfo.MemorySnapshot{TotalBytes: &total, UsedBytes: &used, UsagePercent: &percent},
        Disk: systeminfo.DiskSnapshot{Path: "/", TotalBytes: &total, UsedBytes: &used, UsagePercent: &percent},
        CollectedAt: time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC),
    }}})
    _, token := f.user(t, "super_system", rbac.RoleCodeSuperAdmin)

    w, resp := f.do(http.MethodGet, "/api/admin/system", token, "")
    requireStatus(t, w, resp, http.StatusOK)
    assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
    data := resp["data"].(map[string]any)
    assert.Equal(t, "kapoj-test", data["hostname"])
    assert.Equal(t, 12.3, data["cpu"].(map[string]any)["usagePercent"])
}
```

同时把 `/api/admin/system` 加入 `TestAdminRoutesRequirePermissions` 的三组路径列表；补充断言：content_admin 200、仅 `admin.audit.view` 的 audit-only 角色 403。

- [x] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/adminapi -run 'TestAdminSystemStatus|TestAdminRoutesRequirePermissions' -count=1`
Expected: FAIL，路由 404 / 选项字段不存在。

- [x] **Step 3: 实现 handler 与路由**

- `system_handler.go` 定义 `SystemReader` 与：
  ```go
  func (h *handler) systemStatus(c *gin.Context) {
      c.Header("Cache-Control", "no-store")
      httpx.OK(c, h.system.Collect(c.Request.Context()))
  }
  ```
- `Options` 增加 `System SystemReader`；`handler` 增加 `system SystemReader`。
- `RegisterRoutes` 中若 `h.system == nil`，设为 `systeminfo.New(systeminfo.Options{})`；无条件注册：
  ```go
  api.GET("/admin/system", append(requirePermission(s, string(rbac.PermAdminDashboardView)), h.systemStatus)...)
  ```
- `router.go` 的 `adminapi.Options` 传入 `System: systeminfo.New(systeminfo.Options{})`。
- `newFixture` 改为 `func newFixture(t *testing.T, opts ...adminapi.Options) *fixture`：默认仍设置 `ProblemImport`/`JudgeSettings`，若传入 options 则复制 `System`（其余字段保持默认）。

- [x] **Step 4: 更新 OpenAPI 并生成类型**

在 `packages/api/openapi.yaml` 新增：

```yaml
  /admin/system:
    get:
      summary: 部署服务器系统状态（admin.dashboard.view）
      description: >-
        读取后端实例所在 Linux 服务器的 CPU、内存、磁盘、负载与运行时长；
        有限的 cgroup 内存限制优先于宿主机 /proc/meminfo；不可用指标为 null；
        结果缓存 5 秒。
      security: [{ bearer: [] }]
      responses:
        '200':
          description: 系统状态
          content:
            application/json:
              schema: { $ref: '#/components/schemas/AdminSystemStatusResponse' }
        '401': { $ref: '#/components/responses/Error' }
        '403': { $ref: '#/components/responses/Error' }
```

新增 `AdminSystemStatus`，必填 `hostname, os, arch, cpu, memory, disk, uptimeSeconds, collectedAt`；`cpu` 必填 `cores, usagePercent, load1, load5, load15`；`memory`/`disk` 的字节数与百分比 `nullable: true`；`uptimeSeconds` 为 `integer/int64` 且 `nullable: true`。新增 `AdminSystemStatusResponse` 的 Envelope 包装。

Run: `corepack pnpm gen:api`
Expected: `apps/web/src/api/schema.d.ts` 出现 `AdminSystemStatus`。

- [x] **Step 5: 运行测试与生成检查**

Run: `cd apps/server && go test ./internal/adminapi -run 'TestAdminSystemStatus|TestAdminRoutesRequirePermissions' -count=1`
Expected: PASS。

Run: `corepack pnpm gen:api && git diff --exit-code apps/web/src/api/schema.d.ts`
Expected: 第二次生成无差异（首次生成后需提交）。

- [x] **Step 6: 提交**

```bash
git add apps/server/internal/adminapi apps/server/internal/router/router.go packages/api/openapi.yaml apps/web/src/api/schema.d.ts
git commit -m "feat(server): expose admin system status endpoint"
```

---

### Task 3: 前端系统状态类型与格式化工具

**Files:**
- Modify: `apps/web/src/utils/format.ts`
- Modify: `apps/web/src/utils/format.spec.ts`
- Modify: `apps/web/src/api/types.ts`
- Modify: `apps/web/src/api/admin.ts`

**Interfaces:**
- Consumes: 生成的 `Schemas['AdminSystemStatus']`。
- Produces:
  ```ts
  export type AdminSystemStatus = Schemas['AdminSystemStatus']
  export const getAdminSystem = () => http.get<AdminSystemStatus>('/admin/system')
  export function formatUptime(seconds: number | null | undefined): string
  // formatBytes 扩展支持 GiB/TiB
  ```

- [x] **Step 1: 写失败测试**

在 `format.spec.ts` 增加：

```ts
it('formats GiB and TiB', () => {
  expect(formatBytes(1024 ** 3)).toBe('1.0 GiB')
  expect(formatBytes(1.5 * 1024 ** 3)).toBe('1.5 GiB')
  expect(formatBytes(1024 ** 4)).toBe('1.0 TiB')
})

it('formats uptime in Chinese units', () => {
  expect(formatUptime(null)).toBe('—')
  expect(formatUptime(-1)).toBe('—')
  expect(formatUptime(0)).toBe('0 秒')
  expect(formatUptime(60)).toBe('1 分钟')
  expect(formatUptime(3660)).toBe('1 小时 1 分钟')
  expect(formatUptime(90061)).toBe('1 天 1 小时')
})
```

- [x] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web exec vitest run src/utils/format.spec.ts`
Expected: FAIL，`formatUptime` 未导出、GiB 格式不符。

- [x] **Step 3: 实现格式化与 API 类型**

- `formatBytes` 使用单位数组 `['B','KiB','MiB','GiB','TiB']`，循环除以 1024；0 字节仍为 `0 B`，无效/负数为 `-`。
- `formatUptime` 按上表规则；秒数向下取整。
- `types.ts` 增加 `export type AdminSystemStatus = Schemas['AdminSystemStatus']`。
- `admin.ts` 增加 `getAdminSystem`，并在 import 列表加入 `AdminSystemStatus`。

- [x] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web exec vitest run src/utils/format.spec.ts`
Expected: PASS。

- [x] **Step 5: 提交**

```bash
git add apps/web/src/utils/format.ts apps/web/src/utils/format.spec.ts apps/web/src/api/types.ts apps/web/src/api/admin.ts
git commit -m "feat(web): add system status types and formatting"
```

---

### Task 4: 管理后台系统状态卡

**Files:**
- Create: `apps/web/src/components/admin/AdminSystemStatus.vue`
- Create: `apps/web/src/components/admin/AdminSystemStatus.spec.ts`
- Modify: `apps/web/src/views/AdminDashboardView.vue`
- Modify: `apps/web/src/views/AdminDashboardView.spec.ts`

**Interfaces:**
- Consumes: `getAdminSystem()`、`AdminSystemStatus`、`formatBytes`、`formatUptime`、`AppSurface`、`AppLoadingState`、`AppErrorState`。
- Produces: `AdminSystemStatus.vue`，无 props；内部 10 秒轮询。

- [x] **Step 1: 写失败测试**

`AdminSystemStatus.spec.ts` 使用 `vi.mock('@/api/admin', () => ({ getAdminSystem: vi.fn() }))`，构造完整快照并断言：

```ts
it('renders cpu, memory, disk and uptime', async () => {
  mockGetAdminSystem.mockResolvedValue(snapshot())
  const wrapper = await mountStatus()
  expect(wrapper.text()).toContain('系统状态')
  expect(wrapper.text()).toContain('12.3%')
  expect(wrapper.text()).toContain('8 核')
  expect(wrapper.text()).toContain('4.0 GiB')
  expect(wrapper.text()).toContain('40.0%')
  expect(wrapper.text()).toContain('1 天 1 小时')
  expect(wrapper.text()).toContain('kapoj-test')
})

it('shows unavailable instead of zero for null metrics', async () => {
  mockGetAdminSystem.mockResolvedValue(snapshot({ cpu: { ...cpu, usagePercent: null, load1: null, load5: null, load15: null }, memory: { totalBytes: null, usedBytes: null, usagePercent: null }, disk: { ...disk, totalBytes: null, usedBytes: null, usagePercent: null }, uptimeSeconds: null }))
  const wrapper = await mountStatus()
  expect(wrapper.findAll('[data-test="metric-unavailable"]').length).toBeGreaterThanOrEqual(4)
  expect(wrapper.text()).not.toContain('0%')
})

it('polls every 10 seconds and stops on unmount', async () => { /* fake timers */ })
it('skips polling while the document is hidden', async () => { /* spy document.visibilityState = 'hidden' */ })
it('keeps stale data when a refresh fails', async () => { /* first resolve, advance, reject, expect old text + "更新失败，显示上次数据" */ })
it('retries after an initial failure', async () => { /* reject once, click "重试", expect data */ })
```

`AdminDashboardView.spec.ts`：

- mock 工厂增加 `getAdminSystem: vi.fn()`。
- `mountPage` 加 `global.stubs: { AdminSystemStatus: true }`。
- 有 dashboard 权限时断言 `wrapper.find('admin-system-status-stub').exists()` 为 true；无权限时 false。

- [x] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web exec vitest run src/components/admin/AdminSystemStatus.spec.ts src/views/AdminDashboardView.spec.ts`
Expected: FAIL，组件不存在。

- [x] **Step 3: 实现组件与接入**

组件要求：

- `const POLL_INTERVAL = 10_000`；`onMounted` 立即 `load()` 并 `setInterval`；`onBeforeUnmount` 清理；`document.visibilityState === 'hidden'` 时跳过轮询；`loading` 时跳过重复请求。
- 首次加载显示 `AppLoadingState label="正在加载系统状态"`；首次失败显示 `AppErrorState` 与重试；有旧数据时刷新失败只显示 `更新失败，显示上次数据`。
- 三块指标使用 `data-test="system-cpu|system-memory|system-disk"`；空值文案 `data-test="metric-unavailable"` 且文本为「不可用」。
- 进度条宽度 0–100%，颜色阈值 `<70` 成功、`70–89` 警告、`>=90` 危险；空值不显示填充。
- 副文案精确格式：
  - CPU：`8 核 · 负载 0.41 / 0.33 / 0.28`
  - 内存：`已用 4.0 GiB / 15.6 GiB`
  - 磁盘：`已用 40.0 GiB / 100.0 GiB · /`
- 元信息显示 hostname、`linux/amd64`、`运行 1 天 1 小时`、`更新于 <formatDateTime>`。
- `AdminDashboardView.vue` 在统计卡网格之后、`canViewAudit` 的「最近审计」之前插入 `<AdminSystemStatus />`，仅在 `stats` 已加载的 `template` 内。

- [x] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web exec vitest run src/components/admin/AdminSystemStatus.spec.ts src/views/AdminDashboardView.spec.ts`
Expected: PASS。

- [x] **Step 5: 提交**

```bash
git add apps/web/src/components/admin/AdminSystemStatus.vue apps/web/src/components/admin/AdminSystemStatus.spec.ts apps/web/src/views/AdminDashboardView.vue apps/web/src/views/AdminDashboardView.spec.ts
git commit -m "feat(web): show system status on admin dashboard"
```

---

### Task 5: 评测记录题目名称搜索

**Files:**
- Create: `apps/web/src/components/ProblemSearchInput.vue`
- Create: `apps/web/src/components/ProblemSearchInput.spec.ts`
- Modify: `apps/web/src/views/SubmissionsView.vue`
- Modify: `apps/web/src/views/SubmissionsView.spec.ts`

**Interfaces:**
- Consumes: `listProblems({ keyword, scope: 'public', pageSize: 8 })`、`ProblemListItem`、PrimeVue `AutoComplete`。
- Produces:
  ```ts
  // ProblemSearchInput.vue
  defineProps<{ modelValue: number | null }>()
  defineEmits<{ 'update:modelValue': [value: number | null] }>()
  ```
  内部 AutoComplete 模型允许 `ProblemListItem | string | null`。

- [x] **Step 1: 写失败测试**

`ProblemSearchInput.spec.ts`：

```ts
it('searches titles and renders title with problem id', async () => {
  vi.useFakeTimers()
  mockListProblems.mockResolvedValue(page([problem({ id: 3, title: '两数之和' })]))
  const wrapper = mountInput()
  await wrapper.find('input').setValue('两数')
  vi.advanceTimersByTime(250)
  await flushPromises()
  expect(mockListProblems).toHaveBeenCalledWith({ keyword: '两数', scope: 'public', pageSize: 8 })
  expect(document.body.textContent).toContain('两数之和')
  expect(document.body.textContent).toContain('#3')
  vi.useRealTimers()
})

it('emits the selected id and clears it when the text is edited', async () => {
  const wrapper = mountInput()
  wrapper.findComponent(AutoComplete).vm.$emit('update:modelValue', problem({ id: 3, title: '两数之和' }))
  await flushPromises()
  expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([3])
  wrapper.findComponent(AutoComplete).vm.$emit('update:modelValue', '两数之和（改）')
  await flushPromises()
  expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([null])
})

it('treats pure numeric input as a problem id without searching', async () => {
  const wrapper = mountInput()
  wrapper.findComponent(AutoComplete).vm.$emit('update:modelValue', '42')
  await flushPromises()
  expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([42])
  expect(mockListProblems).not.toHaveBeenCalled()
})

it('shows #id for an external model value', async () => {
  const wrapper = mountInput(7)
  await flushPromises()
  expect((wrapper.find('input').element as HTMLInputElement).value).toBe('#7')
})

it('ignores stale responses', async () => {
  // 两次 complete：先 resolve 第二次，再 resolve 第一次；最终候选必须是第二次的结果。
})
```

`SubmissionsView.spec.ts` 增加 `vi.mock('@/api/problems', ...)`，默认 `{ total: 0, items: [] }`，并增加：

- 选中题目后提交：`wrapper.findComponent(ProblemSearchInput).vm.$emit('update:modelValue', 3)`，提交表单，断言 `router.currentRoute.value.query.problemId === '3'` 且 `listSubmissions` 收到 `problemId: 3`。
- `/submissions?problemId=1` 时输入框值为 `#1`。
- 纯数字 ID 输入后提交仍然生效。

- [x] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web exec vitest run src/components/ProblemSearchInput.spec.ts src/views/SubmissionsView.spec.ts`
Expected: FAIL，组件不存在/筛选仍为数字输入。

- [x] **Step 3: 实现 ProblemSearchInput**

关键行为：

- `<AutoComplete v-model="model" :suggestions="suggestions" option-label="title" input-id="filter-problem" placeholder="标题或 ID" show-clear :delay="250" :min-length="1" empty-search-message="没有找到题目" fluid @complete="onComplete" />`
- 选中候选项由 AutoComplete 写入对象模型，随后由 `watch(model)` 统一发出 ID；不要再额外监听 `option-select`，避免重复 emit。
- `onComplete`：trim 后为空或纯数字则清空候选且不请求；否则 `listProblems({ keyword: query, scope: 'public', pageSize: 8 })`，用请求序号丢弃旧响应。
- 自定义 `#option`：左侧 `option.title`，右侧 `#{{ option.id }}`。
- `watch(model)`：
  - 对象 → emit `value.id`。
  - 纯数字字符串 → emit `Number(text)`。
  - 其它字符串/空 → emit `null`。
  - 使用 `internalEmit` 标记避免父组件回写覆盖用户输入。
- `watch(() => props.modelValue, ..., { immediate: true })`：
  - `internalEmit` 为 true 时跳过。
  - 对象 ID 已匹配、或当前字符串等于 `#ID`/纯数字 ID 时跳过。
  - 否则用 `externalSync` 标记把 model 设为 `#ID` 或空字符串。
- `@clear` 或 model 变为空时 emit `null`。

- [x] **Step 4: 接入 SubmissionsView**

- 删除题目 `InputNumber`；`InputNumber` 仍用于「比赛 ID」「用户 ID」，保留 import。
- 用 `<ProblemSearchInput v-model="filters.problemId" />`，标签「题目」，`for="filter-problem"`。
- `FilterState`、`queryFrom`、`listSubmissions` 不变。

- [x] **Step 5: 运行测试确认通过**

Run: `corepack pnpm --filter web exec vitest run src/components/ProblemSearchInput.spec.ts src/views/SubmissionsView.spec.ts`
Expected: PASS，现有评测记录测试全部通过。

- [x] **Step 6: 提交**

```bash
git add apps/web/src/components/ProblemSearchInput.vue apps/web/src/components/ProblemSearchInput.spec.ts apps/web/src/views/SubmissionsView.vue apps/web/src/views/SubmissionsView.spec.ts
git commit -m "feat(web): search submissions by problem title"
```

---

### Task 6: 抽取可复用 Rating 曲线

**Files:**
- Create: `apps/web/src/components/RatingSparkline.vue`
- Create: `apps/web/src/components/RatingSparkline.spec.ts`
- Modify: `apps/web/src/components/RatingHistoryCard.vue`
- Test: `apps/web/src/components/RatingHistoryCard.spec.ts`（现有测试保持通过）

**Interfaces:**
- Consumes: 无。
- Produces:
  ```ts
  // RatingSparkline.vue
  defineProps<{
    values: number[]
    label: string
    width?: number   // default 320
    height?: number  // default 80
    padding?: number // default 10
  }>()
  ```
  渲染 `svg.rating-chart`、`polyline.rating-chart__line`、`circle.rating-chart__dot`。

- [x] **Step 1: 写失败测试**

`RatingSparkline.spec.ts`：

```ts
it('renders a chronological accessible polyline', () => {
  const wrapper = mount(RatingSparkline, { props: { values: [1400, 1600], label: '测试曲线' } })
  const svg = wrapper.find('svg.rating-chart')
  expect(svg.attributes('viewBox')).toBe('0 0 320 80')
  expect(svg.attributes('role')).toBe('img')
  expect(svg.attributes('aria-label')).toBe('测试曲线')
  const points = wrapper.findAll('polyline')[0]!.attributes('points')!.trim().split(/\s+/)
  expect(points).toHaveLength(2)
  expect(Number(points[0]!.split(',')[0])).toBeLessThan(Number(points[1]!.split(',')[0]))
})

it('does not render for fewer than two values', () => {
  const wrapper = mount(RatingSparkline, { props: { values: [1500], label: '测试曲线' } })
  expect(wrapper.find('svg').exists()).toBe(false)
})

it('handles equal ratings without NaN', () => {
  const wrapper = mount(RatingSparkline, { props: { values: [1500, 1500], label: '测试曲线' } })
  expect(wrapper.find('polyline').attributes('points')).not.toContain('NaN')
})
```

- [x] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web exec vitest run src/components/RatingSparkline.spec.ts`
Expected: FAIL，组件不存在。

- [x] **Step 3: 实现 RatingSparkline 并重构 RatingHistoryCard**

- 将 `RatingHistoryCard.vue` 的 SVG 计算与样式迁移到 `RatingSparkline.vue`；数值全相同时 y 固定在 `height / 2`。
- `RatingHistoryCard` 用：
  ```ts
  const chronological = computed(() => [...items.value].reverse())
  const chartValues = computed(() => chronological.value.map((entry) => entry.ratingAfter))
  const chartLabel = computed(() => `Rating 历史曲线：共 ${chartValues.value.length} 条 Rating 变化，Rating 从 ${chartValues.value[0]} 到 ${chartValues.value[chartValues.value.length - 1]}。`)
  ```
- 模板保留 `<figure v-if="chartValues.length >= 2" class="rating-history__chart"><RatingSparkline :values="chartValues" :label="chartLabel" /></figure>`。
- 保留卡片原有标题、当前 Rating、表格、分页和空/错状态；现有测试中的 `svg.rating-chart`、`viewBox`、`polyline` 查询必须继续通过。

- [x] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web exec vitest run src/components/RatingSparkline.spec.ts src/components/RatingHistoryCard.spec.ts`
Expected: PASS。

- [x] **Step 5: 提交**

```bash
git add apps/web/src/components/RatingSparkline.vue apps/web/src/components/RatingSparkline.spec.ts apps/web/src/components/RatingHistoryCard.vue
git commit -m "refactor(web): extract reusable rating sparkline"
```

---

### Task 7: Agent 详情 Rating 曲线

**Files:**
- Create: `apps/web/src/components/AgentRatingChart.vue`
- Create: `apps/web/src/components/AgentRatingChart.spec.ts`
- Modify: `apps/web/src/views/AgentDetailView.vue`
- Modify: `apps/web/src/views/AgentDetailView.spec.ts`

**Interfaces:**
- Consumes: `getAgentRatingHistory(agentId, { page: 1, pageSize: 20 })`、`AgentRatingRow`、`RatingSparkline`。
- Produces:
  ```ts
  // AgentRatingChart.vue
  defineProps<{ agentId: string | number; rating: number }>()
  ```

- [x] **Step 1: 写失败测试**

`AgentRatingChart.spec.ts`：

```ts
it('loads the latest 20 entries and draws them chronologically', async () => {
  mockHistory.mockResolvedValue(page([
    row({ id: 3, ratingAfter: 1600, createdAt: '2026-01-03T00:00:00Z' }),
    row({ id: 2, ratingAfter: 1500, createdAt: '2026-01-02T00:00:00Z' }),
    row({ id: 1, ratingAfter: 1400, createdAt: '2026-01-01T00:00:00Z' }),
  ]))
  const wrapper = await mountChart()
  expect(mockHistory).toHaveBeenCalledWith(11, { page: 1, pageSize: 20 })
  expect(wrapper.text()).toContain('Rating 曲线')
  expect(wrapper.text()).toContain('最近 20 条 Rating 变化')
  const points = wrapper.find('polyline').attributes('points')!.trim().split(/\s+/)
  expect(Number(points[0]!.split(',')[0])).toBeLessThan(Number(points[2]!.split(',')[0]))
})
```

再覆盖：0 条显示「暂无 Rating 变化」；1 条显示「再完成一次 Rating 变化后显示曲线」且无 SVG；请求失败显示「加载 Rating 曲线失败，请稍后再试」并可重试；切换 `agentId` 重新请求。

`AgentDetailView.spec.ts` 的 `mountPage` 增加 stub：

```ts
stubs: {
  AgentRatingChart: {
    name: 'AgentRatingChart',
    props: ['agentId', 'rating'],
    template: '<div data-test="agent-rating-chart" :data-agent-id="agentId" :data-rating="rating" />',
  },
},
```

断言资料卡、曲线、历史卡的 HTML 顺序，且曲线收到 `agentId="11"`、`rating="1532"`。

- [x] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web exec vitest run src/components/AgentRatingChart.spec.ts src/views/AgentDetailView.spec.ts`
Expected: FAIL，组件不存在。

- [x] **Step 3: 实现 AgentRatingChart**

- `AppSurface as="section" padding="lg"`，`data-test="agent-rating-chart"`。
- 标题「Rating 曲线」、副标题「最近 20 条 Rating 变化」、右侧「当前 Rating 1532」。
- `const values = computed(() => [...rows.value].reverse().map((row) => row.ratingAfter))`。
- `rows.length >= 2` 时 `<figure class="agent-rating-chart__figure"><RatingSparkline :values="values" :label="chartLabel" /></figure>`。
- 请求序号 + `onBeforeUnmount` 防止过期响应。
- 错误态独立，不显示「Rating 历史」表格的错误文案。

- [x] **Step 4: 接入 AgentDetailView**

在资料卡 `</AppSurface>` 之后、`history-surface` 之前插入：

```vue
<AgentRatingChart :agent-id="currentId()" :rating="agent.rating" />
```

- [x] **Step 5: 运行测试确认通过**

Run: `corepack pnpm --filter web exec vitest run src/components/AgentRatingChart.spec.ts src/views/AgentDetailView.spec.ts`
Expected: PASS。

- [x] **Step 6: 提交**

```bash
git add apps/web/src/components/AgentRatingChart.vue apps/web/src/components/AgentRatingChart.spec.ts apps/web/src/views/AgentDetailView.vue apps/web/src/views/AgentDetailView.spec.ts
git commit -m "feat(web): add agent rating chart"
```

---

### Task 8: 侧边栏状态、品牌与导航仅图标支持

**Files:**
- Create: `apps/web/src/composables/useSidebarState.ts`
- Create: `apps/web/src/composables/useSidebarState.spec.ts`
- Modify: `apps/web/src/components/layout/AppBrand.vue`
- Modify: `apps/web/src/components/layout/AppBrand.spec.ts`
- Modify: `apps/web/src/components/layout/AppNav.vue`
- Modify: `apps/web/src/components/layout/AppNav.spec.ts`
- Modify: `apps/web/src/components/layout/AdminNav.vue`
- Modify: `apps/web/src/components/layout/AdminNav.spec.ts`

**Interfaces:**
- Consumes: `localStorage`（可注入）。
- Produces:
  ```ts
  export type SidebarMode = 'expanded' | 'collapsed' | 'hidden'
  export interface SidebarStorage {
    getItem(key: string): string | null
    setItem(key: string, value: string): void
  }
  export function useSidebarState(storage?: SidebarStorage): {
    mode: Ref<SidebarMode>
    collapse(): void
    expand(): void
    hide(): void
    toggleCollapsed(): void
  }
  ```
  `AppBrand` 新增 `compact?: boolean`；`AppNav`/`AdminNav` 新增 `collapsed?: boolean`。

- [x] **Step 1: 写失败测试**

`useSidebarState.spec.ts`：

```ts
it('reads and persists the mode', () => {
  const storage = { getItem: vi.fn(() => 'collapsed'), setItem: vi.fn() }
  const { mode, expand, hide } = useSidebarState(storage)
  expect(mode.value).toBe('collapsed')
  expand()
  expect(storage.setItem).toHaveBeenLastCalledWith('kapoj.sidebar.mode', 'expanded')
  hide()
  expect(storage.setItem).toHaveBeenLastCalledWith('kapoj.sidebar.mode', 'hidden')
})

it('falls back to expanded for invalid or throwing storage', () => {
  const storage = { getItem: () => 'bogus', setItem: () => { throw new Error('quota') } }
  const { mode, collapse } = useSidebarState(storage)
  expect(mode.value).toBe('expanded')
  expect(() => collapse()).not.toThrow()
  expect(mode.value).toBe('collapsed')
})
```

`AppBrand.spec.ts` 增加 compact 断言：根节点有 `app-brand--compact`。`AppNav.spec.ts`/`AdminNav.spec.ts` 增加：

```ts
const wrapper = await mountNav({ collapsed: true }) // 调整 helper 接收 props
expect(wrapper.find('nav').classes()).toContain('app-nav--collapsed')
exportLink.attributes('title') === '题库'
exportLink.attributes('aria-label') === '题库'
```

- [x] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web exec vitest run src/composables/useSidebarState.spec.ts src/components/layout/AppBrand.spec.ts src/components/layout/AppNav.spec.ts src/components/layout/AdminNav.spec.ts`
Expected: FAIL，composable/props 不存在。

- [x] **Step 3: 实现 composable 与组件支持**

- `useSidebarState`：键 `kapoj.sidebar.mode`；读取时校验三值；写入用 try/catch；未注入 storage 时使用 `typeof localStorage !== 'undefined' ? localStorage : null`；`collapse()` 设为 `collapsed`，`expand()` 设为 `expanded`，`hide()` 设为 `hidden`，`toggleCollapsed()` 在 expanded/collapsed 间切换，hidden 时恢复 expanded。
- `AppBrand`：`compact?: boolean`，根节点加 `app-brand--compact`；CSS 隐藏 `.app-brand__name`/`.app-brand__badge`，`.app-brand__logo` 最大宽度 34px。
- `AppNav`/`AdminNav`：`withDefaults(defineProps<{ collapsed?: boolean }>(), { collapsed: false })`；根节点加 `app-nav--collapsed`/`admin-nav--collapsed`；链接和禁用项在 collapsed 时设置 `title`/`aria-label`；CSS 隐藏 label/text/soon 并居中图标。

- [x] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web exec vitest run src/composables/useSidebarState.spec.ts src/components/layout/AppBrand.spec.ts src/components/layout/AppNav.spec.ts src/components/layout/AdminNav.spec.ts`
Expected: PASS。

- [x] **Step 5: 提交**

```bash
git add apps/web/src/composables/useSidebarState.ts apps/web/src/composables/useSidebarState.spec.ts apps/web/src/components/layout/AppBrand.vue apps/web/src/components/layout/AppBrand.spec.ts apps/web/src/components/layout/AppNav.vue apps/web/src/components/layout/AppNav.spec.ts apps/web/src/components/layout/AdminNav.vue apps/web/src/components/layout/AdminNav.spec.ts
git commit -m "feat(web): add collapsible navigation primitives"
```

---

### Task 9: AppShell 三态侧边栏与布局接入

**Files:**
- Modify: `apps/web/src/components/layout/AppShell.vue`
- Modify: `apps/web/src/components/layout/AppShell.spec.ts`
- Modify: `apps/web/src/layouts/DefaultLayout.vue`
- Modify: `apps/web/src/layouts/AdminLayout.vue`
- Modify: `apps/web/src/styles/tokens.css`

**Interfaces:**
- Consumes: `useSidebarState`、`AppBrand` 的 `compact`、`AppNav`/`AdminNav` 的 `collapsed`。
- Produces: `AppShell` 根节点类 `app-shell--expanded|collapsed|hidden`；桌面 nav 插槽参数 `{ navigate, collapsed }`；移动 Drawer 始终 `collapsed: false`。

- [x] **Step 1: 写失败测试**

`AppShell.spec.ts` 的 `beforeEach` 增加 `localStorage.clear()`。nav 插槽改为接收 `collapsed`：

```ts
nav: ({ navigate, collapsed }: { navigate: () => void; collapsed: boolean }) =>
  h('button', {
    id: 'nav-close',
    'data-collapsed': String(collapsed),
    onClick: navigate,
  }, '导航项'),
```

新增：

```ts
it('collapses the sidebar to icons', async () => {
  localStorage.clear()
  const { wrapper } = await mountShell()
  expect(wrapper.find('.app-shell').classes()).toContain('app-shell--expanded')
  await wrapper.find('.app-sidebar__toggle').trigger('click')
  expect(wrapper.find('.app-shell').classes()).toContain('app-shell--collapsed')
  expect(wrapper.find('#app-sidebar').exists()).toBe(true)
  expect(wrapper.find('#app-sidebar-nav #nav-close').attributes('data-collapsed')).toBe('true')
  expect(localStorage.getItem('kapoj.sidebar.mode')).toBe('collapsed')
})

it('hides the sidebar and restores it from the header', async () => {
  localStorage.clear()
  const { wrapper } = await mountShell()
  await wrapper.find('.app-sidebar__hide').trigger('click')
  expect(wrapper.find('#app-sidebar').exists()).toBe(false)
  expect(wrapper.find('.app-sidebar-reveal').exists()).toBe(true)
  expect(wrapper.find('.app-shell').classes()).toContain('app-shell--hidden')
  await wrapper.find('.app-sidebar-reveal').trigger('click')
  expect(wrapper.find('#app-sidebar').exists()).toBe(true)
  expect(wrapper.find('.app-shell').classes()).toContain('app-shell--expanded')
  expect(localStorage.getItem('kapoj.sidebar.mode')).toBe('expanded')
})

it('applies a persisted mode on mount', async () => {
  localStorage.setItem('kapoj.sidebar.mode', 'collapsed')
  const { wrapper } = await mountShell()
  expect(wrapper.find('.app-shell').classes()).toContain('app-shell--collapsed')
})
```

现有移动 Drawer 测试增加断言：移动 nav 中 `data-collapsed` 为 `false`。

- [x] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web exec vitest run src/components/layout/AppShell.spec.ts`
Expected: FAIL，类名/按钮不存在。

- [x] **Step 3: 实现 AppShell 与布局**

- `tokens.css` 增加 `--kapoj-sidebar-width-collapsed: 76px;`。
- `AppShell` 引入 `useSidebarState` 与 `nextTick`，维护 `sidebarToggle`/`sidebarReveal` 模板 ref。
- 根节点 `:class="['app-shell', \`app-shell--${sidebarMode}\`]"`。
- `<aside v-if="sidebarMode !== 'hidden'" id="app-sidebar" class="app-sidebar" :class="{ 'app-sidebar--collapsed': sidebarMode === 'collapsed' }">`。
- 顶部 `.app-sidebar__head`：`AppBrand :compact="sidebarMode === 'collapsed'"` + 两个按钮：
  - `.app-sidebar__toggle`：图标随状态，`aria-label`「收起侧边栏」/「展开侧边栏」，`aria-controls="app-sidebar"`，`:aria-expanded="sidebarMode === 'expanded'"`。
  - `.app-sidebar__hide`：`pi pi-eye-slash`，`aria-label="隐藏侧边栏"`。
- Header 最左侧在 hidden 时显示 `.app-sidebar-reveal`，`pi pi-angle-double-right`，`aria-label="显示侧边栏"`；点击 `expand()` 并聚焦侧边栏切换按钮；隐藏时聚焦恢复按钮。
- 桌面 nav 插槽传 `:collapsed="sidebarMode === 'collapsed'"`；移动 Drawer 的 nav 插槽传 `:collapsed="false"`。
- CSS：
  - `.app-shell--collapsed { grid-template-columns: var(--kapoj-sidebar-width-collapsed) minmax(0, 1fr); }`
  - `.app-shell--hidden { grid-template-columns: minmax(0, 1fr); }`
  - collapsed 时侧边栏 padding 缩小、head 纵向、footer 只显示脉冲、工具按钮并排居中。
  - `.app-sidebar-reveal` 桌面 hidden 时显示；`max-width: 900px` 强制隐藏，保持汉堡按钮。
- `DefaultLayout.vue` / `AdminLayout.vue`：插槽改为 `#nav="{ navigate, collapsed }"` 并传 `:collapsed="collapsed"`。

- [x] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web exec vitest run src/components/layout/AppShell.spec.ts src/layouts/DefaultLayout.spec.ts src/layouts/AdminLayout.spec.ts`
Expected: PASS。

- [x] **Step 5: 提交**

```bash
git add apps/web/src/components/layout/AppShell.vue apps/web/src/components/layout/AppShell.spec.ts apps/web/src/layouts/DefaultLayout.vue apps/web/src/layouts/AdminLayout.vue apps/web/src/styles/tokens.css
git commit -m "feat(web): add collapsible sidebar states"
```

---

### Task 10: 全量验证、文档同步与交付

**Files:**
- Modify: `docs/开发日志.md`
- Modify: `docs/任务清单.md`
- Modify: `DEVELOPMENT.md`（仅当已有接口或监控章节需要补充）
- No source changes expected.

**Interfaces:**
- Consumes: 前九个任务的全部产物。
- Produces: 通过验证的功能分支，可合并到 `main`。

- [x] **Step 1: 运行前端全量测试与构建**

Run: `corepack pnpm --filter web exec vitest run`
Expected: 全部 PASS。

Run: `corepack pnpm --filter web build`
Expected: `vue-tsc` 与 Vite 构建成功。

Run: `corepack pnpm --filter web lint`
Expected: ESLint 与 Prettier 检查通过。

- [x] **Step 2: 运行后端测试**

Run: `cd apps/server && go test ./internal/systeminfo ./internal/adminapi -count=1`
Expected: PASS。

Run: `cd apps/server && go test ./... -count=1`
Expected: PASS；若受本机数据库/Redis 环境限制，记录失败项并确认与本变更无关。

- [x] **Step 3: 确认 OpenAPI 生成无漂移**

Run: `corepack pnpm gen:api && git diff --exit-code apps/web/src/api/schema.d.ts`
Expected: 无差异。

- [x] **Step 4: 更新项目文档**

按 `skills/dev-docs-sync` 约定：

- `docs/开发日志.md` 追加一条记录：题目搜索、Agent Rating 曲线、侧边栏三态、`GET /api/admin/system`、测试与验证结果。
- `docs/任务清单.md` 更新对应功能状态（若存在）。
- 若 `DEVELOPMENT.md` 有管理接口/监控章节，补充系统状态接口、权限、`null` 指标与 5 秒缓存说明。
- 不修改本任务无关的本地文件。

- [x] **Step 5: 提交文档**

```bash
git add docs/开发日志.md docs/任务清单.md DEVELOPMENT.md
git commit -m "docs: record site polish and system status"
```

- [x] **Step 6: 合并、推送与本地栈验证**

- 调用 `superpowers:finishing-a-development-branch` 技能；按用户既定流程本地合并到 `main`（不使用 PR）。
- 推送 `main`：`git push origin main`。
- 在仓库根目录重建本地栈（按既有命令）并重启后端/Caddy 前端。
- 健康检查：`curl -fsS http://localhost:8080/health` 与 `curl -fsS http://localhost:5173/` 返回 200。
- 手工验证：
  1. 测评记录输入题目名称，下拉显示 `标题 + #ID`，选中后 URL 出现 `problemId`。
  2. 打开任一 Agent 详情，资料卡下显示曲线，分页历史表仍正常。
  3. 侧边栏切换三态，刷新后保持；隐藏时左上角按钮可恢复。
  4. 管理后台概览显示 CPU/内存/磁盘/运行时长，等待 10 秒自动刷新。
- 清理 worktree（按 finishing 技能执行），确认 `main` 干净且剩余无关本地文件未被提交。

---

## Self-Review 记录

- **Spec coverage:** 题目搜索 → Task 5；Agent 曲线 → Task 6/7；侧边栏 → Task 8/9；系统状态 → Task 1/2/3/4；OpenAPI/文档 → Task 2/10。
- **Placeholder scan:** 无 TBD；所有组件、类型、事件、文案与测试断言均已指定。
- **Type consistency:** `AdminSystemStatus`、`getAdminSystem`、`SidebarMode`、`AgentRatingChart` 的 props 在前后任务一致；`problemId` 契约未变。
- **Review Focus:** 五个高风险输入均在对应任务中有测试。
