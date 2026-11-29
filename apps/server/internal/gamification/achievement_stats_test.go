package gamification_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	g "github.com/kaptree/kapoj/apps/server/internal/gamification"
	"github.com/kaptree/kapoj/apps/server/internal/testutil"
)

type statsEnv struct {
	svc    *g.Service
	db     *gorm.DB
	userID int64
}

func newStatsEnv(t *testing.T) *statsEnv {
	t.Helper()
	db := testutil.PG(t)
	now := time.Now()
	var id int64
	require.NoError(t, db.Raw(`
		INSERT INTO users (username, nickname, email, password_hash, avatar_key, bio, email_verified_at, created_at, updated_at)
		VALUES ('stats-user', '统计用户', 'stats@example.com', 'x', 'avatar.png', 'hello', ?, ?, ?)
		RETURNING id`, now.Add(-time.Hour), now.AddDate(0, 0, -10), now).Scan(&id).Error)
	return &statsEnv{svc: g.NewService(g.NewRepository(db)), db: db, userID: id}
}

func (e *statsEnv) addProblem(t *testing.T, slug string, difficulty int, public bool, tags []string, typ string) int64 {
	t.Helper()
	raw, err := json.Marshal(tags)
	require.NoError(t, err)
	var id int64
	require.NoError(t, e.db.Raw(`
		INSERT INTO problems (title, slug, type, tags_json, difficulty, is_public, created_at, updated_at)
		VALUES (?, ?, ?, ?::jsonb, ?, ?, now(), now())
		RETURNING id`, slug, slug, typ, string(raw), difficulty, public).Scan(&id).Error)
	return id
}

func (e *statsEnv) addSubmission(t *testing.T, userID, problemID int64, lang, status string,
	created time.Time, codeLen, timeMS, memoryKB int, agentID *int64,
) {
	t.Helper()
	require.NoError(t, e.db.Exec(`
		INSERT INTO submissions (user_id, problem_id, language, code, status, created_at, code_length, time_used_ms, memory_used_kb, agent_id)
		VALUES (?, ?, ?, 'code', ?, ?, ?, ?, ?, ?)`,
		userID, problemID, lang, status, created, codeLen, timeMS, memoryKB, agentID,
	).Error)
}

func lastSaturday(now time.Time) time.Time {
	delta := (int(now.Weekday()) + 1) % 7
	if delta == 0 {
		delta = 7
	}
	return now.AddDate(0, 0, -delta)
}

func TestBuildUserStatsCore(t *testing.T) {
	e := newStatsEnv(t)
	now := time.Now()
	day := func(offset int) time.Time {
		y, m, d := now.Date()
		return time.Date(y, m, d, 12, 0, 0, 0, now.Location()).AddDate(0, 0, offset)
	}
	for _, offset := range []int{0, -1, -2, -10} {
		require.NoError(t, e.db.Exec(
			`INSERT INTO user_login_days (user_id, login_date, created_at) VALUES (?, ?, ?)`,
			e.userID, day(offset).Format("2006-01-02"), day(offset),
		).Error)
	}
	require.NoError(t, e.db.Exec(
		`INSERT INTO activity_logs (user_id, action, points, ref_type, ref_id, created_at)
		 VALUES (?, 'submission', 50, 'submission', 1, ?), (?, 'signin', 60, 'signin', 1, ?)`,
		e.userID, now, e.userID, now,
	).Error)

	p1 := e.addProblem(t, "p-easy", 10, true, []string{"基础", "排序"}, "traditional")
	p2 := e.addProblem(t, "p-medium", 30, true, []string{"基础"}, "traditional")
	p3 := e.addProblem(t, "p-hard", 50, false, []string{"数据结构"}, "traditional")
	p4 := e.addProblem(t, "p-expert", 90, true, []string{"图论"}, "special")

	night := time.Date(now.Year(), now.Month(), now.Day(), 2, 0, 0, 0, now.Location())
	early := time.Date(now.Year(), now.Month(), now.Day(), 6, 0, 0, 0, now.Location())
	e.addSubmission(t, e.userID, p1, "cpp", "wrong_answer", night, 100, 0, 0, nil)
	e.addSubmission(t, e.userID, p1, "cpp", "wrong_answer", night.Add(time.Minute), 100, 0, 0, nil)
	e.addSubmission(t, e.userID, p1, "cpp", "accepted", early, 80, 50, 1024, nil)
	e.addSubmission(t, e.userID, p2, "python3", "accepted", day(0), 300, 200, 2048, nil)
	e.addSubmission(t, e.userID, p3, "c", "accepted", lastSaturday(now), 40, 5, 512, nil)
	e.addSubmission(t, e.userID, p4, "java", "time_limit_exceeded", day(0), 120, 0, 0, nil)
	e.addSubmission(t, e.userID, p4, "java", "memory_limit_exceeded", day(0), 120, 0, 0, nil)
	e.addSubmission(t, e.userID, p4, "java", "accepted", day(0), 100, 10000, 262144, nil)

	agentID := int64(999)
	e.addSubmission(t, e.userID, p1, "go", "accepted", day(0), 1, 1, 1, &agentID)

	stats, err := g.BuildUserStatsForTest(e.svc, context.Background(), e.userID)
	require.NoError(t, err)

	assert.EqualValues(t, 10, stats.AccountAgeDays)
	assert.EqualValues(t, 4, stats.LoginDays)
	assert.EqualValues(t, 3, stats.MaxLoginStreak)
	assert.True(t, stats.HasAvatar)
	assert.True(t, stats.HasBio)
	assert.True(t, stats.EmailVerified)
	assert.EqualValues(t, 110, stats.ActivityPoints)
	assert.EqualValues(t, 1, stats.NightSubmissions)
	assert.EqualValues(t, 1, stats.EarlySubmissions)
	assert.EqualValues(t, 1, stats.WeekendSubmissions)

	assert.EqualValues(t, 8, stats.SubmissionsTotal)
	assert.EqualValues(t, 2, stats.StatusCounts["wrong_answer"])
	assert.EqualValues(t, 1, stats.StatusCounts["time_limit_exceeded"])
	assert.EqualValues(t, 1, stats.StatusCounts["memory_limit_exceeded"])
	assert.EqualValues(t, 4, stats.StatusCounts["accepted"])
	assert.EqualValues(t, 2, stats.MaxAttemptsBeforeAC)
	assert.EqualValues(t, 8, stats.MaxSubmissionsDay)
	assert.EqualValues(t, 3, stats.MaxACDay)

	assert.EqualValues(t, 4, stats.AcceptedProblems)
	assert.EqualValues(t, 3, stats.AcceptedPublicProblems)
	assert.EqualValues(t, 2, stats.ActiveSolveDays)
	assert.EqualValues(t, 1, stats.SolvedDifficulty["1-20"])
	assert.EqualValues(t, 1, stats.SolvedDifficulty["21-40"])
	assert.EqualValues(t, 1, stats.SolvedDifficulty["41-60"])
	assert.EqualValues(t, 1, stats.SolvedDifficulty["81-100"])
	assert.EqualValues(t, 90, stats.MaxSolvedDifficulty)
	assert.EqualValues(t, 1, stats.SolvedType["special"])
	assert.EqualValues(t, 3, stats.SolvedType["traditional"])
	assert.EqualValues(t, 4, stats.DistinctSolvedTags)

	assert.EqualValues(t, 4, stats.AcceptedLanguages)
	assert.EqualValues(t, 1, stats.LanguageAccepted["cpp"])
	assert.EqualValues(t, 1, stats.LanguageAccepted["python3"])
	assert.EqualValues(t, 1, stats.LanguageAccepted["c"])
	assert.EqualValues(t, 1, stats.LanguageAccepted["java"])
	assert.EqualValues(t, 40, stats.MinACCodeLength)
	assert.EqualValues(t, 300, stats.MaxCodeLength)
	assert.EqualValues(t, 5, stats.FastestACms)
	assert.EqualValues(t, 10000, stats.SlowestACms)
	assert.EqualValues(t, 262144, stats.MaxACMemoryKB)

	assert.EqualValues(t, 4, mustValue(t, stats, g.MetricAcceptedProblems, ""))
	assert.EqualValues(t, 2, mustValue(t, stats, g.MetricMaxAttemptsBeforeAc, ""))
	assert.EqualValues(t, 1, mustValue(t, stats, g.MetricLanguageAccepted, "java"))
	assert.EqualValues(t, 2, mustValue(t, stats, g.MetricStatusCount, "wrong_answer"))
	assert.EqualValues(t, 40, mustValue(t, stats, g.MetricMinAcCodeLength, ""))
}

func TestBuildUserStatsNoDataLTE(t *testing.T) {
	e := newStatsEnv(t)
	stats, err := g.BuildUserStatsForTest(e.svc, context.Background(), e.userID)
	require.NoError(t, err)

	_, ok := stats.Value(g.MetricMinAcCodeLength, "")
	assert.False(t, ok)
	_, ok = stats.Value(g.MetricFastestAcMs, "")
	assert.False(t, ok)
	value, ok := stats.Value(g.MetricSubmissionsTotal, "")
	assert.True(t, ok)
	assert.Zero(t, value)
}

func mustValue(t *testing.T, stats *g.UserStats, m g.Metric, param string) int64 {
	t.Helper()
	v, ok := stats.Value(m, param)
	require.True(t, ok, "%s(%s)", m, param)
	return v
}
