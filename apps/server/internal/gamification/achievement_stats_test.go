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
	var agent any
	if agentID != nil {
		agent = *agentID
	}
	require.NoError(t, e.db.Exec(`
		INSERT INTO submissions (user_id, problem_id, language, code, status, created_at, code_length, time_used_ms, memory_used_kb, agent_id)
		VALUES (?, ?, ?, 'code', ?, ?, ?, ?, ?, ?)`,
		userID, problemID, lang, status, created, codeLen, timeMS, memoryKB, agent,
	).Error)
}

func lastSaturday(now time.Time) time.Time {
	delta := (int(now.Weekday()) + 1) % 7
	if delta == 0 {
		delta = 7
	}
	return time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location()).AddDate(0, 0, -delta)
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
	assert.EqualValues(t, 2, stats.NightSubmissions)
	assert.EqualValues(t, 1, stats.EarlySubmissions)
	// day(0) is always "today", so all submissions except lastSaturday share its
	// weekday; the expected weekend count depends on the test run date.
	weekend := int64(1)
	if now.Weekday() == time.Saturday || now.Weekday() == time.Sunday {
		weekend = 8
	}
	assert.EqualValues(t, weekend, stats.WeekendSubmissions)

	assert.EqualValues(t, 8, stats.SubmissionsTotal)
	assert.EqualValues(t, 2, stats.StatusCounts["wrong_answer"])
	assert.EqualValues(t, 1, stats.StatusCounts["time_limit_exceeded"])
	assert.EqualValues(t, 1, stats.StatusCounts["memory_limit_exceeded"])
	assert.EqualValues(t, 4, stats.StatusCounts["accepted"])
	assert.EqualValues(t, 2, stats.MaxAttemptsBeforeAC)
	assert.EqualValues(t, 7, stats.MaxSubmissionsDay)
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

func TestBuildUserStatsActivityAndAgentExclusion(t *testing.T) {
	e := newStatsEnv(t)
	now := time.Now()

	// Additional users for solvers/followers/likes.
	var otherIDs []int64
	for i, name := range []string{"other-a", "other-b", "other-c"} {
		var id int64
		require.NoError(t, e.db.Raw(`INSERT INTO users (username,nickname,email,password_hash,created_at,updated_at) VALUES (?,?,?,?,?,?) RETURNING id`,
			name, name, name+"@example.com", "x", now, now).Scan(&id).Error)
		otherIDs = append(otherIDs, id)
		_ = i
	}

	// Contests: two ICPC, one OI; two finished, one running.
	var contestIDs []int64
	for i, mode := range []string{"icpc", "icpc", "oi"} {
		end := now.Add(-time.Hour)
		if i == 2 {
			end = now.Add(time.Hour)
		}
		var id int64
		require.NoError(t, e.db.Raw(`INSERT INTO contests (title,description_md,start_time,end_time,mode,is_rated,is_public,created_by,created_at,updated_at)
			VALUES (?,?,?,?,?,?,?,?,?,?) RETURNING id`, "c"+mode, "", now.Add(-2*time.Hour), end, mode, true, true, e.userID, now, now).Scan(&id).Error)
		contestIDs = append(contestIDs, id)
		require.NoError(t, e.db.Exec(`INSERT INTO contest_participants (contest_id,user_id,register_time) VALUES (?,?,?)`, id, e.userID, now).Error)
	}

	p := e.addProblem(t, "authored-problem", 80, true, []string{"图论"}, "traditional")
	require.NoError(t, e.db.Exec(`UPDATE problems SET created_by=?, submit_count=10, accept_count=3 WHERE id=?`, e.userID, p).Error)
	p2 := e.addProblem(t, "authored-problem-2", 40, false, []string{"基础"}, "traditional")
	require.NoError(t, e.db.Exec(`UPDATE problems SET created_by=? WHERE id=?`, e.userID, p2).Error)
	for _, other := range otherIDs {
		e.addSubmission(t, other, p, "cpp", "accepted", now, 50, 10, 100, nil)
	}

	// Rated history: ranks 1, 3, 8.
	require.NoError(t, e.db.Exec(`INSERT INTO rating_history (user_id,contest_id,kind,rank,rating_before,rating_after,created_at)
		VALUES (?,?, 'contest',1,1500,1580,?),(?,?, 'contest',3,1580,1600,?),(?,?, 'contest',8,1600,1590,?)`,
		e.userID, contestIDs[0], now.Add(-3*time.Hour),
		e.userID, contestIDs[1], now.Add(-2*time.Hour),
		e.userID, contestIDs[2], now.Add(-time.Hour)).Error)
	require.NoError(t, e.db.Exec(`UPDATE users SET rating=1590, coins=200 WHERE id=?`, e.userID).Error)

	// Contest problem/submission for max AC + OI partial/full.
	require.NoError(t, e.db.Exec(`INSERT INTO contest_problems (contest_id,problem_id,display_id,sort_order,score) VALUES (?,?,?,?,100)`,
		contestIDs[0], p, "A", 1).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO contest_problems (contest_id,problem_id,display_id,sort_order,score) VALUES (?,?,?,?,100)`,
		contestIDs[2], p, "A", 1).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO submissions (user_id,problem_id,contest_id,language,code,status,score,created_at)
		VALUES (?,?,?,?,?,?,?,?)`, e.userID, p, contestIDs[0], "cpp", "x", "accepted", 100, now).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO submissions (user_id,problem_id,contest_id,language,code,status,score,created_at)
		VALUES (?,?,?,?,?,?,?,?)`, e.userID, p, contestIDs[2], "cpp", "x", "accepted", 40, now).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO submissions (user_id,problem_id,contest_id,language,code,status,score,created_at)
		VALUES (?,?,?,?,?,?,?,?)`, e.userID, p, contestIDs[2], "cpp", "x", "accepted", 100, now).Error)

	// Social: 2 solution posts, 2 likes, 2 followers, 1 evaluation.
	var postID int64
	require.NoError(t, e.db.Raw(`INSERT INTO problem_solution_posts (problem_id,user_id,title,content_md,created_at,updated_at)
		VALUES (?,?,?,?,?,?) RETURNING id`, p, e.userID, "t", "c", now, now).Scan(&postID).Error)
	err := e.db.Exec(`INSERT INTO problem_solution_posts (problem_id,user_id,title,content_md,created_at,updated_at)
		VALUES (?,?,?,?,?,?)`, p2, e.userID, "t2", "c2", now, now).Error
	require.NoError(t, err)
	for _, other := range otherIDs[:2] {
		require.NoError(t, e.db.Exec(`INSERT INTO problem_solution_post_likes (user_id,post_id,created_at) VALUES (?,?,?)`, other, postID, now).Error)
		require.NoError(t, e.db.Exec(`INSERT INTO user_follows (follower_id,followee_id,created_at) VALUES (?,?,?)`, other, e.userID, now).Error)
	}
	require.NoError(t, e.db.Exec(`INSERT INTO user_evaluations (target_user_id,author_user_id,content,created_at,updated_at) VALUES (?,?,?,?,?)`,
		otherIDs[0], e.userID, "nice", now, now).Error)

	// Learning: path1 fully completed official, path2 partially active, both purchased/recommended.
	var path1, path2 int64
	require.NoError(t, e.db.Raw(`INSERT INTO learning_paths (title,description_md,cover_url,is_official,is_public,is_active,created_by,sort_order,created_at,updated_at)
		VALUES ('p1','','',true,true,true,?,0,?,?) RETURNING id`, e.userID, now, now).Scan(&path1).Error)
	require.NoError(t, e.db.Raw(`INSERT INTO learning_paths (title,description_md,cover_url,is_official,is_public,is_active,created_by,sort_order,created_at,updated_at)
		VALUES ('p2','','',false,true,true,?,0,?,?) RETURNING id`, e.userID, now, now).Scan(&path2).Error)
	var n1, n2, n3 int64
	require.NoError(t, e.db.Raw(`INSERT INTO learning_path_nodes (path_id,parent_id,title,description_md,problem_ids_json,sort_order,required_count,created_at,updated_at)
		VALUES (?,NULL,'n1','','[]',0,1,?,?) RETURNING id`, path1, now, now).Scan(&n1).Error)
	require.NoError(t, e.db.Raw(`INSERT INTO learning_path_nodes (path_id,parent_id,title,description_md,problem_ids_json,sort_order,required_count,created_at,updated_at)
		VALUES (?,NULL,'n2','','[]',1,1,?,?) RETURNING id`, path1, now, now).Scan(&n2).Error)
	require.NoError(t, e.db.Raw(`INSERT INTO learning_path_nodes (path_id,parent_id,title,description_md,problem_ids_json,sort_order,required_count,created_at,updated_at)
		VALUES (?,NULL,'n3','','[]',0,1,?,?) RETURNING id`, path2, now, now).Scan(&n3).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO user_learning_progress (user_id,path_id,node_id,status,solved_count,completed_at,updated_at) VALUES
		(?,?,?, 'completed',1,?,?),(?,?,?, 'completed',1,?,?),(?,?,?, 'active',0,NULL,?)`,
		e.userID, path1, n1, now, now, e.userID, path1, n2, now, now, e.userID, path2, n3, now).Error)
	require.NoError(t, e.db.Exec(`UPDATE user_learning_progress SET solved_count=1 WHERE user_id=? AND path_id=?`, e.userID, path2).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO learning_path_purchases (user_id,path_id,price_paid,created_at) VALUES (?,?,?,?)`, e.userID, path2, 10, now).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO learning_path_recommendations (user_id,path_id,created_at) VALUES (?,?,?)`, e.userID, path1, now).Error)

	// Certificates: 2 approved, 2 types.
	var ct1, ct2 int64
	require.NoError(t, e.db.Raw(`INSERT INTO certificate_types (name,description,is_active,sort_order,created_at,updated_at) VALUES ('t1','',true,0,?,?) RETURNING id`, now, now).Scan(&ct1).Error)
	require.NoError(t, e.db.Raw(`INSERT INTO certificate_types (name,description,is_active,sort_order,created_at,updated_at) VALUES ('t2','',true,1,?,?) RETURNING id`, now, now).Scan(&ct2).Error)
	for _, ct := range []int64{ct1, ct2} {
		require.NoError(t, e.db.Exec(`INSERT INTO certificates (user_id,certificate_type_id,certificate_type_name,level,image_key,image_content_type,status,submitted_at,created_at,updated_at)
			VALUES (?,?,?,?,?,?, 'approved',?,?,?)`, e.userID, ct, "t", "A", "k", "image/png", now, now, now).Error)
	}

	// Agent and economy/companion.
	require.NoError(t, e.db.Exec(`INSERT INTO agents (user_id,name,model_name,model_intro,status,rating,passed_count,attempted_count,avg_solve_time_ms,created_at,updated_at)
		VALUES (?,?,?,?, 'active',1700,12,20,1000,?,?)`, e.userID, "agent", "m", "", now, now).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO coin_transactions (user_id,amount,type,reason,ref_type,ref_id,note,created_at) VALUES
		(?,120,'earn','test','',0,'',?),(?,-50,'spend','test','',0,'',?)`, e.userID, now, e.userID, now).Error)
	var badgeID int64
	require.NoError(t, e.db.Raw(`INSERT INTO badges (name,description,image_url,price_coins,category,is_limited,stock,sort_order,is_active,created_at,updated_at)
		VALUES ('b','','',0,'其他',false,0,0,true,?,?) RETURNING id`, now, now).Scan(&badgeID).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO user_badges (user_id,badge_id,is_equipped,purchased_at) VALUES (?,?,false,?)`, e.userID, badgeID, now).Error)
	var titleID int64
	require.NoError(t, e.db.Raw(`INSERT INTO titles (name,color,unlock_condition_type,unlock_condition_json,price_coins,sort_order,is_active,created_at,updated_at)
		VALUES ('t','#ffffff','rating','{}',0,0,true,?,?) RETURNING id`, now, now).Scan(&titleID).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO user_titles (user_id,title_id,is_equipped,unlocked_at,purchased_at) VALUES (?,?,?,?,?)`, e.userID, titleID, true, now, now).Error)
	var taskID int64
	require.NoError(t, e.db.Raw(`INSERT INTO tasks (title,description_md,problem_ids_json,reward_coins,start_time,end_time,is_active,created_by,created_at,updated_at)
		VALUES ('task','','[]',0,?,?,true,?,?,?) RETURNING id`, now.Add(-time.Hour), now.Add(time.Hour), e.userID, now, now).Scan(&taskID).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO user_task_records (user_id,task_id,status,claimed_at,completed_at) VALUES (?,?, 'completed',?,?)`, e.userID, taskID, now, now).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO companion_states (user_id,bond,level,daily_gain,daily_date,activity_level,dock_enabled,public_profile,equipped_skin,unlocked_skins_json,last_pet_date,created_at,updated_at,personality_prompt,ai_dialogue_enabled,ai_daily_count,ai_daily_date)
		VALUES (?,600,3,0,'', 'normal',true,false,'','[]','',?,?, '',true,0,'')`, e.userID, now, now).Error)

	// Agent submission must not affect human code/speed/AC metrics.
	agentID := int64(1)
	e.addSubmission(t, e.userID, p, "go", "accepted", now, 1, 1, 1, &agentID)

	stats, err := g.BuildUserStatsForTest(e.svc, context.Background(), e.userID)
	require.NoError(t, err)

	assert.EqualValues(t, 3, stats.ContestParticipations)
	assert.EqualValues(t, 2, stats.ContestFinished)
	assert.EqualValues(t, 2, stats.ContestModeParticipations["icpc"])
	assert.EqualValues(t, 1, stats.ContestModeParticipations["oi"])
	assert.EqualValues(t, 1, stats.ContestBestRank)
	assert.EqualValues(t, 1, stats.ContestRank1Count)
	assert.EqualValues(t, 2, stats.ContestRank3Count)
	assert.EqualValues(t, 1, stats.ContestMaxAC)
	assert.EqualValues(t, 1, stats.OIPartialScoreCount)
	assert.EqualValues(t, 1, stats.ContestFullScoreCount)
	assert.EqualValues(t, 1590, stats.RatingCurrent)
	assert.EqualValues(t, 1600, stats.RatingPeak)
	assert.EqualValues(t, 80, stats.RatingMaxGain)
	assert.EqualValues(t, 3, stats.RatedContests)
	assert.EqualValues(t, 2, stats.ProblemsCreated)
	assert.EqualValues(t, 1, stats.PublicProblemsCreated)
	assert.EqualValues(t, 10, stats.ProblemMaxSubmissions)
	assert.EqualValues(t, 4, stats.ProblemMaxSolvers)
	assert.EqualValues(t, 3, stats.ContestsCreated)
	assert.EqualValues(t, 1, stats.ContestMaxParticipants)
	assert.EqualValues(t, 2, stats.SolutionPosts)
	assert.EqualValues(t, 2, stats.SolutionLikesReceived)
	assert.EqualValues(t, 2, stats.Followers)
	assert.EqualValues(t, 1, stats.EvaluationsWritten)
	assert.EqualValues(t, 2, stats.LearningStarted)
	assert.EqualValues(t, 2, stats.LearningNodesCompleted)
	assert.EqualValues(t, 1, stats.LearningPathsCompleted)
	assert.EqualValues(t, 1, stats.LearningOfficialCompleted)
	assert.EqualValues(t, 1, stats.LearningPurchased)
	assert.EqualValues(t, 1, stats.LearningRecommendations)
	assert.EqualValues(t, 2, stats.CertificatesApproved)
	assert.EqualValues(t, 2, stats.CertificateTypes)
	assert.EqualValues(t, 1, stats.AgentCreated)
	assert.EqualValues(t, 12, stats.AgentPassed)
	assert.EqualValues(t, 20, stats.AgentAttempted)
	assert.EqualValues(t, 1700, stats.AgentRating)
	assert.EqualValues(t, 120, stats.CoinsEarned)
	assert.EqualValues(t, 50, stats.CoinsSpent)
	assert.EqualValues(t, 200, stats.CoinBalance)
	assert.EqualValues(t, 1, stats.BadgesOwned)
	assert.EqualValues(t, 1, stats.TitlesOwned)
	assert.EqualValues(t, 1, stats.TitlesEquipped)
	assert.EqualValues(t, 1, stats.TasksCompleted)
	assert.EqualValues(t, 600, stats.CompanionBond)

	// Human metrics must ignore the Agent's 1-byte / 1ms / 1KB submission.
	assert.EqualValues(t, 0, stats.MaxCodeLength)
	assert.EqualValues(t, 1, stats.AcceptedLanguages)
	_, ok := stats.Value(g.MetricContestBestRank, "")
	assert.True(t, ok)
	assert.EqualValues(t, 1, mustValue(t, stats, g.MetricContestBestRank, ""))
	assert.EqualValues(t, 4, mustValue(t, stats, g.MetricProblemMaxSolvers, ""))
}
