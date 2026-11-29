package gamification_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	g "github.com/kaptree/kapoj/apps/server/internal/gamification"
)

func TestAchievementBackfillBatchesAndSkipsTaskTitleSideEffects(t *testing.T) {
	e := newStatsEnv(t)
	p := e.addProblem(t, "backfill-ac", 10, true, []string{"基础"}, "traditional")
	e.addSubmission(t, e.userID, p, "cpp", "accepted", time.Now(), 80, 10, 1024, nil)

	var others []int64
	for _, name := range []string{"backfill-b", "backfill-c"} {
		var id int64
		require.NoError(t, e.db.Raw(`INSERT INTO users (username,nickname,email,password_hash,created_at,updated_at)
			VALUES (?,?,?,?,?,?) RETURNING id`, name, name, name+"@example.com", "x", time.Now(), time.Now()).Scan(&id).Error)
		others = append(others, id)
	}
	e.addSubmission(t, others[0], p, "cpp", "accepted", time.Now(), 80, 10, 1024, nil)

	title, err := e.svc.CreateTitle(context.Background(), adminViewer(e.userID), g.TitleInput{
		Name: "回填不应解锁称号", Color: "#112233",
		UnlockConditionType:   g.TitleUnlockAchievement,
		UnlockConditionConfig: g.TitleUnlockConfig{AchievementCode: "solve.first"},
		IsActive:              boolPtr(true),
	})
	require.NoError(t, err)
	require.NoError(t, e.db.Exec(`UPDATE achievement_backfill_state SET last_user_id=0, completed_at=NULL`).Error)

	e.svc.RunAchievementBackfill(context.Background())

	for _, id := range []int64{e.userID, others[0]} {
		var count int64
		require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_achievements WHERE user_id=? AND achievement_code='solve.first'`, id).Scan(&count).Error)
		assert.EqualValues(t, 1, count, "user %d", id)
	}
	var noACCount int64
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_achievements WHERE user_id=? AND achievement_code='solve.first'`, others[1]).Scan(&noACCount).Error)
	assert.Zero(t, noACCount, "user without AC must not unlock solve.first")
	var completed *time.Time
	require.NoError(t, e.db.Raw(`SELECT completed_at FROM achievement_backfill_state WHERE id=1`).Scan(&completed).Error)
	assert.NotNil(t, completed)

	var titles int64
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_titles WHERE title_id=?`, title.ID).Scan(&titles).Error)
	assert.Zero(t, titles, "backfill must not evaluate titles")

	// Second run is a no-op.
	var before int64
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM coin_transactions WHERE type='earn' AND reason='achievement'`).Scan(&before).Error)
	e.svc.RunAchievementBackfill(context.Background())
	var after int64
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM coin_transactions WHERE type='earn' AND reason='achievement'`).Scan(&after).Error)
	assert.EqualValues(t, before, after)
}

func TestAchievementBackfillResumesFromLastUser(t *testing.T) {
	e := newStatsEnv(t)
	p := e.addProblem(t, "resume-ac", 10, true, nil, "traditional")
	var later int64
	require.NoError(t, e.db.Raw(`INSERT INTO users (username,nickname,email,password_hash,created_at,updated_at)
		VALUES ('resume-later','later','resume-later@example.com','x',?,?) RETURNING id`, time.Now(), time.Now()).Scan(&later).Error)
	e.addSubmission(t, later, p, "cpp", "accepted", time.Now(), 80, 10, 1024, nil)
	require.NoError(t, e.db.Exec(`UPDATE achievement_backfill_state SET last_user_id=?, completed_at=NULL`, e.userID).Error)

	e.svc.RunAchievementBackfill(context.Background())

	var count int64
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_achievements WHERE user_id=? AND achievement_code='solve.first'`, later).Scan(&count).Error)
	assert.EqualValues(t, 1, count)
	require.NoError(t, e.db.Raw(`SELECT COUNT(*) FROM user_achievements WHERE user_id=? AND achievement_code='solve.first'`, e.userID).Scan(&count).Error)
	assert.Zero(t, count, "resume starts after the persisted last_user_id")
}
