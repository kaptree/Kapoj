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

	hasAC bool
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
		SELECT p.id, p.difficulty, p.is_public, p.tags_json, p.type
		FROM problems p
		JOIN (SELECT DISTINCT problem_id FROM submissions
		      WHERE user_id = ? AND status = 'accepted' AND agent_id IS NULL) s
		  ON s.problem_id = p.id`, userID).Scan(&solved).Error; err != nil {
		return nil, err
	}
	stats.consumeSolvedProblems(solved)

	return stats, nil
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
