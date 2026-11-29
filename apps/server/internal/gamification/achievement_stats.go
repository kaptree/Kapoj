package gamification

import (
	"context"
	"encoding/json"
	"time"
)

// UserStats 是一次评估使用的用户指标快照。所有人类指标排除 Agent 提交。
type UserStats struct {
	LoginDays          int64
	AccountAgeDays     int64
	MaxLoginStreak     int64
	HasAvatar          bool
	HasBio             bool
	EmailVerified      bool
	NightSubmissions   int64
	EarlySubmissions   int64
	WeekendSubmissions int64
	ActivityPoints     int64

	SubmissionsTotal    int64
	StatusCounts        map[string]int64
	MaxAttemptsBeforeAC int64
	MaxSubmissionsDay   int64
	MaxACDay            int64

	AcceptedProblems       int64
	AcceptedPublicProblems int64
	ActiveSolveDays        int64
	SolvedDifficulty       map[string]int64
	MaxSolvedDifficulty    int64
	SolvedType             map[string]int64
	DistinctSolvedTags     int64

	AcceptedLanguages int64
	LanguageAccepted  map[string]int64
	MinACCodeLength   int64
	MaxCodeLength     int64
	FastestACms       int64
	SlowestACms       int64
	MaxACMemoryKB     int64

	ContestParticipations     int64
	ContestFinished           int64
	ContestModeParticipations map[string]int64
	ContestBestRank           int64
	ContestRank1Count         int64
	ContestRank3Count         int64
	ContestMaxAC              int64
	OIPartialScoreCount       int64
	ContestFullScoreCount     int64

	RatingCurrent int64
	RatingPeak    int64
	RatingMaxGain int64
	RatedContests int64

	ProblemsCreated        int64
	PublicProblemsCreated  int64
	ProblemMaxSubmissions  int64
	ProblemMaxSolvers      int64
	ContestsCreated        int64
	ContestMaxParticipants int64

	SolutionPosts         int64
	SolutionLikesReceived int64
	Followers             int64
	EvaluationsWritten    int64

	LearningStarted           int64
	LearningNodesCompleted    int64
	LearningPathsCompleted    int64
	LearningOfficialCompleted int64
	LearningPurchased         int64
	LearningRecommendations   int64

	CertificatesApproved int64
	CertificateTypes     int64

	AgentCreated   int64
	AgentPassed    int64
	AgentAttempted int64
	AgentRating    int64

	CoinsEarned    int64
	CoinsSpent     int64
	CoinBalance    int64
	BadgesOwned    int64
	TitlesOwned    int64
	TitlesEquipped int64
	TasksCompleted int64
	CompanionBond  int64

	hasAC           bool
	hasRatedContest bool
	hasAgent        bool
}

type rawSubmission struct {
	ProblemID    int64
	Language     string
	Status       string
	TimeUsedMS   int64
	MemoryUsedKB int64
	CodeLength   int64
	CreatedAt    time.Time
}

func (s *Service) buildUserStats(ctx context.Context, userID int64) (*UserStats, error) {
	stats := &UserStats{
		StatusCounts:     map[string]int64{},
		SolvedDifficulty: map[string]int64{},
		SolvedType:       map[string]int64{},
		LanguageAccepted: map[string]int64{},
	}
	if userID <= 0 {
		return stats, nil
	}
	db := s.repo.db.WithContext(ctx)

	var account struct {
		CreatedAt       time.Time
		AvatarURL       string
		AvatarKey       string
		Bio             string
		EmailVerifiedAt *time.Time
		ActivityPoints  int64
	}
	if err := db.Raw(`
		SELECT created_at, avatar_url, avatar_key, bio, email_verified_at,
		       (SELECT COALESCE(SUM(points), 0) FROM activity_logs WHERE user_id = ?) AS activity_points
		FROM users WHERE id = ?`, userID, userID).Scan(&account).Error; err != nil {
		return nil, err
	}
	if !account.CreatedAt.IsZero() {
		stats.AccountAgeDays = int64(time.Since(account.CreatedAt).Hours() / 24)
	}
	stats.HasAvatar = account.AvatarURL != "" || account.AvatarKey != ""
	stats.HasBio = account.Bio != ""
	stats.EmailVerified = account.EmailVerifiedAt != nil
	stats.ActivityPoints = account.ActivityPoints

	var loginDates []time.Time
	if err := db.Raw(`SELECT login_date FROM user_login_days WHERE user_id = ? ORDER BY login_date`, userID).
		Scan(&loginDates).Error; err != nil {
		return nil, err
	}
	stats.LoginDays = int64(len(loginDates))
	stats.MaxLoginStreak = maxLoginStreak(loginDates)

	var submissions []rawSubmission
	if err := db.Raw(`
		SELECT problem_id, language, status, time_used_ms, memory_used_kb, code_length, created_at
		FROM submissions
		WHERE user_id = ? AND agent_id IS NULL
		ORDER BY created_at, id`, userID).Scan(&submissions).Error; err != nil {
		return nil, err
	}
	stats.consumeSubmissions(submissions)

	var solved []struct {
		ID         int64
		Difficulty int
		IsPublic   bool
		Tags       []byte
		Type       string
	}
	if err := db.Raw(`
		SELECT p.id, p.difficulty, p.is_public, p.tags_json AS tags, p.type
		FROM problems p
		JOIN (SELECT DISTINCT problem_id FROM submissions
		      WHERE user_id = ? AND status = 'accepted' AND agent_id IS NULL) s
		  ON s.problem_id = p.id`, userID).Scan(&solved).Error; err != nil {
		return nil, err
	}
	stats.consumeSolvedProblems(solved)
	if err := s.loadActivityStats(ctx, userID, stats); err != nil {
		return nil, err
	}
	return stats, nil
}

func (s *Service) loadActivityStats(ctx context.Context, userID int64, stats *UserStats) error {
	db := s.repo.db.WithContext(ctx)
	stats.ContestModeParticipations = map[string]int64{}

	var contest struct {
		Participations, Finished, ICPC, OI int64
	}
	if err := db.Raw(`
		SELECT COUNT(*) AS participations,
		       COUNT(*) FILTER (WHERE c.end_time < now()) AS finished,
		       COUNT(*) FILTER (WHERE c.mode = 'icpc') AS icpc,
		       COUNT(*) FILTER (WHERE c.mode = 'oi') AS oi
		FROM contest_participants cp JOIN contests c ON c.id = cp.contest_id
		WHERE cp.user_id = ?`, userID).Scan(&contest).Error; err != nil {
		return err
	}
	stats.ContestParticipations = contest.Participations
	stats.ContestFinished = contest.Finished
	stats.ContestModeParticipations["icpc"] = contest.ICPC
	stats.ContestModeParticipations["oi"] = contest.OI

	var rating struct {
		Current, Peak, MaxGain, Rated, BestRank, Rank1, Rank3 int64
	}
	if err := db.Raw(`
		SELECT u.rating AS current,
		       GREATEST(u.rating, COALESCE(MAX(rh.rating_after), 0)) AS peak,
		       COALESCE(MAX(rh.rating_after - rh.rating_before), 0) AS max_gain,
		       COUNT(*) FILTER (WHERE rh.kind = 'contest') AS rated,
		       COALESCE(MIN(rh.rank) FILTER (WHERE rh.kind = 'contest' AND rh.rank > 0), 0) AS best_rank,
		       COUNT(*) FILTER (WHERE rh.kind = 'contest' AND rh.rank = 1) AS rank1,
		       COUNT(*) FILTER (WHERE rh.kind = 'contest' AND rh.rank BETWEEN 1 AND 3) AS rank3
		FROM users u LEFT JOIN rating_history rh ON rh.user_id = u.id
		WHERE u.id = ? GROUP BY u.id, u.rating`, userID).Scan(&rating).Error; err != nil {
		return err
	}
	stats.RatingCurrent = rating.Current
	stats.RatingPeak = rating.Peak
	stats.RatingMaxGain = rating.MaxGain
	stats.RatedContests = rating.Rated
	stats.ContestBestRank = rating.BestRank
	stats.ContestRank1Count = rating.Rank1
	stats.ContestRank3Count = rating.Rank3
	stats.hasRatedContest = rating.Rated > 0 && rating.BestRank > 0

	var maxAC int64
	if err := db.Raw(`
		SELECT COALESCE(MAX(ac), 0) FROM (
			SELECT COUNT(DISTINCT problem_id) FILTER (WHERE status = 'accepted') AS ac
			FROM submissions
			WHERE user_id = ? AND contest_id IS NOT NULL AND agent_id IS NULL
			GROUP BY contest_id
		) t`, userID).Scan(&maxAC).Error; err != nil {
		return err
	}
	stats.ContestMaxAC = maxAC

	var oi struct{ Partial, Full int64 }
	if err := db.Raw(`
		SELECT COUNT(*) FILTER (WHERE score > 0 AND score < max_score) AS partial,
		       COUNT(*) FILTER (WHERE score > 0 AND score >= max_score) AS full
		FROM (
			SELECT DISTINCT s.contest_id, s.problem_id, s.score, cp.score AS max_score
			FROM submissions s
			JOIN contests c ON c.id = s.contest_id AND c.mode = 'oi'
			JOIN contest_problems cp ON cp.contest_id = s.contest_id AND cp.problem_id = s.problem_id
			WHERE s.user_id = ? AND s.agent_id IS NULL
		) t`, userID).Scan(&oi).Error; err != nil {
		return err
	}
	stats.OIPartialScoreCount = oi.Partial
	stats.ContestFullScoreCount = oi.Full

	var problemAuthor struct{ Created, Public, MaxSubmissions int64 }
	if err := db.Raw(`
		SELECT COUNT(*) AS created, COUNT(*) FILTER (WHERE is_public) AS public,
		       COALESCE(MAX(submit_count), 0) AS max_submissions
		FROM problems WHERE created_by = ?`, userID).Scan(&problemAuthor).Error; err != nil {
		return err
	}
	var maxSolvers int64
	if err := db.Raw(`
		SELECT COALESCE(MAX(cnt), 0) FROM (
			SELECT p.id, COUNT(DISTINCT s.user_id) AS cnt
			FROM problems p
			LEFT JOIN submissions s ON s.problem_id = p.id AND s.status = 'accepted' AND s.agent_id IS NULL
			WHERE p.created_by = ?
			GROUP BY p.id
		) t`, userID).Scan(&maxSolvers).Error; err != nil {
		return err
	}
	var contestAuthor struct{ Created, MaxParticipants int64 }
	if err := db.Raw(`
		SELECT COUNT(*) AS created, COALESCE(MAX(pc), 0) AS max_participants
		FROM contests c
		LEFT JOIN (SELECT contest_id, COUNT(*) AS pc FROM contest_participants GROUP BY contest_id) x
		  ON x.contest_id = c.id
		WHERE c.created_by = ?`, userID).Scan(&contestAuthor).Error; err != nil {
		return err
	}
	stats.ProblemsCreated = problemAuthor.Created
	stats.PublicProblemsCreated = problemAuthor.Public
	stats.ProblemMaxSubmissions = problemAuthor.MaxSubmissions
	stats.ProblemMaxSolvers = maxSolvers
	stats.ContestsCreated = contestAuthor.Created
	stats.ContestMaxParticipants = contestAuthor.MaxParticipants

	var social struct{ Posts, Likes, Followers, Evaluations int64 }
	if err := db.Raw(`
		SELECT
			(SELECT COUNT(*) FROM problem_solution_posts WHERE user_id = ? AND deleted_at IS NULL) AS posts,
			(SELECT COUNT(*) FROM problem_solution_post_likes l JOIN problem_solution_posts p ON p.id = l.post_id
			  WHERE p.user_id = ? AND p.deleted_at IS NULL) AS likes,
			(SELECT COUNT(*) FROM user_follows WHERE followee_id = ?) AS followers,
			(SELECT COUNT(*) FROM user_evaluations WHERE author_user_id = ?) AS evaluations`,
		userID, userID, userID, userID).Scan(&social).Error; err != nil {
		return err
	}
	stats.SolutionPosts = social.Posts
	stats.SolutionLikesReceived = social.Likes
	stats.Followers = social.Followers
	stats.EvaluationsWritten = social.Evaluations

	var learning struct{ Started, Nodes, Paths, Official, Purchased, Recommendations int64 }
	if err := db.Raw(`
		SELECT
			(SELECT COUNT(DISTINCT path_id) FROM user_learning_progress
			  WHERE user_id = ? AND (solved_count > 0 OR status = 'completed')) AS started,
			(SELECT COUNT(*) FROM user_learning_progress WHERE user_id = ? AND status = 'completed') AS nodes,
			(SELECT COUNT(*) FROM (
				SELECT p.id FROM learning_paths p JOIN learning_path_nodes n ON n.path_id = p.id
				LEFT JOIN user_learning_progress up ON up.node_id = n.id AND up.user_id = ?
				GROUP BY p.id HAVING COUNT(n.id) > 0
				  AND COUNT(up.id) FILTER (WHERE up.status = 'completed') = COUNT(n.id)
			) x) AS paths,
			(SELECT COUNT(*) FROM (
				SELECT p.id FROM learning_paths p JOIN learning_path_nodes n ON n.path_id = p.id
				LEFT JOIN user_learning_progress up ON up.node_id = n.id AND up.user_id = ?
				WHERE p.is_official GROUP BY p.id HAVING COUNT(n.id) > 0
				  AND COUNT(up.id) FILTER (WHERE up.status = 'completed') = COUNT(n.id)
			) x) AS official,
			(SELECT COUNT(*) FROM learning_path_purchases WHERE user_id = ?) AS purchased,
			(SELECT COUNT(*) FROM learning_path_recommendations WHERE user_id = ?) AS recommendations`,
		userID, userID, userID, userID, userID, userID).Scan(&learning).Error; err != nil {
		return err
	}
	stats.LearningStarted = learning.Started
	stats.LearningNodesCompleted = learning.Nodes
	stats.LearningPathsCompleted = learning.Paths
	stats.LearningOfficialCompleted = learning.Official
	stats.LearningPurchased = learning.Purchased
	stats.LearningRecommendations = learning.Recommendations

	var cert struct{ Approved, Types int64 }
	if err := db.Raw(`SELECT COUNT(*) AS approved, COUNT(DISTINCT certificate_type_id) AS types FROM certificates WHERE user_id = ? AND status = 'approved'`, userID).Scan(&cert).Error; err != nil {
		return err
	}
	stats.CertificatesApproved = cert.Approved
	stats.CertificateTypes = cert.Types

	var agent struct{ Created, Passed, Attempted, Rating int64 }
	if err := db.Raw(`SELECT COUNT(*) AS created, COALESCE(MAX(passed_count),0) AS passed, COALESCE(MAX(attempted_count),0) AS attempted, COALESCE(MAX(rating),0) AS rating FROM agents WHERE user_id = ?`, userID).Scan(&agent).Error; err != nil {
		return err
	}
	stats.AgentCreated = agent.Created
	stats.AgentPassed = agent.Passed
	stats.AgentAttempted = agent.Attempted
	stats.AgentRating = agent.Rating
	stats.hasAgent = agent.Created > 0

	var economy struct {
		Earned, Spent, Balance, Badges, TitlesOwned, TitlesEquipped, Tasks, Bond int64
	}
	if err := db.Raw(`
		SELECT
			COALESCE((SELECT SUM(amount) FROM coin_transactions WHERE user_id = ? AND type = 'earn' AND amount > 0), 0) AS earned,
			COALESCE((SELECT -SUM(amount) FROM coin_transactions WHERE user_id = ? AND type = 'spend' AND amount < 0), 0) AS spent,
			u.coins AS balance,
			(SELECT COUNT(*) FROM user_badges WHERE user_id = ?) AS badges,
			(SELECT COUNT(*) FROM user_titles WHERE user_id = ? AND purchased_at IS NOT NULL) AS titles_owned,
			(SELECT COUNT(*) FROM user_titles WHERE user_id = ? AND is_equipped) AS titles_equipped,
			(SELECT COUNT(*) FROM user_task_records WHERE user_id = ? AND status = 'completed') AS tasks,
			COALESCE((SELECT bond FROM companion_states WHERE user_id = ?), 0) AS bond
		FROM users u WHERE u.id = ?`,
		userID, userID, userID, userID, userID, userID, userID, userID).Scan(&economy).Error; err != nil {
		return err
	}
	stats.CoinsEarned = economy.Earned
	stats.CoinsSpent = economy.Spent
	stats.CoinBalance = economy.Balance
	stats.BadgesOwned = economy.Badges
	stats.TitlesOwned = economy.TitlesOwned
	stats.TitlesEquipped = economy.TitlesEquipped
	stats.TasksCompleted = economy.Tasks
	stats.CompanionBond = economy.Bond
	return nil
}

func maxLoginStreak(dates []time.Time) int64 {
	if len(dates) == 0 {
		return 0
	}
	var best, current int64
	var prev time.Time
	for _, date := range dates {
		day := date.In(time.Local)
		day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.Local)
		if prev.IsZero() || day.Equal(prev.AddDate(0, 0, 1)) {
			current++
		} else if !day.Equal(prev) {
			current = 1
		}
		if current > best {
			best = current
		}
		prev = day
	}
	return best
}

func (s *UserStats) consumeSubmissions(rows []rawSubmission) {
	stats := s
	daySubmissions := map[string]int64{}
	dayAC := map[string]map[int64]bool{}
	languageProblems := map[string]map[int64]bool{}
	attemptsBeforeAC := map[int64]int64{}
	acSeen := map[int64]bool{}
	firstACAttempts := map[int64]int64{}

	for _, row := range rows {
		stats.SubmissionsTotal++
		stats.MaxCodeLength = max(stats.MaxCodeLength, row.CodeLength)
		stats.StatusCounts[row.Status]++

		local := row.CreatedAt.In(time.Local)
		day := local.Format("2006-01-02")
		daySubmissions[day]++
		if local.Hour() < 5 {
			stats.NightSubmissions++
		} else if local.Hour() < 8 {
			stats.EarlySubmissions++
		}
		if local.Weekday() == time.Saturday || local.Weekday() == time.Sunday {
			stats.WeekendSubmissions++
		}

		if row.Status == "accepted" {
			stats.hasAC = true
			if !acSeen[row.ProblemID] {
				acSeen[row.ProblemID] = true
				firstACAttempts[row.ProblemID] = attemptsBeforeAC[row.ProblemID]
				if dayAC[day] == nil {
					dayAC[day] = map[int64]bool{}
				}
				dayAC[day][row.ProblemID] = true
				if row.Language != "answer" {
					if languageProblems[row.Language] == nil {
						languageProblems[row.Language] = map[int64]bool{}
					}
					languageProblems[row.Language][row.ProblemID] = true
				}
			}
			if row.CodeLength > 0 {
				if stats.MinACCodeLength == 0 || row.CodeLength < stats.MinACCodeLength {
					stats.MinACCodeLength = row.CodeLength
				}
			}
			if row.TimeUsedMS > 0 {
				if stats.FastestACms == 0 || row.TimeUsedMS < stats.FastestACms {
					stats.FastestACms = row.TimeUsedMS
				}
			}
			stats.SlowestACms = max(stats.SlowestACms, row.TimeUsedMS)
			stats.MaxACMemoryKB = max(stats.MaxACMemoryKB, row.MemoryUsedKB)
		} else if !acSeen[row.ProblemID] {
			attemptsBeforeAC[row.ProblemID]++
		}
	}

	for _, count := range daySubmissions {
		stats.MaxSubmissionsDay = max(stats.MaxSubmissionsDay, count)
	}
	for _, problems := range dayAC {
		stats.MaxACDay = max(stats.MaxACDay, int64(len(problems)))
	}
	stats.ActiveSolveDays = int64(len(dayAC))
	stats.AcceptedLanguages = int64(len(languageProblems))
	for lang, problems := range languageProblems {
		stats.LanguageAccepted[lang] = int64(len(problems))
	}
	for _, attempts := range firstACAttempts {
		stats.MaxAttemptsBeforeAC = max(stats.MaxAttemptsBeforeAC, attempts)
	}
}

func (s *UserStats) consumeSolvedProblems(rows []struct {
	ID         int64
	Difficulty int
	IsPublic   bool
	Tags       []byte
	Type       string
}) {
	tags := map[string]bool{}
	for _, row := range rows {
		s.AcceptedProblems++
		if row.IsPublic {
			s.AcceptedPublicProblems++
		}
		if int64(row.Difficulty) > s.MaxSolvedDifficulty {
			s.MaxSolvedDifficulty = int64(row.Difficulty)
		}
		s.SolvedDifficulty[difficultyBucket(row.Difficulty)]++
		s.SolvedType[row.Type]++
		var list []string
		if len(row.Tags) > 0 && json.Unmarshal(row.Tags, &list) == nil {
			for _, tag := range list {
				if tag != "" {
					tags[tag] = true
				}
			}
		}
	}
	s.DistinctSolvedTags = int64(len(tags))
}

func difficultyBucket(difficulty int) string {
	switch {
	case difficulty <= 20:
		return "1-20"
	case difficulty <= 40:
		return "21-40"
	case difficulty <= 60:
		return "41-60"
	case difficulty <= 80:
		return "61-80"
	default:
		return "81-100"
	}
}

func (s *UserStats) Value(m Metric, param string) (int64, bool) {
	switch m {
	case MetricLoginDays:
		return s.LoginDays, true
	case MetricAccountAgeDays:
		return s.AccountAgeDays, true
	case MetricMaxLoginStreak:
		return s.MaxLoginStreak, true
	case MetricHasAvatar:
		return boolValue(s.HasAvatar), true
	case MetricHasBio:
		return boolValue(s.HasBio), true
	case MetricEmailVerified:
		return boolValue(s.EmailVerified), true
	case MetricNightSubmissions:
		return s.NightSubmissions, true
	case MetricEarlySubmissions:
		return s.EarlySubmissions, true
	case MetricWeekendSubmissions:
		return s.WeekendSubmissions, true
	case MetricActivityPoints:
		return s.ActivityPoints, true
	case MetricSubmissionsTotal:
		return s.SubmissionsTotal, true
	case MetricStatusCount:
		return s.StatusCounts[param], true
	case MetricMaxAttemptsBeforeAc:
		return s.MaxAttemptsBeforeAC, true
	case MetricMaxSubmissionsDay:
		return s.MaxSubmissionsDay, true
	case MetricMaxAcDay:
		return s.MaxACDay, true
	case MetricAcceptedProblems:
		return s.AcceptedProblems, true
	case MetricAcceptedPublicProblems:
		return s.AcceptedPublicProblems, true
	case MetricActiveSolveDays:
		return s.ActiveSolveDays, true
	case MetricSolvedDifficulty:
		return s.SolvedDifficulty[param], true
	case MetricMaxSolvedDifficulty:
		return s.MaxSolvedDifficulty, true
	case MetricSolvedType:
		return s.SolvedType[param], true
	case MetricDistinctSolvedTags:
		return s.DistinctSolvedTags, true
	case MetricAcceptedLanguages:
		return s.AcceptedLanguages, true
	case MetricLanguageAccepted:
		return s.LanguageAccepted[param], true
	case MetricMinAcCodeLength:
		return s.MinACCodeLength, s.hasAC && s.MinACCodeLength > 0
	case MetricMaxCodeLength:
		return s.MaxCodeLength, true
	case MetricFastestAcMs:
		return s.FastestACms, s.hasAC && s.FastestACms > 0
	case MetricSlowestAcMs:
		return s.SlowestACms, s.hasAC
	case MetricMaxAcMemoryKb:
		return s.MaxACMemoryKB, s.hasAC
	case MetricContestParticipations:
		return s.ContestParticipations, true
	case MetricContestFinished:
		return s.ContestFinished, true
	case MetricContestModeParticipations:
		return s.ContestModeParticipations[param], true
	case MetricContestBestRank:
		return s.ContestBestRank, s.hasRatedContest
	case MetricContestRank1Count:
		return s.ContestRank1Count, true
	case MetricContestRank3Count:
		return s.ContestRank3Count, true
	case MetricContestMaxAc:
		return s.ContestMaxAC, true
	case MetricOiPartialScoreCount:
		return s.OIPartialScoreCount, true
	case MetricContestFullScoreCount:
		return s.ContestFullScoreCount, true
	case MetricRatingCurrent:
		return s.RatingCurrent, true
	case MetricRatingPeak:
		return s.RatingPeak, true
	case MetricRatingMaxGain:
		return s.RatingMaxGain, true
	case MetricRatedContests:
		return s.RatedContests, true
	case MetricProblemsCreated:
		return s.ProblemsCreated, true
	case MetricPublicProblemsCreated:
		return s.PublicProblemsCreated, true
	case MetricProblemMaxSubmissions:
		return s.ProblemMaxSubmissions, true
	case MetricProblemMaxSolvers:
		return s.ProblemMaxSolvers, true
	case MetricContestsCreated:
		return s.ContestsCreated, true
	case MetricContestMaxParticipants:
		return s.ContestMaxParticipants, true
	case MetricSolutionPosts:
		return s.SolutionPosts, true
	case MetricSolutionLikesReceived:
		return s.SolutionLikesReceived, true
	case MetricFollowers:
		return s.Followers, true
	case MetricEvaluationsWritten:
		return s.EvaluationsWritten, true
	case MetricLearningStarted:
		return s.LearningStarted, true
	case MetricLearningNodesCompleted:
		return s.LearningNodesCompleted, true
	case MetricLearningPathsCompleted:
		return s.LearningPathsCompleted, true
	case MetricLearningOfficialCompleted:
		return s.LearningOfficialCompleted, true
	case MetricLearningPurchased:
		return s.LearningPurchased, true
	case MetricLearningRecommendations:
		return s.LearningRecommendations, true
	case MetricCertificatesApproved:
		return s.CertificatesApproved, true
	case MetricCertificateTypes:
		return s.CertificateTypes, true
	case MetricAgentCreated:
		return s.AgentCreated, true
	case MetricAgentPassed:
		return s.AgentPassed, true
	case MetricAgentAttempted:
		return s.AgentAttempted, true
	case MetricAgentRating:
		return s.AgentRating, s.hasAgent
	case MetricCoinsEarned:
		return s.CoinsEarned, true
	case MetricCoinsSpent:
		return s.CoinsSpent, true
	case MetricCoinBalance:
		return s.CoinBalance, true
	case MetricBadgesOwned:
		return s.BadgesOwned, true
	case MetricTitlesOwned:
		return s.TitlesOwned, true
	case MetricTitlesEquipped:
		return s.TitlesEquipped, true
	case MetricTasksCompleted:
		return s.TasksCompleted, true
	case MetricCompanionBond:
		return s.CompanionBond, true
	default:
		return 0, false
	}
}

func boolValue(v bool) int64 {
	if v {
		return 1
	}
	return 0
}
