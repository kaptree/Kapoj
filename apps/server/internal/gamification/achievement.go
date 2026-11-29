package gamification

import (
	"context"
	"log/slog"
	"time"
)

const maxAchievementEvaluationPasses = 5

// EvaluateUser 重新计算用户任务、系统成就与称号。成就评估会最多迭代 5 轮，
// 以吸收金币余额、陪伴亲密度等由成就奖励本身带来的变化。
func (s *Service) EvaluateUser(ctx context.Context, userID int64) error {
	_, err := s.evaluateUser(ctx, userID)
	return err
}

func (s *Service) evaluateUser(ctx context.Context, userID int64) (*UserStats, error) {
	if userID <= 0 {
		return &UserStats{}, nil
	}
	if err := s.EvaluateTasks(ctx, userID); err != nil {
		return nil, err
	}
	stats, err := s.evaluateAchievements(ctx, userID)
	if err != nil {
		return nil, err
	}
	// 成就解锁后可能满足 achievement 类型称号的解锁条件，因此称号补算最后执行。
	if err := s.EvaluateTitles(ctx, userID); err != nil {
		return nil, err
	}
	return stats, nil
}

func (s *Service) evaluateAchievements(ctx context.Context, userID int64) (*UserStats, error) {
	var stats *UserStats
	for pass := 0; pass < maxAchievementEvaluationPasses; pass++ {
		next, err := s.buildUserStats(ctx, userID)
		if err != nil {
			return nil, err
		}
		stats = next
		unlocked, err := s.repo.UnlockedAchievementCodes(ctx, userID)
		if err != nil {
			return nil, err
		}
		granted := 0
		for _, def := range AchievementCatalog {
			if _, ok := unlocked[def.Code]; ok {
				continue
			}
			if !def.Matches(stats) {
				continue
			}
			unlockedNow, err := s.repo.GrantAchievement(ctx, userID, def)
			if err != nil {
				return nil, err
			}
			if unlockedNow {
				granted++
				s.recordAchievementBond(ctx, userID, def.ID)
			}
		}
		if granted == 0 {
			break
		}
	}
	return stats, nil
}

// recordAchievementBond 在成就首次解锁时联动陪伴记录 +1 亲密度。记录失败只记日志。
func (s *Service) recordAchievementBond(ctx context.Context, userID, achievementID int64) {
	if s.bondRecorder == nil {
		return
	}
	if err := s.bondRecorder.RecordAchievement(ctx, userID, achievementID, time.Now()); err != nil {
		slog.Warn("成就解锁联动陪伴记录失败", "achievementId", achievementID, "error", err)
	}
}

// ListAchievements 返回 200 项系统成就。登录用户先补算并携带进度；游客返回
// 未解锁、不可用进度。includeInactive 参数保留给旧调用方，但系统成就没有上下线。
func (s *Service) ListAchievements(ctx context.Context, v Viewer, _ bool) ([]AchievementItem, error) {
	var stats *UserStats
	if v.UserID > 0 {
		next, err := s.evaluateUser(ctx, v.UserID)
		if err != nil {
			return nil, err
		}
		stats = next
	}
	var unlocked map[string]time.Time
	if v.UserID > 0 {
		var err error
		unlocked, err = s.repo.UnlockedAchievementCodes(ctx, v.UserID)
		if err != nil {
			return nil, err
		}
	}
	items := make([]AchievementItem, 0, len(AchievementCatalog))
	for _, def := range AchievementCatalog {
		at, isUnlocked := unlocked[def.Code]
		items = append(items, toAchievementItem(def, stats, at, isUnlocked))
	}
	return items, nil
}

func (d AchievementDefinition) Matches(stats *UserStats) bool {
	if stats == nil {
		return false
	}
	current, ok := stats.Value(d.Metric, d.Param)
	if !ok {
		return false
	}
	if d.Compare == CompareLTE {
		return current <= d.Threshold
	}
	return current >= d.Threshold
}

func (d AchievementDefinition) progress(stats *UserStats) AchievementProgress {
	p := AchievementProgress{
		Label: d.Description(), Compare: d.Compare, Target: d.Threshold,
	}
	if stats == nil {
		return p
	}
	current, ok := stats.Value(d.Metric, d.Param)
	if !ok {
		return p
	}
	p.Current = &current
	p.Available = true
	if d.Compare == CompareLTE {
		p.Done = current <= d.Threshold
	} else {
		p.Done = current >= d.Threshold
	}
	return p
}

func toAchievementItem(def AchievementDefinition, stats *UserStats, unlockedAt time.Time, unlocked bool) AchievementItem {
	item := AchievementItem{
		ID: def.ID, Code: def.Code, Name: def.Name, Description: def.Description(),
		Category: def.Category, CategoryName: def.Category.Name(),
		Tier: def.Tier, TierName: def.Tier.Name(), Icon: def.Icon,
		RewardCoins: def.RewardCoins(), SortOrder: def.SortOrder,
		Unlocked: unlocked, Progress: def.progress(stats),
	}
	if unlocked {
		at := unlockedAt
		item.UnlockedAt = &at
	}
	return item
}
