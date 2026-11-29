package gamification

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAchievementCatalogShape(t *testing.T) {
	require.Len(t, AchievementCatalog, 200)
	require.Len(t, AchievementByCode, 200)

	ids := map[int64]bool{}
	codes := map[string]bool{}
	perCategory := map[AchievementCategory]int{}
	perTier := map[AchievementTier]int{}
	for _, d := range AchievementCatalog {
		require.False(t, ids[d.ID], d.Code)
		require.False(t, codes[d.Code], d.Code)
		ids[d.ID], codes[d.Code] = true, true
		require.NotEmpty(t, d.Name)
		require.Greater(t, d.Threshold, int64(0))
		require.NotEmpty(t, d.Icon)
		perCategory[d.Category]++
		perTier[d.Tier]++
		require.NotEmpty(t, MetricLabel(d.Metric, d.Param), d.Code)
		require.NotEmpty(t, d.Description(), d.Code)
	}
	for i := int64(1); i <= 200; i++ {
		require.True(t, ids[i], "missing id %d", i)
	}

	assert.Equal(t, map[AchievementCategory]int{
		CategoryStart: 20, CategorySolve: 20, CategoryDifficulty: 20,
		CategoryLanguage: 20, CategoryJudge: 20, CategoryContest: 20,
		CategoryRating: 20, CategoryAuthor: 20, CategoryLearning: 20, CategoryExtra: 20,
	}, perCategory)
	assert.Equal(t, map[AchievementTier]int{
		TierBronze: 52, TierSilver: 49, TierGold: 52,
		TierPlatinum: 29, TierDiamond: 18,
	}, perTier)
	assert.EqualValues(t, 2, tierReward(TierBronze))
	assert.EqualValues(t, 5, tierReward(TierSilver))
	assert.EqualValues(t, 10, tierReward(TierGold))
	assert.EqualValues(t, 20, tierReward(TierPlatinum))
	assert.EqualValues(t, 50, tierReward(TierDiamond))
}

func TestLegacyAchievementCodeMapping(t *testing.T) {
	code, ok := mapLegacyAchievementCode("first-ac")
	require.True(t, ok)
	assert.Equal(t, "solve.first", code)

	code, ok = mapLegacyAchievementCode("first-contest")
	require.True(t, ok)
	assert.Equal(t, "contest.first", code)

	_, ok = mapLegacyAchievementCode("m3c-ac2-391196")
	assert.False(t, ok)
}
