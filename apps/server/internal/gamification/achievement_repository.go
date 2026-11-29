package gamification

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UnlockedAchievementCodes 返回用户已解锁的成就 code 与解锁时间。
func (r *Repository) UnlockedAchievementCodes(ctx context.Context, userID int64) (map[string]time.Time, error) {
	var rows []UserAchievement
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		return nil, err
	}
	unlocked := make(map[string]time.Time, len(rows))
	for _, row := range rows {
		unlocked[row.AchievementCode] = row.UnlockedAt
	}
	return unlocked, nil
}

// GrantAchievement 在一个事务内写入解锁记录、金币流水并更新余额。唯一约束保证
// 重复或并发发放只生效一次；返回值表示本次是否真正解锁。
func (r *Repository) GrantAchievement(ctx context.Context, userID int64, def AchievementDefinition) (bool, error) {
	unlocked := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		record := &UserAchievement{
			UserID:          userID,
			AchievementCode: def.Code,
			UnlockedAt:      now,
		}
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(record)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		reward := def.RewardCoins()
		if reward > 0 {
			txRecord := &CoinTransaction{
				UserID: userID, Amount: reward, Type: CoinEarn,
				Reason: "achievement", RefType: "achievement_code", RefID: def.ID,
			}
			res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(txRecord)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected > 0 {
				if err := addUserCoins(tx, userID, reward); err != nil {
					return err
				}
			}
		}
		unlocked = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return unlocked, nil
}
