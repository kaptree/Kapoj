package gamification

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

const (
	achievementBackfillBatchSize = 100
	achievementBackfillLockKey   = int64(0x4b41504f4a414348) // "KAPOJACH"
)

// RunAchievementBackfill 对历史用户运行一次成就补算。只评估成就，不执行任务
// 或称号评估；进度写入 achievement_backfill_state，失败后可从断点继续。
func (s *Service) RunAchievementBackfill(ctx context.Context) {
	err := s.repo.db.WithContext(ctx).Connection(func(db *gorm.DB) error {
		var locked bool
		if err := db.Raw(`SELECT pg_try_advisory_lock(?)`, achievementBackfillLockKey).Scan(&locked).Error; err != nil {
			return err
		}
		if !locked {
			return nil
		}
		defer func() { _ = db.Exec(`SELECT pg_advisory_unlock(?)`, achievementBackfillLockKey).Error }()

		state, err := s.loadBackfillState(ctx, db)
		if err != nil {
			return err
		}
		if state.CompletedAt != nil {
			return nil
		}
		for {
			done, err := s.backfillBatch(ctx, db, state)
			if err != nil {
				return err
			}
			if done {
				now := time.Now()
				return db.Model(&AchievementBackfillState{}).Where("id = 1").
					Updates(map[string]any{"completed_at": now, "updated_at": now}).Error
			}
		}
	})
	if err != nil && ctx.Err() == nil {
		slog.Warn("achievement backfill failed; will resume on next start", "err", err)
	}
}

func (s *Service) loadBackfillState(ctx context.Context, db *gorm.DB) (*AchievementBackfillState, error) {
	var state AchievementBackfillState
	err := db.WithContext(ctx).First(&state, 1).Error
	if err == nil {
		return &state, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	state = AchievementBackfillState{ID: 1, UpdatedAt: time.Now()}
	if err := db.WithContext(ctx).Create(&state).Error; err != nil {
		return nil, err
	}
	return &state, nil
}

func (s *Service) backfillBatch(ctx context.Context, db *gorm.DB, state *AchievementBackfillState) (bool, error) {
	var ids []int64
	if err := db.WithContext(ctx).Raw(
		`SELECT id FROM users WHERE id > ? ORDER BY id LIMIT ?`,
		state.LastUserID, achievementBackfillBatchSize,
	).Scan(&ids).Error; err != nil {
		return false, err
	}
	if len(ids) == 0 {
		return true, nil
	}
	for _, id := range ids {
		if _, err := s.evaluateAchievements(ctx, id); err != nil {
			return false, err
		}
	}
	state.LastUserID = ids[len(ids)-1]
	state.UpdatedAt = time.Now()
	if err := db.WithContext(ctx).Model(&AchievementBackfillState{}).Where("id = 1").
		Updates(map[string]any{"last_user_id": state.LastUserID, "updated_at": state.UpdatedAt}).Error; err != nil {
		return false, err
	}
	return false, nil
}
