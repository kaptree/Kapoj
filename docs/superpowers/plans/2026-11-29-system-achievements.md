# 系统内置 200 项成就实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 用代码内置的 200 项成就取代后台可配置成就，完成统计快照、金币奖励、历史回填、API/前端改造与后台编辑能力移除。

**Architecture:** 成就目录固化在 Go 代码中；`StatsBuilder` 一次聚合用户指标，评估器最多 5 轮匹配 200 个单指标阈值；`user_achievements` 改按 `achievement_code` 存储，金币流水使用独立 `ref_type='achievement_code'`；启动后台任务分批回填历史用户，只评估成就，不触发任务/称号副作用。

**Tech Stack:** Go 1.26 + Gin + GORM + PostgreSQL 17；Vue 3 + TypeScript + PrimeVue 4 + Vitest；OpenAPI 3.0.3 + openapi-typescript。

**Spec:** `docs/superpowers/specs/2026-11-29-system-achievements-design.md`

## Global Constraints

- 成就目录必须恰好 200 项，10 类各 20 项，ID 1–200、code 唯一。
- 等级奖励固定：铜 2、银 5、金 10、铂 20、钻 50；目录等级分布为铜 52 / 银 49 / 金 52 / 铂 29 / 钻 18。
- 所有人类成就指标排除 `agent_id IS NOT NULL` 的 Agent 提交。
- `lte` 指标无数据时返回 `ok=false`，不得用 0 触发解锁或显示 100% 进度。
- 成就定义只能由代码修改；后台编辑 API、权限、Tab、组件全部删除。
- 旧 `first-ac`/`first-contest` 解锁映射到 `solve.first`/`contest.first`，不重复发奖；旧金币保留。
- 历史回填补发金币；回填只评估成就，不执行任务/称号评估；`unlocked_at` 写回填时间。
- 新增成就金币流水使用 `ref_type='achievement_code'`、`ref_id=definition.ID`。
- 评估最多 5 轮，直到一轮没有新解锁；`coins_earned` 包含成就奖励。
- 不新增 Go/npm 依赖；不改变任务、徽章、称号的后台配置能力。
- 在独立 worktree 中开发，完成后本地合并 `main`、推送并验证 CI。

## Review Focus

- 无 Rated 比赛/无 AC/无最短代码时，`contest_best_rank`、`min_ac_code_length`、`fastest_ac_ms` 不能以 0 解锁成就；由 Task 3/4 的 no-data 测试覆盖。
- 成就奖励推高 `coins_earned`/`coin_balance` 后，金币成就必须在后续轮次解锁；由 Task 4 的 fixpoint 测试覆盖。
- 旧 `first-ac`/`first-contest` 解锁必须保留且不重复发币，新金币流水不能与旧 ID 冲突；由 Task 4 的 legacy mapping/idempotency 测试覆盖。
- Agent 提交不能解锁人类语言、速度、内存、重试或比赛成就；由 Task 3 的 agent-exclusion 测试覆盖。
- 回填必须断点续跑、幂等，且不能批量完成任务或解锁称号；由 Task 5 的 backfill side-effect/resume 测试覆盖。

---

## Preflight: 独立 Worktree

- [ ] 调用 `superpowers:using-git-worktrees` 创建独立 worktree，建议分支 `feat/system-achievements-2026-11-29`。
- [ ] 安装依赖：`corepack pnpm install --frozen-lockfile`。
- [ ] 确认基线：`git status --short` 干净；`corepack pnpm --filter web exec vitest run src/views/AchievementsView.spec.ts` 通过。

---

### Task 1: 200 项代码目录与校验

**Files:**
- Create: `apps/server/internal/gamification/achievement_catalog.go`
- Test: `apps/server/internal/gamification/achievement_catalog_test.go`

**Interfaces:**
- Consumes: 设计文档第 7 节 200 项目录与第 5/6 节类型。
- Produces:
  ```go
  type AchievementCategory string
  const (
      CategoryStart AchievementCategory = "start"
      // solve, difficulty, language, judge, contest, rating, author, learning, extra
  )
  type AchievementTier string
  const (
      TierBronze AchievementTier = "bronze"
      // silver, gold, platinum, diamond
  )
  type Compare string
  const (
      CompareGTE Compare = "gte"
      CompareLTE Compare = "lte"
  )
  type Metric string // 73 个 Metric 常量
  type AchievementDefinition struct {
      ID int64; Code, Name string
      Category AchievementCategory
      Tier AchievementTier
      Icon string
      Metric Metric
      Param string
      Compare Compare
      Threshold int64
      SortOrder int
  }
  var AchievementCatalog []AchievementDefinition // 200
  var AchievementByCode map[string]AchievementDefinition
  func tierReward(AchievementTier) int64
  func (d AchievementDefinition) RewardCoins() int64
  func MetricLabel(m Metric, param string) string
  func (d AchievementDefinition) Description() string
  func mapLegacyAchievementCode(code string) (string, bool)
  ```

- [ ] **Step 1: 写目录失败测试**

测试名与断言：

```go
func TestAchievementCatalogShape(t *testing.T) {
    require.Len(t, AchievementCatalog, 200)
    require.Len(t, AchievementByCode, 200)
    ids := map[int64]bool{}
    codes := map[string]bool{}
    perCategory := map[AchievementCategory]int{}
    perTier := map[AchievementTier]int{}
    for _, d := range AchievementCatalog {
        require.False(t, ids[d.ID], d.Code)
        require.False(t, codes[d.Code], d.Code)
        ids[d.ID], codes[d.Code] = true, true
        require.NotEmpty(t, d.Name)
        require.Greater(t, d.Threshold, int64(0))
        require.NotEmpty(t, d.Icon)
        perCategory[d.Category]++
        perTier[d.Tier]++
        require.NotEmpty(t, MetricLabel(d.Metric, d.Param), d.Code)
        require.NotEmpty(t, d.Description(), d.Code)
    }
    for i := int64(1); i <= 200; i++ { require.True(t, ids[i], "missing id %d", i) }
    assert.Equal(t, map[AchievementCategory]int{
        CategoryStart: 20, CategorySolve: 20, CategoryDifficulty: 20,
        CategoryLanguage: 20, CategoryJudge: 20, CategoryContest: 20,
        CategoryRating: 20, CategoryAuthor: 20, CategoryLearning: 20, CategoryExtra: 20,
    }, perCategory)
    assert.Equal(t, map[AchievementTier]int{
        TierBronze: 52, TierSilver: 49, TierGold: 52,
        TierPlatinum: 29, TierDiamond: 18,
    }, perTier)
    assert.EqualValues(t, 2, tierReward(TierBronze))
    assert.EqualValues(t, 5, tierReward(TierSilver))
    assert.EqualValues(t, 10, tierReward(TierGold))
    assert.EqualValues(t, 20, tierReward(TierPlatinum))
    assert.EqualValues(t, 50, tierReward(TierDiamond))
}

func TestLegacyAchievementCodeMapping(t *testing.T) {
    code, ok := mapLegacyAchievementCode("first-ac")
    require.True(t, ok); assert.Equal(t, "solve.first", code)
    code, ok = mapLegacyAchievementCode("first-contest")
    require.True(t, ok); assert.Equal(t, "contest.first", code)
    _, ok = mapLegacyAchievementCode("m3c-ac2-391196")
    assert.False(t, ok)
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/gamification -run 'TestAchievementCatalogShape|TestLegacyAchievementCodeMapping' -count=1`
Expected: FAIL，类型/目录未定义。

- [ ] **Step 3: 实现目录与 200 项定义**

- 按设计文档 7.1–7.10 逐行写入 200 个 `AchievementDefinition`，保持 ID/code/名称/条件/等级完全一致。
- `SortOrder` 使用 ID。
- `Metric` 常量覆盖设计文档第 6 节所有指标；`Description()` 返回 `指标标签 + 比较符 + 阈值`，例如「累计 AC 题数 ≥ 10」。
- 分类图标使用设计文档 5.2 的 PrimeIcon。
- `mapLegacyAchievementCode` 只映射 `first-ac`/`first-contest`。

- [ ] **Step 4: 运行测试确认通过**

Run: `cd apps/server && go test ./internal/gamification -run 'TestAchievementCatalogShape|TestLegacyAchievementCodeMapping' -count=1`
Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/server/internal/gamification/achievement_catalog.go apps/server/internal/gamification/achievement_catalog_test.go
git commit -m "feat(gamification): add system achievement catalog"
```

---

### Task 2: 用户统计快照（账号、提交、题目、语言、评测）

**Files:**
- Create: `apps/server/internal/gamification/achievement_stats.go`
- Test: `apps/server/internal/gamification/achievement_stats_test.go`

**Interfaces:**
- Consumes: Task 1 的 `Metric` 常量。
- Produces:
  ```go
  type UserStats struct {
      LoginDays int64
      AccountAgeDays int64
      MaxLoginStreak int64
      HasAvatar, HasBio, EmailVerified bool
      NightSubmissions, EarlySubmissions, WeekendSubmissions int64
      ActivityPoints int64

      SubmissionsTotal int64
      StatusCounts map[string]int64
      MaxAttemptsBeforeAC int64
      MaxSubmissionsDay, MaxACDay int64

      AcceptedProblems, AcceptedPublicProblems, ActiveSolveDays int64
      SolvedDifficulty map[string]int64
      MaxSolvedDifficulty int64
      SolvedType map[string]int64
      DistinctSolvedTags int64

      AcceptedLanguages int64
      LanguageAccepted map[string]int64
      MinACCodeLength, MaxCodeLength int64
      FastestACms, SlowestACms, MaxACMemoryKB int64
      // 其余字段在 Task 3 补齐
  }
  func (s *Service) buildUserStats(ctx context.Context, userID int64) (*UserStats, error)
  func (s *UserStats) Value(m Metric, param string) (int64, bool)
  ```

- [ ] **Step 1: 写核心指标失败测试**

使用 `testutil.PG(t)` 创建用户、题目、提交、登录日、活动日志。测试：

- 账号：`created_at = now-10d` → `AccountAgeDays=10`；连续登录 3 天 → `MaxLoginStreak=3`；头像/简介/邮箱 → 1。
- 时段：本地 02:00、06:00、周六各 1 次提交 → 夜间/清晨/周末 =1。
- 提交：2 次 AC、1 WA、1 TLE、1 Agent AC；`SubmissionsTotal=4`、状态计数不含 Agent。
- 语言：cpp/c/python3 各 AC 不同题 → `AcceptedLanguages=3`、`LanguageAccepted["cpp"]=...`。
- 代码/速度/内存：`MinACCodeLength` 取最小非零、`FastestACms` 最小、`SlowestACms` 最大、`MaxACMemoryKB` 最大。
- 题目：不同难度 10/30/50/90 各 1、公开/隐藏、标签不同 → 难度 bucket、`MaxSolvedDifficulty=90`、`DistinctSolvedTags`。
- 单日：同日 5 次提交、3 题 AC → `MaxSubmissionsDay=5`、`MaxACDay=3`。
- 单题重试：同一题 3 次失败后 AC → `MaxAttemptsBeforeAC=3`。
- 无 AC 用户：`Value(MetricMinACCodeLength,"")` 返回 `ok=false`；`Value(MetricSubmissionsTotal,"")` 返回 `(0,true)`。

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/gamification -run 'TestBuildUserStatsCore|TestBuildUserStatsNoData' -count=1`
Expected: FAIL，`UserStats`/`buildUserStats` 未定义。

- [ ] **Step 3: 实现核心统计查询与 Value**

- 使用约 5 条聚合查询：账号/登录/活动、提交聚合、题目聚合、语言/代码/速度、单日/重试。
- 所有提交查询加 `agent_id IS NULL`。
- `Value` 只映射本任务指标；未知指标返回 `false`。
- `MinACCodeLength`、`FastestACms` 等无数据时保留 0 并返回 `ok=false`；`Max...` 无数据返回 `(0,true)`。

- [ ] **Step 4: 运行测试确认通过**

Run: `cd apps/server && go test ./internal/gamification -run 'TestBuildUserStatsCore|TestBuildUserStatsNoData' -count=1`
Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/server/internal/gamification/achievement_stats.go apps/server/internal/gamification/achievement_stats_test.go
git commit -m "feat(gamification): build core achievement stats"
```

---

### Task 3: 用户统计快照（比赛、Rating、作者、社区、学习、证书、Agent、经济、陪伴）

**Files:**
- Modify: `apps/server/internal/gamification/achievement_stats.go`
- Modify: `apps/server/internal/gamification/achievement_stats_test.go`

**Interfaces:**
- Consumes: Task 2 的 `UserStats`、`buildUserStats`、`Value`。
- Produces: 设计文档第 6 节剩余全部指标与 `Value` 分支。

- [ ] **Step 1: 写剩余指标失败测试**

在同一测试环境补齐：

- 比赛：报名 3 场（2 ICPC、1 OI）、已结束 2 场；Rated 历史 rank 1/3/8 → `ContestBestRank=1`、`ContestRank1Count=1`、`ContestRank3Count=2`、`ContestFinished=2`。
- 比赛题目：单场 5 题 AC → `ContestMaxAC=5`；OI 提交 `0<score<满分` → `OIPartialScoreCount=1`；满分提交 → `ContestFullScoreCount=1`。
- Rating：当前 1800、峰值 1900、单场最大 +80、Rated 5 场 → 对应字段。
- 作者：创建 2 题（1 公开）、单题 10 次人类提交/5 个去重通过；创建 1 场比赛 12 人报名 → 对应字段。
- 社区：3 篇题解、收到 12 赞、10 粉丝、写 4 条评价 → 对应字段。
- 学习：2 条路线有真实进度、完成 5 个节点、1 条路线全节点完成、1 条官方路线完成、购买 1、推荐 2 → 对应字段；仅有 locked 行的路线不计入 `LearningStarted`。
- 证书：2 张通过、2 种类型。
- Agent：存在 Agent、passed=12、attempted=20、rating=1700。
- 经济/陪伴：earn=120、spend=50、余额 200、徽章 3、已购称号 1、装备 1、任务完成 2、羁绊 600。
- Agent 排除：插入 Agent 的 AC/代码长度/速度/内存，断言不影响人类语言/代码/速度/内存/提交/比赛字段。

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/gamification -run 'TestBuildUserStatsActivity|TestBuildUserStatsAgentExclusion' -count=1`
Expected: FAIL，剩余字段/Value 分支缺失。

- [ ] **Step 3: 实现剩余查询与 Value**

- 按设计文档第 6 节来源表实现约 7 条聚合查询：比赛、Rating、作者、社区、学习、证书/Agent、经济/陪伴。
- `LearningStarted` 使用 `solved_count>0 OR status='completed'` 的路线。
- `LearningPathsCompleted` / `LearningOfficialCompleted` 使用“至少一个节点且全部 completed”。
- `ProblemMaxSolvers` 使用 `COUNT(DISTINCT user_id)` 的 AC 人类提交。
- `LanguageAccepted` 使用去重题目数。
- 所有人类指标过滤 Agent。
- 为 `Value` 补齐所有指标；`lte` 无数据返回 `false`。

- [ ] **Step 4: 运行测试确认通过**

Run: `cd apps/server && go test ./internal/gamification -run 'TestBuildUserStats' -count=1`
Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/server/internal/gamification/achievement_stats.go apps/server/internal/gamification/achievement_stats_test.go
git commit -m "feat(gamification): build full achievement stats"
```

---

### Task 4: 成就领域重写、迁移与评估器

**Files:**
- Create: `apps/server/migrations/0007_system_achievements.up.sql`
- Create: `apps/server/migrations/0007_system_achievements.down.sql`
- Create: `apps/server/internal/gamification/achievement_backfill_state.go`（模型，Task 5 使用）
- Modify: `apps/server/internal/gamification/model.go`
- Rewrite: `apps/server/internal/gamification/achievement.go`
- Rewrite: `apps/server/internal/gamification/achievement_repository.go`
- Modify: `apps/server/internal/gamification/dto.go`
- Modify: `apps/server/internal/db/db.go`（AutoMigrate 移除 `Achievement`）
- Delete: `apps/server/internal/gamification/condition.go`
- Delete: `apps/server/internal/gamification/condition_test.go`
- Modify: `apps/server/internal/gamification/validate.go`
- Modify: `apps/server/internal/gamification/title_repository.go`
- Modify: `apps/server/internal/gamification/*_test.go`（移除旧后台成就测试）
- Test: `apps/server/internal/gamification/achievement_eval_test.go`
- Test: `apps/server/internal/gamification/achievement_migration_test.go`

**Interfaces:**
- Consumes: Task 1 目录、Task 2/3 `UserStats`、Task 1 `mapLegacyAchievementCode`。
- Produces:
  ```go
  type UserAchievement struct {
      ID int64
      UserID int64
      AchievementCode string
      UnlockedAt time.Time
  }
  type AchievementBackfillState struct { ID int16; LastUserID int64; CompletedAt *time.Time; UpdatedAt time.Time }
  func (s *Service) evaluateAchievements(ctx context.Context, userID int64) (*UserStats, error)
  func (s *Service) EvaluateUser(ctx context.Context, userID int64) error
  func (r *Repository) UnlockedAchievementCodes(ctx context.Context, userID int64) (map[string]time.Time, error)
  func (r *Repository) GrantAchievement(ctx context.Context, userID int64, def AchievementDefinition) (bool, error)
  func (r *Repository) UserHasAchievementCode(ctx context.Context, userID int64, code string) (bool, error)
  type AchievementProgress struct { Label string; Compare Compare; Current *int64; Target int64; Done bool; Available bool }
  type AchievementItem struct { ID int64; Code, Name, Description string; Category AchievementCategory; CategoryName, Tier, TierName, Icon string; RewardCoins int64; SortOrder int; Unlocked bool; UnlockedAt *time.Time; Progress AchievementProgress }
  ```
- `GrantAchievement` 金币流水：`reason='achievement'`, `ref_type='achievement_code'`, `ref_id=def.ID`。

- [ ] **Step 1: 写迁移映射与评估失败测试**

`achievement_migration_test.go`（纯函数层面）：

```go
func TestLegacyUnlockMapping(t *testing.T) {
    assert.Equal(t, "solve.first", mustMap("first-ac"))
    assert.Equal(t, "contest.first", mustMap("first-contest"))
    _, ok := mapLegacyAchievementCode("m3c-ac2-391196")
    assert.False(t, ok)
}
```

`achievement_eval_test.go`：

```go
func TestEvaluateAchievementsUnlocksAndRewardsOnce(t *testing.T) {
    // 用户 1 道 AC -> 解锁 solve.first，金币 +2；再次 EvaluateUser 不重复加币。
}
func TestEvaluateAchievementsNoDataDoesNotUnlockLTE(t *testing.T) {
    // 无 Rated 比赛、无 AC -> contest.top10/contest.top3/code.short100 均不解锁。
}
func TestEvaluateAchievementsFixpointCoinFeedback(t *testing.T) {
    // 用户已有 99 枚非成就金币；解锁多个成就后，下一轮应解锁 coin.earn100，再下一轮可继续。
}
func TestGrantAchievementConcurrentIdempotent(t *testing.T) {
    // 10 goroutine 同时 Grant 同一 code -> 1 条解锁、1 条金币流水。
}
func TestTitleAchievementCodeStillWorks(t *testing.T) {
    // 称号解锁条件 achievementCode='solve.first'，AC 1 题后 EvaluateUser -> 称号解锁。
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/gamification -run 'TestLegacyUnlockMapping|TestEvaluateAchievements|TestGrantAchievementConcurrentIdempotent|TestTitleAchievementCodeStillWorks' -count=1`
Expected: FAIL，旧模型仍以 ID 关联。

- [ ] **Step 3: 写迁移并改造模型/仓储**

迁移 0007 按设计文档 8.1/8.2：

- 添加 `achievement_code`，映射 `first-ac`/`first-contest`，删除未映射解锁。
- 删除旧唯一索引与 `achievement_id`，新建 `(user_id, achievement_code)` 唯一索引。
- `DROP TABLE achievements`。
- 创建 `achievement_backfill_state`。
- 添加 `idx_submissions_user_status(user_id,status)`。
- 更新 `titles.unlock_condition_json` 中旧 code 引用。
- down 恢复表结构（数据不回填）。

模型/仓储：

- `UserAchievement` 改为 code 字段；删除 `Achievement` 模型；从 `db.go` AutoMigrate 列表移除它。
- `GrantAchievement` 事务写 code 解锁、金币流水（`ref_type='achievement_code'`）、余额。
- `UserHasAchievementCode` 直接查 `user_achievements.achievement_code`。
- 删除旧 `ListAchievements(includeInactive)`、`FindAchievement`、`CreateAchievement`、`UpdateAchievement`、`DeactivateAchievement` 等。

- [ ] **Step 4: 实现评估器与 DTO**

- `evaluateAchievements` 最多 5 轮；每轮 `buildUserStats`、`UnlockedAchievementCodes`、遍历 200 项目录、`GrantAchievement`。
- `AchievementDefinition.Matches(stats)` 使用 `stats.Value`，`lte` 要求 `ok=true`。
- `evaluateUser` 先 `EvaluateTasks`，再 `evaluateAchievements`，最后 `EvaluateTitles`。
- `ListAchievements`/`myAchievements` 使用 `evaluateUser` 返回的 stats 生成 200 项与进度。
- 游客返回 200 项、`Unlocked=false`、`Progress.Available=false`。
- 删除 `CanManageAchievements` 字段的成就用法（字段本身可留到 Task 6 删除）。
- 删除旧 `Condition*`、`AchievementInput`、`AchievementItemFromModel` 与旧测试辅助函数。
- 更新 `badge_test.go`、`events_test.go`、`title_test.go` 中依赖后台创建成就的测试：改用目录 code（如 `solve.first`）或删除只适用于旧后台奖励的测试。

- [ ] **Step 5: 运行测试确认通过**

Run: `cd apps/server && go test ./internal/gamification -count=1`
Expected: PASS（含迁移映射、评估、并发、称号、任务、徽章测试）。

- [ ] **Step 6: 迁移手工冒烟**

Run:
```bash
cd apps/server
go test ./internal/db -run TestMigrate -count=1
```
并在本地旧库副本上执行 0007，确认：
- `first-ac`/`first-contest` 解锁保留；
- `m3c-ac2-*` 解锁删除；
- 金币流水不变；
- `achievements` 表不存在；
- 回填状态行存在。

- [ ] **Step 7: 提交**

```bash
git add apps/server/migrations/0007_system_achievements.* apps/server/internal/gamification
git commit -m "feat(gamification): replace achievements with system catalog"
```

---

### Task 5: 历史回填任务

**Files:**
- Create: `apps/server/internal/gamification/achievement_backfill.go`
- Test: `apps/server/internal/gamification/achievement_backfill_test.go`
- Modify: `apps/server/cmd/server/main.go`

**Interfaces:**
- Consumes: Task 4 `evaluateAchievements`、`AchievementBackfillState`。
- Produces:
  ```go
  const achievementBackfillBatchSize = 100
  func (s *Service) RunAchievementBackfill(ctx context.Context)
  func (s *Service) backfillBatch(ctx context.Context, lastUserID int64) (nextUserID int64, done bool, err error)
  ```

- [ ] **Step 1: 写失败测试**

- 创建 3 个用户，其中一个有历史 AC；运行 `backfillBatch` 两批，断言解锁与金币。
- 第一次完成后 `CompletedAt` 非空；再次运行不再发币。
- 模拟中途失败：第一批成功更新 `LastUserID`，第二批失败；下一次从第二批继续。
- 创建活跃任务和称号；回填后断言 `user_task_records` 与 `user_titles` 没有新增（只评估成就）。
- 并发调用两次 `RunAchievementBackfill`，advisory lock 使只有一个执行。

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/gamification -run 'TestAchievementBackfill' -count=1`
Expected: FAIL，方法未定义。

- [ ] **Step 3: 实现回填**

- `RunAchievementBackfill` 获取 `pg_try_advisory_lock`；读取 state；循环 `backfillBatch`。
- `backfillBatch` 查询 `users.id > lastUserID ORDER BY id LIMIT 100`，逐个 `evaluateAchievements`；仅整批成功后更新 `last_user_id`。
- 全部完成写 `completed_at`；错误记录日志并保留断点。
- `main.go` 在 `workCtx` 创建后：`go gameSvc.RunAchievementBackfill(workCtx)`。

- [ ] **Step 4: 运行测试确认通过**

Run: `cd apps/server && go test ./internal/gamification -run 'TestAchievementBackfill' -count=1`
Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/server/internal/gamification/achievement_backfill.go apps/server/internal/gamification/achievement_backfill_test.go apps/server/cmd/server/main.go
git commit -m "feat(gamification): backfill system achievements"
```

---

### Task 6: API 收口、权限移除与 OpenAPI

**Files:**
- Modify: `apps/server/internal/gamificationapi/handler.go`
- Modify: `apps/server/internal/gamificationapi/handler_test.go`
- Modify: `apps/server/internal/gamification/dto.go`（删除 `CanManageAchievements` 与旧输入）
- Modify: `apps/server/internal/rbac/catalog.go`
- Modify: `apps/server/internal/rbac/seed.go`
- Modify: `apps/server/internal/rbac/seed_test.go`
- Modify: `apps/server/internal/rbac/catalog_test.go`（如存在）
- Modify: `apps/server/migrations/0007_system_achievements.up.sql`（删除权限授权/权限行）
- Modify: `packages/api/openapi.yaml`
- Generated: `apps/web/src/api/schema.d.ts`（Task 7 生成）

**Interfaces:**
- Consumes: Task 4 `AchievementItem`、`ListAchievements(ctx, viewer)`。
- Produces:
  - `GET /api/achievements`（无 `includeInactive`）
  - `GET /api/users/me/achievements`
  - 删除 `/api/achievements` POST/PUT/DELETE
  - 删除权限码 `gamification.achievement.manage`

- [ ] **Step 1: 写失败测试**

- `handler_test.go`：GET `/api/achievements` 返回 200 项；游客按 200 项返回；`includeInactive=true` 被忽略；POST/PUT/DELETE 返回 404。
- `rbac/seed_test.go`：权限目录不再包含 `gamification.achievement.manage`；已有角色授权被 V6 清理。
- OpenAPI 生成检查：`corepack pnpm gen:api` 后 schema 无旧 `AchievementInput`/POST/PUT/DELETE 路径。

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/gamificationapi ./internal/rbac -run 'TestAchievements|TestSeed' -count=1`
Expected: FAIL，旧路由/权限仍存在。

- [ ] **Step 3: 实现 API/权限收口**

- `gamificationapi`：删除 create/update/delete handler、路由、审计 target；`listAchievements` 不读 `includeInactive`；`viewer` 删除 `CanManageAchievements` 赋值。
- `dto.go`：删除 `AchievementInput`、`AchievementCondition*`；`Viewer` 删除 `CanManageAchievements`。
- 更新 `gamification/*_test.go` 中 `adminViewer` 等仍设置 `CanManageAchievements` 的测试辅助。
- RBAC：删除权限码；`SeedVersion=6`；`migrateSeedV6` 删除 `role_permissions` 与 `permissions` 中的该权限。
- 迁移 0007 同步删除权限。
- OpenAPI：删除管理路径与输入 schema；重塑 `AchievementItem`、`AchievementProgress`；更新 `/achievements` 描述。

- [ ] **Step 4: 运行测试与生成**

Run: `cd apps/server && go test ./internal/gamificationapi ./internal/rbac -count=1`
Expected: PASS。

Run: `corepack pnpm gen:api`
Expected: `schema.d.ts` 包含新 `AchievementItem`，不含旧管理 schema。

- [ ] **Step 5: 提交**

```bash
git add apps/server/internal/gamificationapi apps/server/internal/gamification/dto.go apps/server/internal/rbac apps/server/migrations/0007_system_achievements.* packages/api/openapi.yaml apps/web/src/api/schema.d.ts
git commit -m "feat(api): lock down system achievements"
```

---

### Task 7: 前台成就墙与后台编辑移除

**Files:**
- Modify: `apps/web/src/api/gamification.ts`
- Modify: `apps/web/src/api/types.ts`
- Modify: `apps/web/src/views/AchievementsView.vue`
- Modify: `apps/web/src/views/AchievementsView.spec.ts`
- Modify: `apps/web/src/utils/gamification.ts`
- Modify: `apps/web/src/utils/gamification.spec.ts`
- Modify: `apps/web/src/views/GamificationAdminView.vue`
- Modify: `apps/web/src/views/GamificationAdminView.spec.ts`
- Modify: `apps/web/src/views/AdminDashboardView.spec.ts`（如依赖旧权限列表）
- Modify: `apps/web/src/permissions.ts`
- Modify: `apps/web/src/permissions.spec.ts`
- Delete: `apps/web/src/components/admin/AchievementAdminPanel.vue`
- Delete: `apps/web/src/components/admin/AchievementAdminPanel.spec.ts`

**Interfaces:**
- Consumes: Task 6 generated `AchievementItem` / `AchievementProgress`。
- Produces:
  - 200 项成就墙（分类/等级/搜索/解锁筛选、`available=false`、`lte` 反向进度）
  - 后台 Gamification 只剩任务/徽章/称号三个 Tab
  - 无 `gamification.achievement.manage` 前端引用

- [ ] **Step 1: 写失败测试**

- `AchievementsView.spec.ts`：mock 200 项；渲染 200 卡片；分类筛选显示 20；搜索名称；已解锁筛选；`lte` 指标显示 `≤ target` 且反向百分比；`available=false` 显示「暂无数据」。
- `GamificationAdminView.spec.ts`：只存在任务/徽章/称号 Tab，不存在「成就」。
- `permissions.spec.ts`：不再包含 `gamification.achievement.manage`。
- `api/gamification`：`listAchievements` 不再发送 `includeInactive`。

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web exec vitest run src/views/AchievementsView.spec.ts src/views/GamificationAdminView.spec.ts src/permissions.spec.ts`
Expected: FAIL，旧类型/Tab 仍存在。

- [ ] **Step 3: 实现前台成就墙**

- `AchievementItem` 使用 code/category/categoryName/tier/tierName/icon/rewardCoins/progress。
- 筛选：全部/已解锁/未解锁 + 分类下拉 + 名称搜索。
- 卡片：分类图标、等级 Tag、奖励金币、单进度条；`lte` 反向；`available=false` 空进度 + 暂无数据。
- 移除 `Avatar`/`badgeImageSrc`/图标失败逻辑；使用 `<i :class="item.icon">`。
- 保留登录 CTA、错误态、空态、刷新行为。

- [ ] **Step 4: 移除后台编辑**

- 删除 `AchievementAdminPanel.vue/spec`。
- `GamificationAdminView` 删除成就 Tab、导入、权限项。
- `permissions.ts` 删除 `PERM.gamification.achievement.manage`，`GAMIFICATION_MANAGE_PERMISSIONS` 移除。
- `api/gamification.ts` 删除 create/update/delete 成就。
- `utils/gamification.ts` 删除 `achievementConditionLabel` 与旧类型依赖。
- `api/types.ts` 删除旧 `AchievementInput`/`AchievementConditionType`。

- [ ] **Step 5: 运行测试确认通过**

Run: `corepack pnpm --filter web exec vitest run src/views/AchievementsView.spec.ts src/views/GamificationAdminView.spec.ts src/permissions.spec.ts src/components/admin`
Expected: PASS。

Run: `corepack pnpm --filter web build`
Expected: 构建通过。

- [ ] **Step 6: 提交**

```bash
git add apps/web/src/api apps/web/src/views/AchievementsView.vue apps/web/src/views/AchievementsView.spec.ts apps/web/src/views/GamificationAdminView.vue apps/web/src/views/GamificationAdminView.spec.ts apps/web/src/permissions.ts apps/web/src/permissions.spec.ts apps/web/src/utils/gamification.ts apps/web/src/utils/gamification.spec.ts
git rm apps/web/src/components/admin/AchievementAdminPanel.vue apps/web/src/components/admin/AchievementAdminPanel.spec.ts
git commit -m "feat(web): replace achievement wall and remove admin editing"
```

---

### Task 8: 文档、全量验证与交付

**Files:**
- Modify: `docs/开发日志.md`
- Modify: `docs/任务清单.md`
- Modify: `DEVELOPMENT.md`
- Modify: `docs/superpowers/specs/2026-11-29-system-achievements-design.md`（状态已批准，验收后改已实现）
- Maybe Modify: `docs/运行手册.md`（如存在迁移/回填说明章节）

- [ ] **Step 1: 全量测试与构建**

Run: `cd apps/server && go test ./... -count=1`
Expected: PASS。

Run: `corepack pnpm --filter web exec vitest run`
Expected: PASS。

Run: `corepack pnpm --filter web lint`
Expected: PASS。

Run: `corepack pnpm --filter web build`
Expected: PASS。

Run: `corepack pnpm gen:api && git diff --exit-code apps/web/src/api/schema.d.ts`
Expected: 无差异。

- [ ] **Step 2: 本地迁移/回填冒烟**

在本地旧库副本（不要直接破坏主库）执行：

- 应用 0007；
- 确认旧 `first-ac`/`first-contest` 解锁保留，`m3c-*` 删除；
- 启动后端，确认回填任务完成；
- 查询 `user_achievements` / `coin_transactions`：无重复 code、无重复金币；
- 前台 `/achievements` 返回 200 项；
- 管理员访问旧成就写接口返回 404，后台无成就 Tab。

- [ ] **Step 3: 文档同步**

- `docs/开发日志.md` 记录 200 项目录、代码目录/统计快照、迁移、回填、金币口径、后台移除、测试结果。
- `docs/任务清单.md` 新增「系统内置 200 项成就」章节并标记完成。
- `DEVELOPMENT.md` 更新成就 API、权限、金币流水 `ref_type`、移除管理接口。
- 设计文档状态改为「已实现」。

- [ ] **Step 4: 提交文档**

```bash
git add docs/开发日志.md docs/任务清单.md DEVELOPMENT.md docs/superpowers/specs/2026-11-29-system-achievements-design.md
git commit -m "docs: record system achievements"
```

- [ ] **Step 5: 合并、推送与 CI**

- 调用 `superpowers:finishing-a-development-branch`；本地合并到 `main`。
- 推送 `main`，观察 GitHub Actions，确保 backend/judge/web 通过。
- 重建本地栈并验证 `/health`、`/api/achievements`、成就墙。

---

## Self-Review 记录

- **Spec coverage:** 目录 → Task 1；统计 → Task 2/3；迁移/评估 → Task 4；回填 → Task 5；API/权限 → Task 6；前台/后台 → Task 7；文档/交付 → Task 8。
- **Placeholder scan:** 无 TBD；200 项目录、指标、迁移、权限、文案、测试断言均已指定或指向设计文档。
- **Type consistency:** `AchievementDefinition`、`UserStats.Value`、`AchievementProgress`、`AchievementItem` 在后续任务一致；旧 `Condition*`/`AchievementInput` 明确删除。
- **Review Focus:** 五个高风险输入分别在 Task 3/4/5 有测试。
