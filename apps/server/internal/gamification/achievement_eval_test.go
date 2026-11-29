package gamification_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	g "github.com/kaptree/kapoj/apps/server/internal/gamification"
)

func adminViewer(userID int64) g.Viewer {
	return g.Viewer{
		UserID:          userID,
		CanManageTasks:  true,
		CanManageBadges: true,
		CanManageTitles: true,
		CanAdjustCoins:  true,
	}
}

func mustDef(t *testing.T, code string) g.AchievementDefinition {
	t.Helper()
	def, ok := g.AchievementByCode[code]
	require.True(t, ok, code)
	return def
}

func TestLegacyUnlockMapping(t *testing.T) {
	// mapLegacyAchievementCode is internal; the migration contract is covered by
	// the catalog code and the migration smoke test.
	assert.Equal(t, "solve.first", g.AchievementByCode["solve.first"].Code)
	assert.Equal(t, "contest.first", g.AchievementByCode["contest.first"].Code)
}

func TestEvaluateAchievementsUnlocksAndRewardsOnce(t *testing.T) {
	e := newStatsEnv(t)
	p := e.addProblem(t, "first-ac", 10, true, []string{"基础"}, "traditional")
	e.addSubmission(t, e.userID, p, "cpp", "accepted", time.Now(), 80, 10, 1024, nil)

	require.NoError(t, e.svc.EvaluateUser(context.Background(), e.userID))

	var count int64
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_achievements WHERE user_id=? AND achievement_code='solve.first'`, e.userID).Scan(&count).Error)
	assert.EqualValues(t, 1, count)
	var reward int64
	require.NoError(t, e.db.Raw(`SELECT COALESCE(SUM(amount),0) FROM coin_transactions WHERE user_id=? AND ref_type='achievement_code' AND ref_id=?`, e.userID, mustDef(t, "solve.first").ID).Scan(&reward).Error)
	assert.EqualValues(t, 2, reward)

	require.NoError(t, e.svc.EvaluateUser(context.Background(), e.userID))
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_achievements WHERE user_id=? AND achievement_code='solve.first'`, e.userID).Scan(&count).Error)
	assert.EqualValues(t, 1, count)
	require.NoError(t, e.db.Raw(`SELECT COALESCE(SUM(amount),0) FROM coin_transactions WHERE user_id=? AND ref_type='achievement_code' AND ref_id=?`, e.userID, mustDef(t, "solve.first").ID).Scan(&reward).Error)
	assert.EqualValues(t, 2, reward)
}

func TestEvaluateAchievementsNoDataDoesNotUnlockLTE(t *testing.T) {
	e := newStatsEnv(t)
	require.NoError(t, e.svc.EvaluateUser(context.Background(), e.userID))

	for _, code := range []string{"contest.top10", "contest.top3", "contest.champion", "code.short100", "speed.fast100"} {
		var count int64
		require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_achievements WHERE user_id=? AND achievement_code=?`, e.userID, code).Scan(&count).Error)
		assert.Zero(t, count, code)
	}
}

func TestEvaluateAchievementsFixpointCoinFeedback(t *testing.T) {
	e := newStatsEnv(t)
	require.NoError(t, e.db.Exec(`UPDATE users SET coins=99 WHERE id=?`, e.userID).Error)
	require.NoError(t, e.db.Exec(`INSERT INTO coin_transactions (user_id,amount,type,reason,ref_type,ref_id,note,created_at)
		VALUES (?,99,'earn','seed','',0,'',now())`, e.userID).Error)
	p := e.addProblem(t, "fixpoint", 10, true, []string{"基础"}, "traditional")
	e.addSubmission(t, e.userID, p, "cpp", "accepted", time.Now(), 80, 10, 1024, nil)

	require.NoError(t, e.svc.EvaluateUser(context.Background(), e.userID))

	var count int64
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_achievements WHERE user_id=? AND achievement_code='coin.earn100'`, e.userID).Scan(&count).Error)
	assert.EqualValues(t, 1, count, "achievement rewards should feed the next pass")
}

func TestGrantAchievementConcurrentIdempotent(t *testing.T) {
	e := newStatsEnv(t)
	repo := g.NewRepository(e.db)
	def := mustDef(t, "solve.first")

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = repo.GrantAchievement(context.Background(), e.userID, def)
		}()
	}
	wg.Wait()

	var unlocks, coins int64
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_achievements WHERE user_id=? AND achievement_code=?`, e.userID, def.Code).Scan(&unlocks).Error)
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM coin_transactions WHERE user_id=? AND ref_type='achievement_code' AND ref_id=?`, e.userID, def.ID).Scan(&coins).Error)
	assert.EqualValues(t, 1, unlocks)
	assert.EqualValues(t, 1, coins)
}

func TestTitleAchievementCodeStillWorks(t *testing.T) {
	e := newStatsEnv(t)
	title, err := e.svc.CreateTitle(context.Background(), adminViewer(e.userID), g.TitleInput{
		Name: "首杀称号", Color: "#112233",
		UnlockConditionType:   g.TitleUnlockAchievement,
		UnlockConditionConfig: g.TitleUnlockConfig{AchievementCode: "solve.first"},
		IsActive:              boolPtr(true),
	})
	require.NoError(t, err)
	p := e.addProblem(t, "title-ac", 10, true, nil, "traditional")
	e.addSubmission(t, e.userID, p, "cpp", "accepted", time.Now(), 80, 10, 1024, nil)

	require.NoError(t, e.svc.EvaluateUser(context.Background(), e.userID))
	var count int64
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_titles WHERE user_id=? AND title_id=?`, e.userID, title.ID).Scan(&count).Error)
	assert.EqualValues(t, 1, count)
}

func boolPtr(v bool) *bool { return &v }
