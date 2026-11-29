package gamification

import "context"

// BuildUserStatsForTest exposes the internal builder to external package tests.
func BuildUserStatsForTest(s *Service, ctx context.Context, userID int64) (*UserStats, error) {
	return s.buildUserStats(ctx, userID)
}
