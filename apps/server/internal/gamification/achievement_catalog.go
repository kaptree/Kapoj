package gamification

import "fmt"

type AchievementCategory string

const (
	CategoryStart      AchievementCategory = "start"
	CategorySolve      AchievementCategory = "solve"
	CategoryDifficulty AchievementCategory = "difficulty"
	CategoryLanguage   AchievementCategory = "language"
	CategoryJudge      AchievementCategory = "judge"
	CategoryContest    AchievementCategory = "contest"
	CategoryRating     AchievementCategory = "rating"
	CategoryAuthor     AchievementCategory = "author"
	CategoryLearning   AchievementCategory = "learning"
	CategoryExtra      AchievementCategory = "extra"
)

func (c AchievementCategory) Name() string {
	switch c {
	case CategoryStart:
		return "启程与习惯"
	case CategorySolve:
		return "刷题里程碑"
	case CategoryDifficulty:
		return "难度与题型"
	case CategoryLanguage:
		return "语言与代码"
	case CategoryJudge:
		return "提交与评测"
	case CategoryContest:
		return "比赛与排名"
	case CategoryRating:
		return "Rating 与赛季"
	case CategoryAuthor:
		return "出题与社区"
	case CategoryLearning:
		return "学习与证书"
	case CategoryExtra:
		return "Agent、金币与陪伴"
	default:
		return ""
	}
}

func (c AchievementCategory) Icon() string {
	switch c {
	case CategoryStart:
		return "pi pi-flag"
	case CategorySolve:
		return "pi pi-check-circle"
	case CategoryDifficulty:
		return "pi pi-chart-line"
	case CategoryLanguage:
		return "pi pi-code"
	case CategoryJudge:
		return "pi pi-bolt"
	case CategoryContest:
		return "pi pi-trophy"
	case CategoryRating:
		return "pi pi-star"
	case CategoryAuthor:
		return "pi pi-pencil"
	case CategoryLearning:
		return "pi pi-book"
	case CategoryExtra:
		return "pi pi-microchip-ai"
	default:
		return "pi pi-star"
	}
}

type AchievementTier string

const (
	TierBronze   AchievementTier = "bronze"
	TierSilver   AchievementTier = "silver"
	TierGold     AchievementTier = "gold"
	TierPlatinum AchievementTier = "platinum"
	TierDiamond  AchievementTier = "diamond"
)

func tierReward(t AchievementTier) int64 {
	switch t {
	case TierBronze:
		return 2
	case TierSilver:
		return 5
	case TierGold:
		return 10
	case TierPlatinum:
		return 20
	case TierDiamond:
		return 50
	default:
		return 0
	}
}

func (t AchievementTier) Name() string {
	switch t {
	case TierBronze:
		return "铜"
	case TierSilver:
		return "银"
	case TierGold:
		return "金"
	case TierPlatinum:
		return "铂"
	case TierDiamond:
		return "钻"
	default:
		return ""
	}
}

type Compare string

const (
	CompareGTE Compare = "gte"
	CompareLTE Compare = "lte"
)

type Metric string

const (
	MetricAcceptedLanguages         Metric = "accepted_languages"
	MetricAcceptedProblems          Metric = "accepted_problems"
	MetricAcceptedPublicProblems    Metric = "accepted_public_problems"
	MetricAccountAgeDays            Metric = "account_age_days"
	MetricActiveSolveDays           Metric = "active_solve_days"
	MetricActivityPoints            Metric = "activity_points"
	MetricAgentAttempted            Metric = "agent_attempted"
	MetricAgentCreated              Metric = "agent_created"
	MetricAgentPassed               Metric = "agent_passed"
	MetricAgentRating               Metric = "agent_rating"
	MetricBadgesOwned               Metric = "badges_owned"
	MetricCertificateTypes          Metric = "certificate_types"
	MetricCertificatesApproved      Metric = "certificates_approved"
	MetricCoinBalance               Metric = "coin_balance"
	MetricCoinsEarned               Metric = "coins_earned"
	MetricCoinsSpent                Metric = "coins_spent"
	MetricCompanionBond             Metric = "companion_bond"
	MetricContestBestRank           Metric = "contest_best_rank"
	MetricContestFinished           Metric = "contest_finished"
	MetricContestFullScoreCount     Metric = "contest_full_score_count"
	MetricContestMaxAc              Metric = "contest_max_ac"
	MetricContestMaxParticipants    Metric = "contest_max_participants"
	MetricContestModeParticipations Metric = "contest_mode_participations"
	MetricContestParticipations     Metric = "contest_participations"
	MetricContestRank1Count         Metric = "contest_rank1_count"
	MetricContestRank3Count         Metric = "contest_rank3_count"
	MetricContestsCreated           Metric = "contests_created"
	MetricDistinctSolvedTags        Metric = "distinct_solved_tags"
	MetricEarlySubmissions          Metric = "early_submissions"
	MetricEmailVerified             Metric = "email_verified"
	MetricEvaluationsWritten        Metric = "evaluations_written"
	MetricFastestAcMs               Metric = "fastest_ac_ms"
	MetricFollowers                 Metric = "followers"
	MetricHasAvatar                 Metric = "has_avatar"
	MetricHasBio                    Metric = "has_bio"
	MetricLanguageAccepted          Metric = "language_accepted"
	MetricLearningNodesCompleted    Metric = "learning_nodes_completed"
	MetricLearningOfficialCompleted Metric = "learning_official_completed"
	MetricLearningPathsCompleted    Metric = "learning_paths_completed"
	MetricLearningPurchased         Metric = "learning_purchased"
	MetricLearningRecommendations   Metric = "learning_recommendations"
	MetricLearningStarted           Metric = "learning_started"
	MetricLoginDays                 Metric = "login_days"
	MetricMaxAcDay                  Metric = "max_ac_day"
	MetricMaxAcMemoryKb             Metric = "max_ac_memory_kb"
	MetricMaxAttemptsBeforeAc       Metric = "max_attempts_before_ac"
	MetricMaxCodeLength             Metric = "max_code_length"
	MetricMaxLoginStreak            Metric = "max_login_streak"
	MetricMaxSolvedDifficulty       Metric = "max_solved_difficulty"
	MetricMaxSubmissionsDay         Metric = "max_submissions_day"
	MetricMinAcCodeLength           Metric = "min_ac_code_length"
	MetricNightSubmissions          Metric = "night_submissions"
	MetricOiPartialScoreCount       Metric = "oi_partial_score_count"
	MetricProblemMaxSolvers         Metric = "problem_max_solvers"
	MetricProblemMaxSubmissions     Metric = "problem_max_submissions"
	MetricProblemsCreated           Metric = "problems_created"
	MetricPublicProblemsCreated     Metric = "public_problems_created"
	MetricRatedContests             Metric = "rated_contests"
	MetricRatingCurrent             Metric = "rating_current"
	MetricRatingMaxGain             Metric = "rating_max_gain"
	MetricRatingPeak                Metric = "rating_peak"
	MetricSlowestAcMs               Metric = "slowest_ac_ms"
	MetricSolutionLikesReceived     Metric = "solution_likes_received"
	MetricSolutionPosts             Metric = "solution_posts"
	MetricSolvedDifficulty          Metric = "solved_difficulty"
	MetricSolvedType                Metric = "solved_type"
	MetricStatusCount               Metric = "status_count"
	MetricSubmissionsTotal          Metric = "submissions_total"
	MetricTasksCompleted            Metric = "tasks_completed"
	MetricTitlesEquipped            Metric = "titles_equipped"
	MetricTitlesOwned               Metric = "titles_owned"
	MetricWeekendSubmissions        Metric = "weekend_submissions"
)

var metricBaseLabels = map[Metric]string{
	MetricAcceptedLanguages:         "代码语言数",
	MetricAcceptedProblems:          "累计 AC 题数",
	MetricAcceptedPublicProblems:    "公开题 AC 题数",
	MetricAccountAgeDays:            "注册天数",
	MetricActiveSolveDays:           "有 AC 的天数",
	MetricActivityPoints:            "活跃度",
	MetricAgentAttempted:            "Agent 尝试题数",
	MetricAgentCreated:              "是否创建 Agent",
	MetricAgentPassed:               "Agent 通过题数",
	MetricAgentRating:               "Agent Rating",
	MetricBadgesOwned:               "徽章数",
	MetricCertificateTypes:          "证书类型数",
	MetricCertificatesApproved:      "通过证书数",
	MetricCoinBalance:               "金币余额",
	MetricCoinsEarned:               "累计获得金币",
	MetricCoinsSpent:                "累计消费金币",
	MetricCompanionBond:             "陪伴亲密度",
	MetricContestBestRank:           "Rated 比赛最佳名次",
	MetricContestFinished:           "完赛场次",
	MetricContestFullScoreCount:     "比赛满分题数",
	MetricContestMaxAc:              "单场最多 AC 题数",
	MetricContestMaxParticipants:    "单场最多报名人数",
	MetricContestModeParticipations: "赛制参赛场次",
	MetricContestParticipations:     "参赛场次",
	MetricContestRank1Count:         "Rated 比赛冠军数",
	MetricContestRank3Count:         "Rated 比赛前三数",
	MetricContestsCreated:           "创建比赛数",
	MetricDistinctSolvedTags:        "已通过标签数",
	MetricEarlySubmissions:          "清晨提交数",
	MetricEmailVerified:             "邮箱已验证",
	MetricEvaluationsWritten:        "写出的评价数",
	MetricFastestAcMs:               "最快 AC 用时",
	MetricFollowers:                 "粉丝数",
	MetricHasAvatar:                 "已设置头像",
	MetricHasBio:                    "已填写简介",
	MetricLanguageAccepted:          "语言 AC 题数",
	MetricLearningNodesCompleted:    "完成节点数",
	MetricLearningOfficialCompleted: "完成官方路线数",
	MetricLearningPathsCompleted:    "完成路线数",
	MetricLearningPurchased:         "购买路线数",
	MetricLearningRecommendations:   "推荐路线数",
	MetricLearningStarted:           "开始的路线数",
	MetricLoginDays:                 "登录天数",
	MetricMaxAcDay:                  "单日最多 AC 题数",
	MetricMaxAcMemoryKb:             "最大 AC 内存",
	MetricMaxAttemptsBeforeAc:       "单题首次 AC 前最多失败数",
	MetricMaxCodeLength:             "最长提交代码长度",
	MetricMaxLoginStreak:            "最长连续登录",
	MetricMaxSolvedDifficulty:       "最高通过难度",
	MetricMaxSubmissionsDay:         "单日最多提交数",
	MetricMinAcCodeLength:           "最短 AC 代码长度",
	MetricNightSubmissions:          "夜间提交数",
	MetricOiPartialScoreCount:       "OI 部分分题数",
	MetricProblemMaxSolvers:         "单题最多通过人数",
	MetricProblemMaxSubmissions:     "单题最多提交数",
	MetricProblemsCreated:           "出题数",
	MetricPublicProblemsCreated:     "公开题数",
	MetricRatedContests:             "Rated 比赛场次",
	MetricRatingCurrent:             "当前 Rating",
	MetricRatingMaxGain:             "单场最大涨幅",
	MetricRatingPeak:                "历史最高 Rating",
	MetricSlowestAcMs:               "最慢 AC 用时",
	MetricSolutionLikesReceived:     "题解获赞数",
	MetricSolutionPosts:             "题解数",
	MetricSolvedDifficulty:          "难度区间 AC 题数",
	MetricSolvedType:                "题型 AC 题数",
	MetricStatusCount:               "状态提交数",
	MetricSubmissionsTotal:          "提交总数",
	MetricTasksCompleted:            "完成任务数",
	MetricTitlesEquipped:            "装备称号数",
	MetricTitlesOwned:               "称号数",
	MetricWeekendSubmissions:        "周末提交数",
}

var metricParamLabels = map[string]string{
	"solved_difficulty:1-20":             "难度 1-20 AC 题数",
	"solved_difficulty:21-40":            "难度 21-40 AC 题数",
	"solved_difficulty:41-60":            "难度 41-60 AC 题数",
	"solved_difficulty:61-80":            "难度 61-80 AC 题数",
	"solved_difficulty:81-100":           "难度 81-100 AC 题数",
	"solved_type:special":                "特判题 AC 题数",
	"solved_type:interactive":            "交互题 AC 题数",
	"solved_type:objective":              "客观题 AC 题数",
	"language_accepted:cpp":              "C++ AC 题数",
	"language_accepted:c":                "C AC 题数",
	"language_accepted:java":             "Java AC 题数",
	"language_accepted:python3":          "Python 3 AC 题数",
	"language_accepted:go":               "Go AC 题数",
	"status_count:wrong_answer":          "WA 提交数",
	"status_count:time_limit_exceeded":   "TLE 提交数",
	"status_count:memory_limit_exceeded": "MLE 提交数",
	"status_count:runtime_error":         "RE 提交数",
	"status_count:compile_error":         "CE 提交数",
	"status_count:system_error":          "SE 提交数",
	"contest_mode_participations:icpc":   "ICPC 参赛场次",
	"contest_mode_participations:oi":     "OI 参赛场次",
}

func MetricLabel(m Metric, param string) string {
	base := metricBaseLabels[m]
	if base == "" {
		return ""
	}
	if param == "" {
		return base
	}
	if label, ok := metricParamLabels[string(m)+":"+param]; ok {
		return label
	}
	return fmt.Sprintf("%s（%s）", base, param)
}

type AchievementDefinition struct {
	ID        int64
	Code      string
	Name      string
	Category  AchievementCategory
	Tier      AchievementTier
	Icon      string
	Metric    Metric
	Param     string
	Compare   Compare
	Threshold int64
	SortOrder int
}

func (d AchievementDefinition) RewardCoins() int64 { return tierReward(d.Tier) }

func (d AchievementDefinition) Description() string {
	op := "≥"
	if d.Compare == CompareLTE {
		op = "≤"
	}
	return fmt.Sprintf("%s %s %d", MetricLabel(d.Metric, d.Param), op, d.Threshold)
}

func def(id int64, code, name string, category AchievementCategory, tier AchievementTier, metric Metric, param string, compare Compare, threshold int64) AchievementDefinition {
	return AchievementDefinition{
		ID: id, Code: code, Name: name, Category: category, Tier: tier,
		Icon: category.Icon(), Metric: metric, Param: param,
		Compare: compare, Threshold: threshold, SortOrder: int(id),
	}
}

var AchievementCatalog = []AchievementDefinition{
	def(1, "begin.hello", "初次见面", CategoryStart, TierBronze, MetricLoginDays, "", CompareGTE, 1),
	def(2, "begin.avatar", "有头有脸", CategoryStart, TierBronze, MetricHasAvatar, "", CompareGTE, 1),
	def(3, "begin.bio", "自我介绍", CategoryStart, TierBronze, MetricHasBio, "", CompareGTE, 1),
	def(4, "begin.verified", "验证通过", CategoryStart, TierBronze, MetricEmailVerified, "", CompareGTE, 1),
	def(5, "begin.week", "一周新秀", CategoryStart, TierBronze, MetricAccountAgeDays, "", CompareGTE, 7),
	def(6, "begin.month", "满月", CategoryStart, TierSilver, MetricAccountAgeDays, "", CompareGTE, 30),
	def(7, "begin.season", "百日筑基", CategoryStart, TierGold, MetricAccountAgeDays, "", CompareGTE, 100),
	def(8, "begin.year", "周年", CategoryStart, TierPlatinum, MetricAccountAgeDays, "", CompareGTE, 365),
	def(9, "begin.login7", "七日打卡", CategoryStart, TierBronze, MetricLoginDays, "", CompareGTE, 7),
	def(10, "begin.login30", "月度常客", CategoryStart, TierSilver, MetricLoginDays, "", CompareGTE, 30),
	def(11, "begin.login100", "百日志", CategoryStart, TierGold, MetricLoginDays, "", CompareGTE, 100),
	def(12, "begin.login365", "年度全勤", CategoryStart, TierDiamond, MetricLoginDays, "", CompareGTE, 365),
	def(13, "begin.streak3", "三连签", CategoryStart, TierBronze, MetricMaxLoginStreak, "", CompareGTE, 3),
	def(14, "begin.streak7", "七日不断", CategoryStart, TierSilver, MetricMaxLoginStreak, "", CompareGTE, 7),
	def(15, "begin.streak30", "三十日不息", CategoryStart, TierGold, MetricMaxLoginStreak, "", CompareGTE, 30),
	def(16, "begin.streak100", "百日不辍", CategoryStart, TierDiamond, MetricMaxLoginStreak, "", CompareGTE, 100),
	def(17, "begin.night", "夜猫子", CategoryStart, TierBronze, MetricNightSubmissions, "", CompareGTE, 1),
	def(18, "begin.early", "早起鸟", CategoryStart, TierBronze, MetricEarlySubmissions, "", CompareGTE, 1),
	def(19, "begin.weekend", "周末也不闲", CategoryStart, TierBronze, MetricWeekendSubmissions, "", CompareGTE, 1),
	def(20, "begin.activity100", "活跃分子", CategoryStart, TierSilver, MetricActivityPoints, "", CompareGTE, 100),
	def(21, "solve.first", "初次 AC", CategorySolve, TierBronze, MetricAcceptedProblems, "", CompareGTE, 1),
	def(22, "solve.5", "小试牛刀", CategorySolve, TierBronze, MetricAcceptedProblems, "", CompareGTE, 5),
	def(23, "solve.10", "十题斩", CategorySolve, TierSilver, MetricAcceptedProblems, "", CompareGTE, 10),
	def(24, "solve.20", "二十不惑", CategorySolve, TierSilver, MetricAcceptedProblems, "", CompareGTE, 20),
	def(25, "solve.30", "三十而立", CategorySolve, TierSilver, MetricAcceptedProblems, "", CompareGTE, 30),
	def(26, "solve.50", "五十知天命", CategorySolve, TierGold, MetricAcceptedProblems, "", CompareGTE, 50),
	def(27, "solve.75", "七十五关", CategorySolve, TierGold, MetricAcceptedProblems, "", CompareGTE, 75),
	def(28, "solve.100", "百题斩", CategorySolve, TierGold, MetricAcceptedProblems, "", CompareGTE, 100),
	def(29, "solve.150", "一百五", CategorySolve, TierGold, MetricAcceptedProblems, "", CompareGTE, 150),
	def(30, "solve.200", "两百题", CategorySolve, TierPlatinum, MetricAcceptedProblems, "", CompareGTE, 200),
	def(31, "solve.300", "三百题", CategorySolve, TierPlatinum, MetricAcceptedProblems, "", CompareGTE, 300),
	def(32, "solve.500", "五百题", CategorySolve, TierPlatinum, MetricAcceptedProblems, "", CompareGTE, 500),
	def(33, "solve.750", "七百五", CategorySolve, TierDiamond, MetricAcceptedProblems, "", CompareGTE, 750),
	def(34, "solve.1000", "千题", CategorySolve, TierDiamond, MetricAcceptedProblems, "", CompareGTE, 1000),
	def(35, "solve.1500", "一千五", CategorySolve, TierDiamond, MetricAcceptedProblems, "", CompareGTE, 1500),
	def(36, "solve.2000", "两千题", CategorySolve, TierDiamond, MetricAcceptedProblems, "", CompareGTE, 2000),
	def(37, "solve.public10", "公开题十连", CategorySolve, TierSilver, MetricAcceptedPublicProblems, "", CompareGTE, 10),
	def(38, "solve.public50", "公开题半百", CategorySolve, TierGold, MetricAcceptedPublicProblems, "", CompareGTE, 50),
	def(39, "solve.days50", "五十个 AC 日", CategorySolve, TierGold, MetricActiveSolveDays, "", CompareGTE, 50),
	def(40, "solve.days100", "百个 AC 日", CategorySolve, TierPlatinum, MetricActiveSolveDays, "", CompareGTE, 100),
	def(41, "diff.easy1", "入门第一题", CategoryDifficulty, TierBronze, MetricSolvedDifficulty, "1-20", CompareGTE, 1),
	def(42, "diff.easy5", "入门五题", CategoryDifficulty, TierBronze, MetricSolvedDifficulty, "1-20", CompareGTE, 5),
	def(43, "diff.easy10", "入门十题", CategoryDifficulty, TierSilver, MetricSolvedDifficulty, "1-20", CompareGTE, 10),
	def(44, "diff.medium1", "中等初探", CategoryDifficulty, TierBronze, MetricSolvedDifficulty, "21-40", CompareGTE, 1),
	def(45, "diff.medium5", "中等五题", CategoryDifficulty, TierSilver, MetricSolvedDifficulty, "21-40", CompareGTE, 5),
	def(46, "diff.medium10", "中等十题", CategoryDifficulty, TierGold, MetricSolvedDifficulty, "21-40", CompareGTE, 10),
	def(47, "diff.hard1", "困难挑战", CategoryDifficulty, TierSilver, MetricSolvedDifficulty, "41-60", CompareGTE, 1),
	def(48, "diff.hard5", "困难五题", CategoryDifficulty, TierGold, MetricSolvedDifficulty, "41-60", CompareGTE, 5),
	def(49, "diff.hard10", "困难十题", CategoryDifficulty, TierPlatinum, MetricSolvedDifficulty, "41-60", CompareGTE, 10),
	def(50, "diff.expert1", "专家入门", CategoryDifficulty, TierGold, MetricSolvedDifficulty, "61-80", CompareGTE, 1),
	def(51, "diff.expert5", "专家五题", CategoryDifficulty, TierPlatinum, MetricSolvedDifficulty, "61-80", CompareGTE, 5),
	def(52, "diff.expert10", "专家十题", CategoryDifficulty, TierDiamond, MetricSolvedDifficulty, "61-80", CompareGTE, 10),
	def(53, "diff.master1", "大师之路", CategoryDifficulty, TierPlatinum, MetricSolvedDifficulty, "81-100", CompareGTE, 1),
	def(54, "diff.master3", "大师三题", CategoryDifficulty, TierDiamond, MetricSolvedDifficulty, "81-100", CompareGTE, 3),
	def(55, "diff.master5", "大师五题", CategoryDifficulty, TierDiamond, MetricSolvedDifficulty, "81-100", CompareGTE, 5),
	def(56, "diff.max90", "九十分难度", CategoryDifficulty, TierDiamond, MetricMaxSolvedDifficulty, "", CompareGTE, 90),
	def(57, "type.special1", "特判初体验", CategoryDifficulty, TierSilver, MetricSolvedType, "special", CompareGTE, 1),
	def(58, "type.interactive1", "交互初体验", CategoryDifficulty, TierGold, MetricSolvedType, "interactive", CompareGTE, 1),
	def(59, "type.objective1", "客观题达人", CategoryDifficulty, TierBronze, MetricSolvedType, "objective", CompareGTE, 1),
	def(60, "tag.distinct10", "标签收藏家", CategoryDifficulty, TierGold, MetricDistinctSolvedTags, "", CompareGTE, 10),
	def(61, "lang.2", "双语选手", CategoryLanguage, TierBronze, MetricAcceptedLanguages, "", CompareGTE, 2),
	def(62, "lang.3", "三语选手", CategoryLanguage, TierSilver, MetricAcceptedLanguages, "", CompareGTE, 3),
	def(63, "lang.4", "四语选手", CategoryLanguage, TierGold, MetricAcceptedLanguages, "", CompareGTE, 4),
	def(64, "lang.5", "全语言制霸", CategoryLanguage, TierPlatinum, MetricAcceptedLanguages, "", CompareGTE, 5),
	def(65, "lang.cpp1", "C++ 首杀", CategoryLanguage, TierBronze, MetricLanguageAccepted, "cpp", CompareGTE, 1),
	def(66, "lang.c1", "C 首杀", CategoryLanguage, TierBronze, MetricLanguageAccepted, "c", CompareGTE, 1),
	def(67, "lang.java1", "Java 首杀", CategoryLanguage, TierBronze, MetricLanguageAccepted, "java", CompareGTE, 1),
	def(68, "lang.python1", "Python 首杀", CategoryLanguage, TierBronze, MetricLanguageAccepted, "python3", CompareGTE, 1),
	def(69, "lang.go1", "Go 首杀", CategoryLanguage, TierBronze, MetricLanguageAccepted, "go", CompareGTE, 1),
	def(70, "lang.cpp50", "C++ 五十", CategoryLanguage, TierGold, MetricLanguageAccepted, "cpp", CompareGTE, 50),
	def(71, "lang.python20", "Python 二十", CategoryLanguage, TierSilver, MetricLanguageAccepted, "python3", CompareGTE, 20),
	def(72, "lang.c20", "C 二十", CategoryLanguage, TierSilver, MetricLanguageAccepted, "c", CompareGTE, 20),
	def(73, "code.short100", "极简主义", CategoryLanguage, TierGold, MetricMinAcCodeLength, "", CompareLTE, 100),
	def(74, "code.short50", "代码高尔夫", CategoryLanguage, TierDiamond, MetricMinAcCodeLength, "", CompareLTE, 50),
	def(75, "code.long1000", "长篇大论", CategoryLanguage, TierBronze, MetricMaxCodeLength, "", CompareGTE, 1000),
	def(76, "code.long5000", "代码长跑", CategoryLanguage, TierSilver, MetricMaxCodeLength, "", CompareGTE, 5000),
	def(77, "speed.fast100", "闪电战", CategoryLanguage, TierSilver, MetricFastestAcMs, "", CompareLTE, 100),
	def(78, "speed.fast10", "毫秒必争", CategoryLanguage, TierGold, MetricFastestAcMs, "", CompareLTE, 10),
	def(79, "speed.slow10000", "慢工出细活", CategoryLanguage, TierBronze, MetricSlowestAcMs, "", CompareGTE, 10000),
	def(80, "memory.high262144", "内存大户", CategoryLanguage, TierBronze, MetricMaxAcMemoryKb, "", CompareGTE, 262144),
	def(81, "judge.first", "第一次提交", CategoryJudge, TierBronze, MetricSubmissionsTotal, "", CompareGTE, 1),
	def(82, "judge.10", "十次提交", CategoryJudge, TierBronze, MetricSubmissionsTotal, "", CompareGTE, 10),
	def(83, "judge.50", "五十次提交", CategoryJudge, TierSilver, MetricSubmissionsTotal, "", CompareGTE, 50),
	def(84, "judge.100", "百次提交", CategoryJudge, TierSilver, MetricSubmissionsTotal, "", CompareGTE, 100),
	def(85, "judge.500", "五百次提交", CategoryJudge, TierGold, MetricSubmissionsTotal, "", CompareGTE, 500),
	def(86, "judge.1000", "千次提交", CategoryJudge, TierPlatinum, MetricSubmissionsTotal, "", CompareGTE, 1000),
	def(87, "judge.wa1", "红字初体验", CategoryJudge, TierBronze, MetricStatusCount, "wrong_answer", CompareGTE, 1),
	def(88, "judge.wa10", "红字十连", CategoryJudge, TierBronze, MetricStatusCount, "wrong_answer", CompareGTE, 10),
	def(89, "judge.wa100", "百 WA", CategoryJudge, TierGold, MetricStatusCount, "wrong_answer", CompareGTE, 100),
	def(90, "judge.tle1", "时间超限", CategoryJudge, TierBronze, MetricStatusCount, "time_limit_exceeded", CompareGTE, 1),
	def(91, "judge.mle1", "内存超限", CategoryJudge, TierBronze, MetricStatusCount, "memory_limit_exceeded", CompareGTE, 1),
	def(92, "judge.re1", "运行时错误", CategoryJudge, TierBronze, MetricStatusCount, "runtime_error", CompareGTE, 1),
	def(93, "judge.ce1", "编译错误", CategoryJudge, TierBronze, MetricStatusCount, "compile_error", CompareGTE, 1),
	def(94, "judge.se1", "系统错误", CategoryJudge, TierBronze, MetricStatusCount, "system_error", CompareGTE, 1),
	def(95, "judge.retry10", "十次磨一剑", CategoryJudge, TierSilver, MetricMaxAttemptsBeforeAc, "", CompareGTE, 10),
	def(96, "judge.retry20", "二十次磨一剑", CategoryJudge, TierGold, MetricMaxAttemptsBeforeAc, "", CompareGTE, 20),
	def(97, "judge.day20", "单日二十提交", CategoryJudge, TierSilver, MetricMaxSubmissionsDay, "", CompareGTE, 20),
	def(98, "judge.day50", "单日五十提交", CategoryJudge, TierGold, MetricMaxSubmissionsDay, "", CompareGTE, 50),
	def(99, "judge.acday10", "单日十 AC", CategoryJudge, TierGold, MetricMaxAcDay, "", CompareGTE, 10),
	def(100, "judge.acday20", "单日二十 AC", CategoryJudge, TierPlatinum, MetricMaxAcDay, "", CompareGTE, 20),
	def(101, "contest.first", "初次参赛", CategoryContest, TierBronze, MetricContestParticipations, "", CompareGTE, 1),
	def(102, "contest.3", "三场比赛", CategoryContest, TierBronze, MetricContestParticipations, "", CompareGTE, 3),
	def(103, "contest.5", "五场比赛", CategoryContest, TierSilver, MetricContestParticipations, "", CompareGTE, 5),
	def(104, "contest.10", "十场比赛", CategoryContest, TierSilver, MetricContestParticipations, "", CompareGTE, 10),
	def(105, "contest.20", "二十场比赛", CategoryContest, TierGold, MetricContestParticipations, "", CompareGTE, 20),
	def(106, "contest.30", "三十场比赛", CategoryContest, TierGold, MetricContestParticipations, "", CompareGTE, 30),
	def(107, "contest.50", "五十场比赛", CategoryContest, TierPlatinum, MetricContestParticipations, "", CompareGTE, 50),
	def(108, "contest.icpc1", "ICPC 初体验", CategoryContest, TierBronze, MetricContestModeParticipations, "icpc", CompareGTE, 1),
	def(109, "contest.icpc5", "ICPC 五场", CategoryContest, TierSilver, MetricContestModeParticipations, "icpc", CompareGTE, 5),
	def(110, "contest.oi1", "OI 初体验", CategoryContest, TierBronze, MetricContestModeParticipations, "oi", CompareGTE, 1),
	def(111, "contest.oi5", "OI 五场", CategoryContest, TierSilver, MetricContestModeParticipations, "oi", CompareGTE, 5),
	def(112, "contest.top10", "前十", CategoryContest, TierSilver, MetricContestBestRank, "", CompareLTE, 10),
	def(113, "contest.top3", "前三", CategoryContest, TierGold, MetricContestBestRank, "", CompareLTE, 3),
	def(114, "contest.champion", "冠军", CategoryContest, TierPlatinum, MetricContestBestRank, "", CompareLTE, 1),
	def(115, "contest.top3x3", "三次前三", CategoryContest, TierPlatinum, MetricContestRank3Count, "", CompareGTE, 3),
	def(116, "contest.championx3", "三冠王", CategoryContest, TierDiamond, MetricContestRank1Count, "", CompareGTE, 3),
	def(117, "contest.ac5", "单场五题", CategoryContest, TierSilver, MetricContestMaxAc, "", CompareGTE, 5),
	def(118, "contest.oi.partial1", "OI 部分分", CategoryContest, TierGold, MetricOiPartialScoreCount, "", CompareGTE, 1),
	def(119, "contest.full1", "单题满分", CategoryContest, TierSilver, MetricContestFullScoreCount, "", CompareGTE, 1),
	def(120, "contest.finish10", "十场完赛", CategoryContest, TierGold, MetricContestFinished, "", CompareGTE, 10),
	def(121, "rating.1600", "1600", CategoryRating, TierBronze, MetricRatingCurrent, "", CompareGTE, 1600),
	def(122, "rating.1700", "1700", CategoryRating, TierSilver, MetricRatingCurrent, "", CompareGTE, 1700),
	def(123, "rating.1800", "1800", CategoryRating, TierSilver, MetricRatingCurrent, "", CompareGTE, 1800),
	def(124, "rating.1900", "1900", CategoryRating, TierGold, MetricRatingCurrent, "", CompareGTE, 1900),
	def(125, "rating.2000", "2000", CategoryRating, TierGold, MetricRatingCurrent, "", CompareGTE, 2000),
	def(126, "rating.2100", "2100", CategoryRating, TierPlatinum, MetricRatingCurrent, "", CompareGTE, 2100),
	def(127, "rating.2200", "2200", CategoryRating, TierPlatinum, MetricRatingCurrent, "", CompareGTE, 2200),
	def(128, "rating.2300", "2300", CategoryRating, TierPlatinum, MetricRatingCurrent, "", CompareGTE, 2300),
	def(129, "rating.2400", "2400", CategoryRating, TierDiamond, MetricRatingCurrent, "", CompareGTE, 2400),
	def(130, "rating.2500", "2500", CategoryRating, TierDiamond, MetricRatingCurrent, "", CompareGTE, 2500),
	def(131, "rating.2600", "2600", CategoryRating, TierDiamond, MetricRatingCurrent, "", CompareGTE, 2600),
	def(132, "rating.peak1800", "曾经 1800", CategoryRating, TierSilver, MetricRatingPeak, "", CompareGTE, 1800),
	def(133, "rating.peak2000", "峰值 2000", CategoryRating, TierGold, MetricRatingPeak, "", CompareGTE, 2000),
	def(134, "rating.peak2200", "峰值 2200", CategoryRating, TierPlatinum, MetricRatingPeak, "", CompareGTE, 2200),
	def(135, "rating.peak2400", "峰值 2400", CategoryRating, TierDiamond, MetricRatingPeak, "", CompareGTE, 2400),
	def(136, "rating.gain50", "单场 +50", CategoryRating, TierSilver, MetricRatingMaxGain, "", CompareGTE, 50),
	def(137, "rating.gain100", "单场 +100", CategoryRating, TierGold, MetricRatingMaxGain, "", CompareGTE, 100),
	def(138, "rating.gain200", "单场 +200", CategoryRating, TierPlatinum, MetricRatingMaxGain, "", CompareGTE, 200),
	def(139, "rated.1", "首场 Rated", CategoryRating, TierBronze, MetricRatedContests, "", CompareGTE, 1),
	def(140, "rated.10", "十场 Rated", CategoryRating, TierGold, MetricRatedContests, "", CompareGTE, 10),
	def(141, "author.problem1", "出题新手", CategoryAuthor, TierBronze, MetricProblemsCreated, "", CompareGTE, 1),
	def(142, "author.problem3", "出题三连", CategoryAuthor, TierSilver, MetricProblemsCreated, "", CompareGTE, 3),
	def(143, "author.problem5", "出题五题", CategoryAuthor, TierGold, MetricProblemsCreated, "", CompareGTE, 5),
	def(144, "author.problem10", "出题十题", CategoryAuthor, TierPlatinum, MetricProblemsCreated, "", CompareGTE, 10),
	def(145, "author.public1", "公开一题", CategoryAuthor, TierBronze, MetricPublicProblemsCreated, "", CompareGTE, 1),
	def(146, "author.public5", "公开五题", CategoryAuthor, TierGold, MetricPublicProblemsCreated, "", CompareGTE, 5),
	def(147, "author.public10", "公开十题", CategoryAuthor, TierPlatinum, MetricPublicProblemsCreated, "", CompareGTE, 10),
	def(148, "author.subs10", "题目有人做", CategoryAuthor, TierBronze, MetricProblemMaxSubmissions, "", CompareGTE, 10),
	def(149, "author.subs50", "单题五十提交", CategoryAuthor, TierSilver, MetricProblemMaxSubmissions, "", CompareGTE, 50),
	def(150, "author.acs10", "单题十人通过", CategoryAuthor, TierSilver, MetricProblemMaxSolvers, "", CompareGTE, 10),
	def(151, "author.acs50", "单题五十人通过", CategoryAuthor, TierGold, MetricProblemMaxSolvers, "", CompareGTE, 50),
	def(152, "author.contest1", "办赛新手", CategoryAuthor, TierGold, MetricContestsCreated, "", CompareGTE, 1),
	def(153, "author.contest3", "办赛三场", CategoryAuthor, TierPlatinum, MetricContestsCreated, "", CompareGTE, 3),
	def(154, "author.participants10", "十人参赛", CategoryAuthor, TierSilver, MetricContestMaxParticipants, "", CompareGTE, 10),
	def(155, "author.participants50", "五十人参赛", CategoryAuthor, TierPlatinum, MetricContestMaxParticipants, "", CompareGTE, 50),
	def(156, "social.solution1", "第一篇题解", CategoryAuthor, TierBronze, MetricSolutionPosts, "", CompareGTE, 1),
	def(157, "social.solution5", "五篇题解", CategoryAuthor, TierSilver, MetricSolutionPosts, "", CompareGTE, 5),
	def(158, "social.likes10", "获赞十次", CategoryAuthor, TierGold, MetricSolutionLikesReceived, "", CompareGTE, 10),
	def(159, "social.followers10", "十个粉丝", CategoryAuthor, TierGold, MetricFollowers, "", CompareGTE, 10),
	def(160, "social.evaluation10", "评价十人", CategoryAuthor, TierSilver, MetricEvaluationsWritten, "", CompareGTE, 10),
	def(161, "learn.start1", "学习起步", CategoryLearning, TierBronze, MetricLearningStarted, "", CompareGTE, 1),
	def(162, "learn.start3", "三条路线", CategoryLearning, TierSilver, MetricLearningStarted, "", CompareGTE, 3),
	def(163, "learn.start5", "五条路线", CategoryLearning, TierGold, MetricLearningStarted, "", CompareGTE, 5),
	def(164, "learn.node1", "第一个节点", CategoryLearning, TierBronze, MetricLearningNodesCompleted, "", CompareGTE, 1),
	def(165, "learn.node5", "五个节点", CategoryLearning, TierBronze, MetricLearningNodesCompleted, "", CompareGTE, 5),
	def(166, "learn.node10", "十个节点", CategoryLearning, TierSilver, MetricLearningNodesCompleted, "", CompareGTE, 10),
	def(167, "learn.node25", "二十五个节点", CategoryLearning, TierGold, MetricLearningNodesCompleted, "", CompareGTE, 25),
	def(168, "learn.node50", "五十个节点", CategoryLearning, TierPlatinum, MetricLearningNodesCompleted, "", CompareGTE, 50),
	def(169, "learn.path1", "完成一条路线", CategoryLearning, TierGold, MetricLearningPathsCompleted, "", CompareGTE, 1),
	def(170, "learn.path3", "完成三条路线", CategoryLearning, TierPlatinum, MetricLearningPathsCompleted, "", CompareGTE, 3),
	def(171, "learn.path5", "完成五条路线", CategoryLearning, TierDiamond, MetricLearningPathsCompleted, "", CompareGTE, 5),
	def(172, "learn.official1", "官方路线毕业", CategoryLearning, TierGold, MetricLearningOfficialCompleted, "", CompareGTE, 1),
	def(173, "learn.official3", "官方路线三连", CategoryLearning, TierPlatinum, MetricLearningOfficialCompleted, "", CompareGTE, 3),
	def(174, "learn.purchase1", "付费学习", CategoryLearning, TierSilver, MetricLearningPurchased, "", CompareGTE, 1),
	def(175, "learn.purchase3", "付费三连", CategoryLearning, TierGold, MetricLearningPurchased, "", CompareGTE, 3),
	def(176, "learn.recommend1", "推荐一次", CategoryLearning, TierBronze, MetricLearningRecommendations, "", CompareGTE, 1),
	def(177, "learn.recommend5", "推荐五次", CategoryLearning, TierSilver, MetricLearningRecommendations, "", CompareGTE, 5),
	def(178, "cert.first", "第一张证书", CategoryLearning, TierGold, MetricCertificatesApproved, "", CompareGTE, 1),
	def(179, "cert.3", "三张证书", CategoryLearning, TierPlatinum, MetricCertificatesApproved, "", CompareGTE, 3),
	def(180, "cert.types2", "多证在手", CategoryLearning, TierGold, MetricCertificateTypes, "", CompareGTE, 2),
	def(181, "agent.create", "创建 Agent", CategoryExtra, TierGold, MetricAgentCreated, "", CompareGTE, 1),
	def(182, "agent.passed1", "Agent 首胜", CategoryExtra, TierBronze, MetricAgentPassed, "", CompareGTE, 1),
	def(183, "agent.passed10", "Agent 十胜", CategoryExtra, TierSilver, MetricAgentPassed, "", CompareGTE, 10),
	def(184, "agent.passed50", "Agent 五十胜", CategoryExtra, TierPlatinum, MetricAgentPassed, "", CompareGTE, 50),
	def(185, "agent.rating1600", "Agent 1600", CategoryExtra, TierSilver, MetricAgentRating, "", CompareGTE, 1600),
	def(186, "agent.rating1800", "Agent 1800", CategoryExtra, TierGold, MetricAgentRating, "", CompareGTE, 1800),
	def(187, "agent.rating2000", "Agent 2000", CategoryExtra, TierDiamond, MetricAgentRating, "", CompareGTE, 2000),
	def(188, "agent.attempt20", "Agent 二十次尝试", CategoryExtra, TierSilver, MetricAgentAttempted, "", CompareGTE, 20),
	def(189, "coin.earn100", "百币", CategoryExtra, TierBronze, MetricCoinsEarned, "", CompareGTE, 100),
	def(190, "coin.earn500", "五百币", CategoryExtra, TierGold, MetricCoinsEarned, "", CompareGTE, 500),
	def(191, "coin.spend50", "消费五十", CategoryExtra, TierSilver, MetricCoinsSpent, "", CompareGTE, 50),
	def(192, "coin.balance200", "存款两百", CategoryExtra, TierGold, MetricCoinBalance, "", CompareGTE, 200),
	def(193, "badge.1", "第一枚徽章", CategoryExtra, TierBronze, MetricBadgesOwned, "", CompareGTE, 1),
	def(194, "badge.5", "五枚徽章", CategoryExtra, TierSilver, MetricBadgesOwned, "", CompareGTE, 5),
	def(195, "badge.10", "十枚徽章", CategoryExtra, TierGold, MetricBadgesOwned, "", CompareGTE, 10),
	def(196, "title.1", "第一个称号", CategoryExtra, TierSilver, MetricTitlesOwned, "", CompareGTE, 1),
	def(197, "title.equip1", "称号加身", CategoryExtra, TierBronze, MetricTitlesEquipped, "", CompareGTE, 1),
	def(198, "task.1", "完成一个任务", CategoryExtra, TierSilver, MetricTasksCompleted, "", CompareGTE, 1),
	def(199, "task.5", "完成五个任务", CategoryExtra, TierGold, MetricTasksCompleted, "", CompareGTE, 5),
	def(200, "companion.bond500", "羁绊五百", CategoryExtra, TierPlatinum, MetricCompanionBond, "", CompareGTE, 500),
}

var AchievementByCode = func() map[string]AchievementDefinition {
	out := make(map[string]AchievementDefinition, len(AchievementCatalog))
	for _, d := range AchievementCatalog {
		out[d.Code] = d
	}
	return out
}()

func mapLegacyAchievementCode(code string) (string, bool) {
	switch code {
	case "first-ac":
		return "solve.first", true
	case "first-contest":
		return "contest.first", true
	default:
		return "", false
	}
}
