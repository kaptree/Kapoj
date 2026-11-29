# 系统内置 200 项成就设计

日期：2026-11-29
状态：已批准（2026-11-29）
关联：用户要求「成就不应由后台配置，而是系统根据 ACM/OI/kapOJ 特性内置 200 项，完成后奖励金币；后台不可编辑」。

## 1. 目标

1. 用代码内置、版本化的 200 项成就取代现有后台可配置成就。
2. 成就覆盖 ACM、OI 与 kapOJ 的刷题、评测、比赛、Rating、出题、社区、学习、证书、Agent、金币与陪伴特性。
3. 每项成就为单指标阈值条件，便于展示统一进度条与批量评估。
4. 解锁时自动发放固定金币奖励，幂等且不重复发放。
5. 删除后台成就编辑 API、权限、Tab 与组件；后台不再存在成就管理入口。
6. 对历史数据补算并补发金币；保留「首次 AC」「初次参赛」的等价解锁，不重复发奖。

## 2. 非目标

- 不做赛季限定、限时活动、服务器首杀等不可复现成就。
- 不做成就徽章图片；使用分类 PrimeIcon + 等级颜色。
- 不做后台只读成就目录；后台成就入口完全移除。
- 不做成就进度实时推送；仍由事件与页面加载触发补算。
- 不改变任务、徽章、称号的后台配置能力。
- 不追溯调整已经发放的旧成就金币。

## 3. 现状

- `achievements` 表保存后台配置的定义，线上 6 条；`user_achievements` 以 `achievement_id` 关联，线上 11 条解锁。
- 条件只支持 `ac_count`、`contest_count`、`login_streak`、`created_contest` 与 `all_of`。
- `EvaluateUser` 逐个成就调用 `EvaluateCondition`，每个条件单独查库；200 项会形成明显的 N+1 查询。
- 后台 `AchievementAdminPanel`、`/api/achievements` 写接口与 `gamification.achievement.manage` 权限共同构成编辑能力。
- 现有旧成就中：`first-ac`、`first-contest` 有意义；4 条 `m3c-ac2-*` 是验收测试数据。

## 4. 方案选择

### A. 代码目录 + 一次性统计快照（采用）

- 200 个 `AchievementDefinition` 固化在 Go 代码中，代码即唯一事实来源。
- 每次评估先构建一个 `UserStats` 快照（约 10–15 条聚合查询），再遍历 200 个单指标阈值。
- 解锁记录按 `achievement_code` 存储；金币流水使用 `ref_type='achievement_code'` + 稳定数字 ID。
- 后台编辑 API、权限、Tab 全部删除。
- 优点：定义不可编辑、评估代价与成就数量解耦、迁移边界清晰。
- 缺点：新增/调整成就需发版。

### B. 数据库种子目录

保留 `achievements` 表，启动时把代码目录同步为 200 行，再锁定写接口。

- 优点：少改 `user_achievements` 关联。
- 缺点：代码与数据库两份定义，启动同步、旧 ID 映射和一致性复杂；不采用。

### C. 事件计数器表

为每个指标维护增量计数器，事件发生时更新。

- 优点：评估最快。
- 缺点：历史回填、并发一致性与遗漏风险最大；200 项指标维护成本过高；不采用。

## 5. 领域模型

### 5.1 成就定义

```go
type AchievementCategory string // start, solve, difficulty, language, judge, contest, rating, author, learning, extra
type AchievementTier string     // bronze, silver, gold, platinum, diamond
type Metric string               // 见第 6 节
type Compare string              // gte（默认）, lte

type AchievementDefinition struct {
    ID          int64               // 1–200，稳定，用于金币幂等
    Code        string              // 稳定唯一，如 solve.10
    Name        string
    Category    AchievementCategory
    Tier        AchievementTier
    Icon        string              // PrimeIcon 类名
    Metric      Metric
    Param       string              // 可选参数，如 cpp、icpc、1-20
    Compare     Compare
    Threshold   int64
    SortOrder   int
}
```

- 所有成就都是「单指标 + 阈值」，不再支持 `all_of`。
- `Description` 由指标标签、比较符与阈值自动生成，例如「累计 AC 题数 ≥ 10」。
- 奖励由等级固定：铜 2、银 5、金 10、铂 20、钻 50 金币。
- 200 项全部常驻、无上下线状态。

### 5.2 分类与图标

| 分类 | 名称 | 图标 |
|---|---|---|
| `start` | 启程与习惯 | `pi pi-flag` |
| `solve` | 刷题里程碑 | `pi pi-check-circle` |
| `difficulty` | 难度与题型 | `pi pi-chart-line` |
| `language` | 语言与代码 | `pi pi-code` |
| `judge` | 提交与评测 | `pi pi-bolt` |
| `contest` | 比赛与排名 | `pi pi-trophy` |
| `rating` | Rating 与赛季 | `pi pi-star` |
| `author` | 出题与社区 | `pi pi-pencil` |
| `learning` | 学习与证书 | `pi pi-book` |
| `extra` | Agent、金币与陪伴 | `pi pi-microchip-ai` |

每个分类恰好 20 项，共 200 项。

### 5.3 解锁记录

新表语义（复用 `user_achievements` 并改造）：

```sql
user_achievements (
  id bigint primary key,
  user_id bigint not null,
  achievement_code varchar(64) not null,
  unlocked_at timestamptz not null,
  unique (user_id, achievement_code)
)
```

- 旧记录迁移：`first-ac` → `solve.first`，`first-contest` → `contest.first`。
- 若 `titles.unlock_condition_type='achievement'` 的 JSON 引用了旧 code，也同步替换为上述新 code。
- 其他旧 code（含 4 条 `m3c-ac2-*`）的解锁记录删除；已发金币保留。
- 新成就金币流水：`reason='achievement'`、`ref_type='achievement_code'`、`ref_id=definition.ID`。
  - 与旧流水的 `ref_type='achievement'` 区分，避免旧 ID 1/2 与新 ID 碰撞导致漏发。
- `GrantAchievement` 在同一事务内写解锁记录、金币流水并更新余额；唯一约束保证并发幂等。

## 6. 指标字典

`UserStats` 一次构建，所有指标只读该快照。

| 指标 | 参数 | 口径 / 来源 |
|---|---|---|
| `login_days` | — | `user_login_days` 去重日期数 |
| `account_age_days` | — | 当前时间 − `users.created_at` |
| `max_login_streak` | — | 登录日期排序后的最长连续天数 |
| `has_avatar` | — | `avatar_url` 或 `avatar_key` 非空 → 1 |
| `has_bio` | — | `bio` 非空 → 1 |
| `email_verified` | — | `email_verified_at` 非空 → 1 |
| `night_submissions` | — | 本地时间 00:00–04:59 的提交数 |
| `early_submissions` | — | 本地时间 05:00–07:59 的提交数 |
| `weekend_submissions` | — | 周六/周日提交数 |
| `activity_points` | — | `activity_logs.points` 求和 |
| `accepted_problems` | — | 去重 AC 题数，排除 Agent 提交 |
| `accepted_public_problems` | — | 去重 AC 的公开题数 |
| `active_solve_days` | — | 有 AC 的本地日期数 |
| `solved_difficulty` | `1-20`…`81-100` | 对应难度区间去重 AC 题数 |
| `max_solved_difficulty` | — | AC 题目最高难度 |
| `solved_type` | `special`/`interactive`/`objective` | 对应题型去重 AC 题数 |
| `distinct_solved_tags` | — | 已 AC 题目覆盖的不同标签数 |
| `accepted_languages` | — | 有 AC 的不同代码语言数（`cpp`/`c`/`java`/`python3`/`go`，不含客观题 `answer`） |
| `language_accepted` | `cpp`/`c`/`java`/`python3`/`go` | 对应语言去重 AC 题数（同一题重复 AC 只算一次） |
| `min_ac_code_length` | — | AC 提交的最短代码字节数（>0） |
| `max_code_length` | — | 所有人类提交的最大代码字节数，排除 Agent |
| `fastest_ac_ms` | — | AC 提交最小用时（>0） |
| `slowest_ac_ms` | — | AC 提交最大用时 |
| `max_ac_memory_kb` | — | AC 提交最大内存 |
| `submissions_total` | — | 用户提交总数，排除 Agent |
| `status_count` | `wrong_answer`/`time_limit_exceeded`/`memory_limit_exceeded`/`runtime_error`/`compile_error`/`system_error` | 对应终态提交数 |
| `max_attempts_before_ac` | — | 单题首次 AC 前的非 AC 提交数最大值 |
| `max_submissions_day` | — | 单日提交数最大值 |
| `max_ac_day` | — | 单日去重 AC 题数最大值 |
| `contest_participations` | — | `contest_participants` 数 |
| `contest_finished` | — | 已结束比赛的报名数 |
| `contest_mode_participations` | `icpc`/`oi` | 对应赛制报名数 |
| `contest_best_rank` | — | Rated 比赛历史最佳名次（越小越好） |
| `contest_rank1_count` | — | Rated 比赛第 1 名次数 |
| `contest_rank3_count` | — | Rated 比赛前 3 名次数 |
| `contest_max_ac` | — | 单场去重 AC 题数最大值 |
| `oi_partial_score_count` | — | OI 比赛人类提交中 `0 < score < 该题满分` 的去重题目数 |
| `contest_full_score_count` | — | 比赛人类提交中达到该题满分的去重题目数 |
| `rating_current` | — | `users.rating` |
| `rating_peak` | — | 历史最高 Rating |
| `rating_max_gain` | — | 单场 Rated 最大涨幅 |
| `rated_contests` | — | `rating_history kind='contest'` 数 |
| `problems_created` | — | `problems.created_by` 数 |
| `public_problems_created` | — | 其中公开题数 |
| `problem_max_submissions` | — | 作者题目中最大人类提交数 |
| `problem_max_solvers` | — | 作者题目中最大去重通过人数 |
| `contests_created` | — | `contests.created_by` 数 |
| `contest_max_participants` | — | 作者比赛最大报名数 |
| `solution_posts` | — | 未删除题解数 |
| `solution_likes_received` | — | 自己题解收到的点赞数 |
| `followers` | — | 粉丝数 |
| `evaluations_written` | — | 写出的用户评价数 |
| `learning_started` | — | 至少有一个节点 `solved_count>0` 或 `status='completed'` 的路线数；不把自动生成的 locked 行算作开始 |
| `learning_nodes_completed` | — | `status='completed'` 的节点数 |
| `learning_paths_completed` | — | 全部节点完成的路线数 |
| `learning_official_completed` | — | 全节点完成的官方路线数 |
| `learning_purchased` | — | 付费路线购买数 |
| `learning_recommendations` | — | 用户推荐数 |
| `certificates_approved` | — | 审核通过证书数 |
| `certificate_types` | — | 通过证书的不同类型数 |
| `agent_created` | — | 用户已创建 Agent → 1，否则 0 |
| `agent_passed` | — | 用户 Agent 通过题数 |
| `agent_attempted` | — | Agent 尝试题数 |
| `agent_rating` | — | Agent 当前 Rating |
| `coins_earned` | — | `coin_transactions type='earn' amount>0` 求和，含成就奖励 |
| `coins_spent` | — | `type='spend'` 绝对值求和 |
| `coin_balance` | — | `users.coins` |
| `badges_owned` | — | `user_badges` 数 |
| `titles_owned` | — | 已购买称号数 |
| `titles_equipped` | — | 已装备称号数 |
| `tasks_completed` | — | `user_task_records status='completed'` 数 |
| `companion_bond` | — | `companion_states.bond` |

实现要求：

- `StatsBuilder` 使用约 12 条聚合查询，禁止在 200 个成就循环中查库。
- 所有人类成就指标统一排除 `agent_id IS NOT NULL` 的 Agent 提交；`agent_*` 指标单独从 `agents` / `agent_rating_history` 读取。
- 时间口径使用服务器本地时区；与现有「今日提交」「连续登录」一致。
- `Compare=lte` 用于名次、代码长度、最快用时等“越小越好”的指标；进度计算使用反向百分比。
- `UserStats.Value(metric, param)` 返回 `(value, ok)`；`min_ac_code_length`、`fastest_ac_ms`、`contest_best_rank` 等“无数据”指标返回 `ok=false`，不得用 0 满足 `<=` 条件。

## 7. 200 项成就目录

等级奖励：**铜 2 / 银 5 / 金 10 / 铂 20 / 钻 50** 金币。

### 7.1 启程与习惯（start，1–20）

| ID | Code | 名称 | 条件 | 等级 |
|---:|---|---|---|---|
| 1 | `begin.hello` | 初次见面 | `login_days >= 1` | 铜 |
| 2 | `begin.avatar` | 有头有脸 | `has_avatar >= 1` | 铜 |
| 3 | `begin.bio` | 自我介绍 | `has_bio >= 1` | 铜 |
| 4 | `begin.verified` | 验证通过 | `email_verified >= 1` | 铜 |
| 5 | `begin.week` | 一周新秀 | `account_age_days >= 7` | 铜 |
| 6 | `begin.month` | 满月 | `account_age_days >= 30` | 银 |
| 7 | `begin.season` | 百日筑基 | `account_age_days >= 100` | 金 |
| 8 | `begin.year` | 周年 | `account_age_days >= 365` | 铂 |
| 9 | `begin.login7` | 七日打卡 | `login_days >= 7` | 铜 |
| 10 | `begin.login30` | 月度常客 | `login_days >= 30` | 银 |
| 11 | `begin.login100` | 百日志 | `login_days >= 100` | 金 |
| 12 | `begin.login365` | 年度全勤 | `login_days >= 365` | 钻 |
| 13 | `begin.streak3` | 三连签 | `max_login_streak >= 3` | 铜 |
| 14 | `begin.streak7` | 七日不断 | `max_login_streak >= 7` | 银 |
| 15 | `begin.streak30` | 三十日不息 | `max_login_streak >= 30` | 金 |
| 16 | `begin.streak100` | 百日不辍 | `max_login_streak >= 100` | 钻 |
| 17 | `begin.night` | 夜猫子 | `night_submissions >= 1` | 铜 |
| 18 | `begin.early` | 早起鸟 | `early_submissions >= 1` | 铜 |
| 19 | `begin.weekend` | 周末也不闲 | `weekend_submissions >= 1` | 铜 |
| 20 | `begin.activity100` | 活跃分子 | `activity_points >= 100` | 银 |

### 7.2 刷题里程碑（solve，21–40）

| ID | Code | 名称 | 条件 | 等级 |
|---:|---|---|---|---|
| 21 | `solve.first` | 初次 AC | `accepted_problems >= 1` | 铜 |
| 22 | `solve.5` | 小试牛刀 | `accepted_problems >= 5` | 铜 |
| 23 | `solve.10` | 十题斩 | `accepted_problems >= 10` | 银 |
| 24 | `solve.20` | 二十不惑 | `accepted_problems >= 20` | 银 |
| 25 | `solve.30` | 三十而立 | `accepted_problems >= 30` | 银 |
| 26 | `solve.50` | 五十知天命 | `accepted_problems >= 50` | 金 |
| 27 | `solve.75` | 七十五关 | `accepted_problems >= 75` | 金 |
| 28 | `solve.100` | 百题斩 | `accepted_problems >= 100` | 金 |
| 29 | `solve.150` | 一百五 | `accepted_problems >= 150` | 金 |
| 30 | `solve.200` | 两百题 | `accepted_problems >= 200` | 铂 |
| 31 | `solve.300` | 三百题 | `accepted_problems >= 300` | 铂 |
| 32 | `solve.500` | 五百题 | `accepted_problems >= 500` | 铂 |
| 33 | `solve.750` | 七百五 | `accepted_problems >= 750` | 钻 |
| 34 | `solve.1000` | 千题 | `accepted_problems >= 1000` | 钻 |
| 35 | `solve.1500` | 一千五 | `accepted_problems >= 1500` | 钻 |
| 36 | `solve.2000` | 两千题 | `accepted_problems >= 2000` | 钻 |
| 37 | `solve.public10` | 公开题十连 | `accepted_public_problems >= 10` | 银 |
| 38 | `solve.public50` | 公开题半百 | `accepted_public_problems >= 50` | 金 |
| 39 | `solve.days50` | 五十个 AC 日 | `active_solve_days >= 50` | 金 |
| 40 | `solve.days100` | 百个 AC 日 | `active_solve_days >= 100` | 铂 |

### 7.3 难度与题型（difficulty，41–60）

| ID | Code | 名称 | 条件 | 等级 |
|---:|---|---|---|---|
| 41 | `diff.easy1` | 入门第一题 | `solved_difficulty(1-20) >= 1` | 铜 |
| 42 | `diff.easy5` | 入门五题 | `solved_difficulty(1-20) >= 5` | 铜 |
| 43 | `diff.easy10` | 入门十题 | `solved_difficulty(1-20) >= 10` | 银 |
| 44 | `diff.medium1` | 中等初探 | `solved_difficulty(21-40) >= 1` | 铜 |
| 45 | `diff.medium5` | 中等五题 | `solved_difficulty(21-40) >= 5` | 银 |
| 46 | `diff.medium10` | 中等十题 | `solved_difficulty(21-40) >= 10` | 金 |
| 47 | `diff.hard1` | 困难挑战 | `solved_difficulty(41-60) >= 1` | 银 |
| 48 | `diff.hard5` | 困难五题 | `solved_difficulty(41-60) >= 5` | 金 |
| 49 | `diff.hard10` | 困难十题 | `solved_difficulty(41-60) >= 10` | 铂 |
| 50 | `diff.expert1` | 专家入门 | `solved_difficulty(61-80) >= 1` | 金 |
| 51 | `diff.expert5` | 专家五题 | `solved_difficulty(61-80) >= 5` | 铂 |
| 52 | `diff.expert10` | 专家十题 | `solved_difficulty(61-80) >= 10` | 钻 |
| 53 | `diff.master1` | 大师之路 | `solved_difficulty(81-100) >= 1` | 铂 |
| 54 | `diff.master3` | 大师三题 | `solved_difficulty(81-100) >= 3` | 钻 |
| 55 | `diff.master5` | 大师五题 | `solved_difficulty(81-100) >= 5` | 钻 |
| 56 | `diff.max90` | 九十分难度 | `max_solved_difficulty >= 90` | 钻 |
| 57 | `type.special1` | 特判初体验 | `solved_type(special) >= 1` | 银 |
| 58 | `type.interactive1` | 交互初体验 | `solved_type(interactive) >= 1` | 金 |
| 59 | `type.objective1` | 客观题达人 | `solved_type(objective) >= 1` | 铜 |
| 60 | `tag.distinct10` | 标签收藏家 | `distinct_solved_tags >= 10` | 金 |

### 7.4 语言与代码（language，61–80）

| ID | Code | 名称 | 条件 | 等级 |
|---:|---|---|---|---|
| 61 | `lang.2` | 双语选手 | `accepted_languages >= 2` | 铜 |
| 62 | `lang.3` | 三语选手 | `accepted_languages >= 3` | 银 |
| 63 | `lang.4` | 四语选手 | `accepted_languages >= 4` | 金 |
| 64 | `lang.5` | 全语言制霸 | `accepted_languages >= 5` | 铂 |
| 65 | `lang.cpp1` | C++ 首杀 | `language_accepted(cpp) >= 1` | 铜 |
| 66 | `lang.c1` | C 首杀 | `language_accepted(c) >= 1` | 铜 |
| 67 | `lang.java1` | Java 首杀 | `language_accepted(java) >= 1` | 铜 |
| 68 | `lang.python1` | Python 首杀 | `language_accepted(python3) >= 1` | 铜 |
| 69 | `lang.go1` | Go 首杀 | `language_accepted(go) >= 1` | 铜 |
| 70 | `lang.cpp50` | C++ 五十 | `language_accepted(cpp) >= 50` | 金 |
| 71 | `lang.python20` | Python 二十 | `language_accepted(python3) >= 20` | 银 |
| 72 | `lang.c20` | C 二十 | `language_accepted(c) >= 20` | 银 |
| 73 | `code.short100` | 极简主义 | `min_ac_code_length <= 100` | 金 |
| 74 | `code.short50` | 代码高尔夫 | `min_ac_code_length <= 50` | 钻 |
| 75 | `code.long1000` | 长篇大论 | `max_code_length >= 1000` | 铜 |
| 76 | `code.long5000` | 代码长跑 | `max_code_length >= 5000` | 银 |
| 77 | `speed.fast100` | 闪电战 | `fastest_ac_ms <= 100` | 银 |
| 78 | `speed.fast10` | 毫秒必争 | `fastest_ac_ms <= 10` | 金 |
| 79 | `speed.slow10000` | 慢工出细活 | `slowest_ac_ms >= 10000` | 铜 |
| 80 | `memory.high262144` | 内存大户 | `max_ac_memory_kb >= 262144` | 铜 |

### 7.5 提交与评测（judge，81–100）

| ID | Code | 名称 | 条件 | 等级 |
|---:|---|---|---|---|
| 81 | `judge.first` | 第一次提交 | `submissions_total >= 1` | 铜 |
| 82 | `judge.10` | 十次提交 | `submissions_total >= 10` | 铜 |
| 83 | `judge.50` | 五十次提交 | `submissions_total >= 50` | 银 |
| 84 | `judge.100` | 百次提交 | `submissions_total >= 100` | 银 |
| 85 | `judge.500` | 五百次提交 | `submissions_total >= 500` | 金 |
| 86 | `judge.1000` | 千次提交 | `submissions_total >= 1000` | 铂 |
| 87 | `judge.wa1` | 红字初体验 | `status_count(wrong_answer) >= 1` | 铜 |
| 88 | `judge.wa10` | 红字十连 | `status_count(wrong_answer) >= 10` | 铜 |
| 89 | `judge.wa100` | 百 WA | `status_count(wrong_answer) >= 100` | 金 |
| 90 | `judge.tle1` | 时间超限 | `status_count(time_limit_exceeded) >= 1` | 铜 |
| 91 | `judge.mle1` | 内存超限 | `status_count(memory_limit_exceeded) >= 1` | 铜 |
| 92 | `judge.re1` | 运行时错误 | `status_count(runtime_error) >= 1` | 铜 |
| 93 | `judge.ce1` | 编译错误 | `status_count(compile_error) >= 1` | 铜 |
| 94 | `judge.se1` | 系统错误 | `status_count(system_error) >= 1` | 铜 |
| 95 | `judge.retry10` | 十次磨一剑 | `max_attempts_before_ac >= 10` | 银 |
| 96 | `judge.retry20` | 二十次磨一剑 | `max_attempts_before_ac >= 20` | 金 |
| 97 | `judge.day20` | 单日二十提交 | `max_submissions_day >= 20` | 银 |
| 98 | `judge.day50` | 单日五十提交 | `max_submissions_day >= 50` | 金 |
| 99 | `judge.acday10` | 单日十 AC | `max_ac_day >= 10` | 金 |
| 100 | `judge.acday20` | 单日二十 AC | `max_ac_day >= 20` | 铂 |

### 7.6 比赛与排名（contest，101–120）

| ID | Code | 名称 | 条件 | 等级 |
|---:|---|---|---|---|
| 101 | `contest.first` | 初次参赛 | `contest_participations >= 1` | 铜 |
| 102 | `contest.3` | 三场比赛 | `contest_participations >= 3` | 铜 |
| 103 | `contest.5` | 五场比赛 | `contest_participations >= 5` | 银 |
| 104 | `contest.10` | 十场比赛 | `contest_participations >= 10` | 银 |
| 105 | `contest.20` | 二十场比赛 | `contest_participations >= 20` | 金 |
| 106 | `contest.30` | 三十场比赛 | `contest_participations >= 30` | 金 |
| 107 | `contest.50` | 五十场比赛 | `contest_participations >= 50` | 铂 |
| 108 | `contest.icpc1` | ICPC 初体验 | `contest_mode_participations(icpc) >= 1` | 铜 |
| 109 | `contest.icpc5` | ICPC 五场 | `contest_mode_participations(icpc) >= 5` | 银 |
| 110 | `contest.oi1` | OI 初体验 | `contest_mode_participations(oi) >= 1` | 铜 |
| 111 | `contest.oi5` | OI 五场 | `contest_mode_participations(oi) >= 5` | 银 |
| 112 | `contest.top10` | 前十 | `contest_best_rank <= 10` | 银 |
| 113 | `contest.top3` | 前三 | `contest_best_rank <= 3` | 金 |
| 114 | `contest.champion` | 冠军 | `contest_best_rank <= 1` | 铂 |
| 115 | `contest.top3x3` | 三次前三 | `contest_rank3_count >= 3` | 铂 |
| 116 | `contest.championx3` | 三冠王 | `contest_rank1_count >= 3` | 钻 |
| 117 | `contest.ac5` | 单场五题 | `contest_max_ac >= 5` | 银 |
| 118 | `contest.oi.partial1` | OI 部分分 | `oi_partial_score_count >= 1` | 金 |
| 119 | `contest.full1` | 单题满分 | `contest_full_score_count >= 1` | 银 |
| 120 | `contest.finish10` | 十场完赛 | `contest_finished >= 10` | 金 |

说明：`contest_best_rank`、`contest_rank*` 只统计 Rated 比赛（来自 `rating_history`）；`contest_finished` 统计已结束比赛的报名。

### 7.7 Rating 与赛季（rating，121–140）

| ID | Code | 名称 | 条件 | 等级 |
|---:|---|---|---|---|
| 121 | `rating.1600` | 1600 | `rating_current >= 1600` | 铜 |
| 122 | `rating.1700` | 1700 | `rating_current >= 1700` | 银 |
| 123 | `rating.1800` | 1800 | `rating_current >= 1800` | 银 |
| 124 | `rating.1900` | 1900 | `rating_current >= 1900` | 金 |
| 125 | `rating.2000` | 2000 | `rating_current >= 2000` | 金 |
| 126 | `rating.2100` | 2100 | `rating_current >= 2100` | 铂 |
| 127 | `rating.2200` | 2200 | `rating_current >= 2200` | 铂 |
| 128 | `rating.2300` | 2300 | `rating_current >= 2300` | 铂 |
| 129 | `rating.2400` | 2400 | `rating_current >= 2400` | 钻 |
| 130 | `rating.2500` | 2500 | `rating_current >= 2500` | 钻 |
| 131 | `rating.2600` | 2600 | `rating_current >= 2600` | 钻 |
| 132 | `rating.peak1800` | 曾经 1800 | `rating_peak >= 1800` | 银 |
| 133 | `rating.peak2000` | 峰值 2000 | `rating_peak >= 2000` | 金 |
| 134 | `rating.peak2200` | 峰值 2200 | `rating_peak >= 2200` | 铂 |
| 135 | `rating.peak2400` | 峰值 2400 | `rating_peak >= 2400` | 钻 |
| 136 | `rating.gain50` | 单场 +50 | `rating_max_gain >= 50` | 银 |
| 137 | `rating.gain100` | 单场 +100 | `rating_max_gain >= 100` | 金 |
| 138 | `rating.gain200` | 单场 +200 | `rating_max_gain >= 200` | 铂 |
| 139 | `rated.1` | 首场 Rated | `rated_contests >= 1` | 铜 |
| 140 | `rated.10` | 十场 Rated | `rated_contests >= 10` | 金 |

### 7.8 出题与社区（author，141–160）

| ID | Code | 名称 | 条件 | 等级 |
|---:|---|---|---|---|
| 141 | `author.problem1` | 出题新手 | `problems_created >= 1` | 铜 |
| 142 | `author.problem3` | 出题三连 | `problems_created >= 3` | 银 |
| 143 | `author.problem5` | 出题五题 | `problems_created >= 5` | 金 |
| 144 | `author.problem10` | 出题十题 | `problems_created >= 10` | 铂 |
| 145 | `author.public1` | 公开一题 | `public_problems_created >= 1` | 铜 |
| 146 | `author.public5` | 公开五题 | `public_problems_created >= 5` | 金 |
| 147 | `author.public10` | 公开十题 | `public_problems_created >= 10` | 铂 |
| 148 | `author.subs10` | 题目有人做 | `problem_max_submissions >= 10` | 铜 |
| 149 | `author.subs50` | 单题五十提交 | `problem_max_submissions >= 50` | 银 |
| 150 | `author.acs10` | 单题十人通过 | `problem_max_solvers >= 10` | 银 |
| 151 | `author.acs50` | 单题五十人通过 | `problem_max_solvers >= 50` | 金 |
| 152 | `author.contest1` | 办赛新手 | `contests_created >= 1` | 金 |
| 153 | `author.contest3` | 办赛三场 | `contests_created >= 3` | 铂 |
| 154 | `author.participants10` | 十人参赛 | `contest_max_participants >= 10` | 银 |
| 155 | `author.participants50` | 五十人参赛 | `contest_max_participants >= 50` | 铂 |
| 156 | `social.solution1` | 第一篇题解 | `solution_posts >= 1` | 铜 |
| 157 | `social.solution5` | 五篇题解 | `solution_posts >= 5` | 银 |
| 158 | `social.likes10` | 获赞十次 | `solution_likes_received >= 10` | 金 |
| 159 | `social.followers10` | 十个粉丝 | `followers >= 10` | 金 |
| 160 | `social.evaluation10` | 评价十人 | `evaluations_written >= 10` | 银 |

### 7.9 学习与证书（learning，161–180）

| ID | Code | 名称 | 条件 | 等级 |
|---:|---|---|---|---|
| 161 | `learn.start1` | 学习起步 | `learning_started >= 1` | 铜 |
| 162 | `learn.start3` | 三条路线 | `learning_started >= 3` | 银 |
| 163 | `learn.start5` | 五条路线 | `learning_started >= 5` | 金 |
| 164 | `learn.node1` | 第一个节点 | `learning_nodes_completed >= 1` | 铜 |
| 165 | `learn.node5` | 五个节点 | `learning_nodes_completed >= 5` | 铜 |
| 166 | `learn.node10` | 十个节点 | `learning_nodes_completed >= 10` | 银 |
| 167 | `learn.node25` | 二十五个节点 | `learning_nodes_completed >= 25` | 金 |
| 168 | `learn.node50` | 五十个节点 | `learning_nodes_completed >= 50` | 铂 |
| 169 | `learn.path1` | 完成一条路线 | `learning_paths_completed >= 1` | 金 |
| 170 | `learn.path3` | 完成三条路线 | `learning_paths_completed >= 3` | 铂 |
| 171 | `learn.path5` | 完成五条路线 | `learning_paths_completed >= 5` | 钻 |
| 172 | `learn.official1` | 官方路线毕业 | `learning_official_completed >= 1` | 金 |
| 173 | `learn.official3` | 官方路线三连 | `learning_official_completed >= 3` | 铂 |
| 174 | `learn.purchase1` | 付费学习 | `learning_purchased >= 1` | 银 |
| 175 | `learn.purchase3` | 付费三连 | `learning_purchased >= 3` | 金 |
| 176 | `learn.recommend1` | 推荐一次 | `learning_recommendations >= 1` | 铜 |
| 177 | `learn.recommend5` | 推荐五次 | `learning_recommendations >= 5` | 银 |
| 178 | `cert.first` | 第一张证书 | `certificates_approved >= 1` | 金 |
| 179 | `cert.3` | 三张证书 | `certificates_approved >= 3` | 铂 |
| 180 | `cert.types2` | 多证在手 | `certificate_types >= 2` | 金 |

### 7.10 Agent、金币与陪伴（extra，181–200）

| ID | Code | 名称 | 条件 | 等级 |
|---:|---|---|---|---|
| 181 | `agent.create` | 创建 Agent | `agent_created >= 1` | 金 |
| 182 | `agent.passed1` | Agent 首胜 | `agent_passed >= 1` | 铜 |
| 183 | `agent.passed10` | Agent 十胜 | `agent_passed >= 10` | 银 |
| 184 | `agent.passed50` | Agent 五十胜 | `agent_passed >= 50` | 铂 |
| 185 | `agent.rating1600` | Agent 1600 | `agent_rating >= 1600` | 银 |
| 186 | `agent.rating1800` | Agent 1800 | `agent_rating >= 1800` | 金 |
| 187 | `agent.rating2000` | Agent 2000 | `agent_rating >= 2000` | 钻 |
| 188 | `agent.attempt20` | Agent 二十次尝试 | `agent_attempted >= 20` | 银 |
| 189 | `coin.earn100` | 百币 | `coins_earned >= 100` | 铜 |
| 190 | `coin.earn500` | 五百币 | `coins_earned >= 500` | 金 |
| 191 | `coin.spend50` | 消费五十 | `coins_spent >= 50` | 银 |
| 192 | `coin.balance200` | 存款两百 | `coin_balance >= 200` | 金 |
| 193 | `badge.1` | 第一枚徽章 | `badges_owned >= 1` | 铜 |
| 194 | `badge.5` | 五枚徽章 | `badges_owned >= 5` | 银 |
| 195 | `badge.10` | 十枚徽章 | `badges_owned >= 10` | 金 |
| 196 | `title.1` | 第一个称号 | `titles_owned >= 1` | 银 |
| 197 | `title.equip1` | 称号加身 | `titles_equipped >= 1` | 铜 |
| 198 | `task.1` | 完成一个任务 | `tasks_completed >= 1` | 银 |
| 199 | `task.5` | 完成五个任务 | `tasks_completed >= 5` | 金 |
| 200 | `companion.bond500` | 羁绊五百 | `companion_bond >= 500` | 铂 |

### 7.11 等级分布与经济

按上表统计：

| 等级 | 数量 | 单项金币 | 小计 |
|---|---:|---:|---:|
| 铜 | 52 | 2 | 104 |
| 银 | 49 | 5 | 245 |
| 金 | 52 | 10 | 520 |
| 铂 | 29 | 20 | 580 |
| 钻 | 18 | 50 | 900 |
| **合计** | **200** | — | **2,349** |

- 全成就总奖励 2,349 金币；长期完成，不设额外封顶。
- 旧「首次 AC」「初次参赛」已解锁的用户不会重复获得新奖励。
- 历史补算会一次性发放大量金币；这是已确认的产品选择。

## 8. 数据库迁移

新增 `migrations/0007_system_achievements.up.sql` / `.down.sql`。

### 8.1 用户解锁迁移

1. `ALTER TABLE user_achievements ADD COLUMN achievement_code varchar(64);`
2. 从旧 `achievements` 映射：
   - `first-ac` → `solve.first`
   - `first-contest` → `contest.first`
   - 其他 code 不映射。
3. 删除未映射的 `user_achievements` 行（旧金币流水保留）。
4. 删除 `uniq_user_achievements`，删除 `achievement_id` 列。
5. `achievement_code` 设为 NOT NULL，创建 `uniq_user_achievements_code(user_id, achievement_code)`。
6. `DROP TABLE achievements`。
7. 为统计查询增加 `idx_submissions_user_status(user_id, status)`。

### 8.2 回填状态

```sql
CREATE TABLE achievement_backfill_state (
  id smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
  last_user_id bigint NOT NULL DEFAULT 0,
  completed_at timestamptz,
  updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO achievement_backfill_state (id) VALUES (1);
```

### 8.3 权限清理

- 从 `rbac/catalog.go` 删除 `gamification.achievement.manage`。
- `SeedVersion` 提升到 `6`，新增 `migrateSeedV6`：
  - 删除 `role_permissions` 中该权限的授权；
  - 删除 `permissions` 中的权限行。
- 迁移中同样执行删除，避免未重启 Seed 的窗口期保留权限。

### 8.4 回滚

- down 迁移恢复 `achievements` 表结构与 `achievement_id` 列，重建旧唯一索引；数据不回填。
- 说明：回滚只恢复结构，不恢复已删除的旧成就定义/解锁；金币不回滚。

## 9. 历史补算

- 新增 `Service.RunAchievementBackfill(ctx)`：
  - 使用 PostgreSQL advisory lock 防止多实例重复执行。
  - 读取 `achievement_backfill_state`；`completed_at` 非空直接返回。
  - 按 `users.id > last_user_id ORDER BY id LIMIT 100` 分批，逐个调用**仅成就评估器**（不执行 `EvaluateTasks` / `EvaluateTitles`，避免一次性完成任务、发任务金币或解锁称号）。
  - 每批成功后更新 `last_user_id`；全部完成写 `completed_at`。
  - 失败保留进度，下次启动从断点继续。
  - 历史解锁的 `unlocked_at` 统一写回填运行时间；不重建历史里程碑时间。陪伴亲密度事件也记录在回填当天。
- `main.go` 在 `workCtx` 创建后启动 goroutine：
  ```go
  go gameSvc.RunAchievementBackfill(workCtx)
  ```
- 运行期间不影响请求；单用户评估约 12 条聚合查询。
- 用户打开成就墙或触发登录/AC/报名事件时也会即时评估，因此不必等待全量回填完成。

## 10. 评估与幂等

```text
evaluateAchievements(userID) -> stats:
  for pass in 1..5:
    stats = StatsBuilder.Build(userID)
    unlocked = repo.UnlockedAchievementCodes(userID)
    granted = 0
    for def in Catalog:                # 200 次内存比较
      if unlocked contains def.Code: continue
      if def.Matches(stats): repo.GrantAchievement(userID, def); granted++
    if granted == 0: break
  return stats

evaluateUser(userID) -> stats:
  EvaluateTasks(userID)
  stats = evaluateAchievements(userID)
  EvaluateTitles(userID)
  return stats

EvaluateUser(userID):
  _, err = evaluateUser(userID)
  return err
```

- 成就奖励会增加 `coins_earned` / `coin_balance`，成就解锁也会增加 `companion_bond`；因此最多循环 5 轮重新取快照，直到一轮没有新解锁，避免漏发金币/羁绊类成就。
- `coins_earned` 包含成就、任务、AC、签到等所有 `type='earn'` 收入；不排除成就奖励。
- `ListAchievements` / `myAchievements` 直接使用 `evaluateUser` 返回的同一份 `stats` 生成进度，避免重复构建统计。
- 回填使用 `evaluateAchievements`，不触发任务/称号的批量副作用。

- `Matches` 只比较 `stats.Value(def.Metric, def.Param)` 与阈值，`gte` / `lte`。
- `GrantAchievement` 事务：
  1. `INSERT INTO user_achievements ... ON CONFLICT DO NOTHING`。
  2. 若插入成功且 `RewardCoins>0`，写 `coin_transactions`（`ref_type='achievement_code'`, `ref_id=def.ID`）并更新 `users.coins`。
  3. 唯一约束保证重复/并发事件只发一次。
- 旧「首次 AC」「初次参赛」映射后的解锁记录存在，跳过新奖励。
- 成就解锁联动陪伴亲密度 +1（沿用现有 `BondRecorder`）。

## 11. API 变更

保留：

- `GET /api/achievements`：返回 200 项；登录用户先补算。
- `GET /api/users/me/achievements`：返回当前用户视角（兼容现有接口）。

删除：

- `POST /api/achievements`
- `PUT /api/achievements/:id`
- `DELETE /api/achievements/:id`
- `AchievementInput`、`AchievementConditionType`、`AchievementConditionConfig` 等管理类型。
- `includeInactive` 参数与 `isActive` 字段。

新 `AchievementItem`：

```json
{
  "id": 21,
  "code": "solve.10",
  "name": "十题斩",
  "description": "累计 AC 题数 ≥ 10",
  "category": "solve",
  "categoryName": "刷题里程碑",
  "tier": "silver",
  "tierName": "银",
  "icon": "pi pi-check-circle",
  "rewardCoins": 5,
  "sortOrder": 23,
  "unlocked": false,
  "unlockedAt": null,
  "progress": {
    "label": "累计 AC 题数",
    "compare": "gte",
    "current": 3,
    "target": 10,
    "done": false,
    "available": true
  }
}
```

- 游客返回 `current=null`、`available=false`、`unlocked=false`；不查个人统计。
- `lte` 指标无数据（无 Rated 比赛、无 AC、无最短代码）时返回 `current=null`、`available=false`，绝不使用 0 触发解锁或显示 100% 进度。
- `description` 由服务端按指标标签生成，不单独存储。
- `progress` 只有一项，避免前端处理 all_of。

## 12. 前端变更

### 12.1 成就墙

- 标题统计改为「已解锁 x / 200」。
- 筛选：
  - 全部 / 已解锁 / 未解锁（保留）。
  - 新增分类下拉（10 类 + 全部）。
  - 新增名称搜索输入框。
- 卡片：
  - 分类图标 + 等级 Tag（铜/银/金/铂/钻，独立颜色）。
  - 名称、自动生成的描述、金币奖励。
  - 单进度条：`current / target`；`lte` 指标显示 `≤ target` 并按反向比例计算。
  - `available=false` 时显示「暂无数据」和空进度条，不显示 0/100%。
  - 已解锁显示解锁时间。
- 200 张卡片由同一接口返回，前端过滤，不分页。
- 移除图标上传/加载失败逻辑；使用 PrimeIcon。

### 12.2 后台移除

- 删除 `AchievementAdminPanel.vue` 与 spec。
- `GamificationAdminView` 移除「成就」Tab；只保留任务/徽章/称号。
- `permissions.ts` 删除 `PERM.gamification.achievement.manage`，`GAMIFICATION_MANAGE_PERMISSIONS` 移除该项。
- `api/gamification.ts` 删除 `createAchievement`/`updateAchievement`/`deleteAchievement`。
- `utils/gamification.ts` 删除 `achievementConditionLabel` 与条件类型依赖。
- `api/types.ts` 删除 `AchievementInput` 等管理类型；保留新的 `AchievementItem`、`AchievementProgress`。
- OpenAPI 与 `schema.d.ts` 同步。

### 12.3 视觉规格

- 等级颜色：
  - 铜 `#cd7f32`
  - 银 `#94a3b8`
  - 金 `#eab308`
  - 铂 `#38bdf8`
  - 钻 `#c084fc`
- 等级 Tag 使用浅色背景 + 同色文字；深浅主题都满足对比度。
- 分类图标沿用现有 16px 图标尺寸；卡片保持现状网格。

## 13. 性能与并发

- 单次评估固定约 12 条聚合查询 + 200 次内存比较；不随成就数增加产生 N+1。
- 用户打开成就墙或事件触发时才评估；不常驻扫描。
- 全量回填按 100 用户/批，避免长事务；每条 `GrantAchievement` 独立事务。
- 并发事件可能重复构建统计，但金币/解锁由唯一约束幂等。
- 可后续加 5 秒内存缓存；本期不做。

## 14. 测试

### 后端

- 目录校验：恰好 200 项；每分类 20 项；ID/code 唯一；阈值 >0；等级奖励正确；无重复条件。
- `StatsBuilder`：用固定测试数据核对关键指标（AC 去重、难度区间、语言、状态、比赛、Rating、社区、学习、Agent、金币、陪伴）。
- `Matches`：`gte`/`lte` 边界；进度反向百分比。
- `GrantAchievement`：并发只发一次、金币只发一次、旧映射用户不重复发奖。
- 反馈回路：成就奖励推动 `coins_earned`/`coin_balance` 后，第二轮能解锁金币成就；最多 5 轮收敛。
- API：GET 返回 200；旧管理路由 404；权限已移除；游客 `available=false`；`lte` 无数据不显示 100%。
- 迁移：旧 `first-ac`/`first-contest` 映射；测试类旧解锁删除；金币保留；标题旧 code 替换。
- 回填：分批、断点续跑、幂等、advisory lock；只评估成就，不产生任务/称号副作用。

### 前端

- 200 张卡片渲染与计数。
- 分类/等级/搜索/解锁筛选组合。
- `lte` 进度显示与百分比。
- 已解锁时间、金币奖励。
- 后台无成就 Tab；权限常量更新。
- 构建、lint、全量测试。

## 15. 验收标准

1. 前台成就墙展示固定 200 项，10 类各 20 项，分类/等级/搜索/状态筛选可用。
2. 条件达成后自动解锁并发放对应金币；刷新、并发、重复事件不重复发奖。
3. 历史用户补算完成并补发金币；旧「首次 AC」「初次参赛」不重复发奖。
4. 后台无成就编辑入口、API 或权限；任务/徽章/称号管理不受影响。
5. 200 项定义不可通过 API 修改；新增成就需改代码并发版。
6. 全量测试、lint、构建、迁移与回填验证通过。
