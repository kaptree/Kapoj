package rbac_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kaptree/kapoj/apps/server/internal/contest"
	"github.com/kaptree/kapoj/apps/server/internal/problem"
	"github.com/kaptree/kapoj/apps/server/internal/rbac"
	"github.com/kaptree/kapoj/apps/server/internal/submission"
	"github.com/kaptree/kapoj/apps/server/internal/testutil"
	"github.com/kaptree/kapoj/apps/server/internal/user"
)

func TestStatsCounts(t *testing.T) {
	g := testutil.PG(t)
	ctx := context.Background()
	require.NoError(t, rbac.Seed(ctx, g))
	svc := rbac.NewService(g)

	activeID := createSeedUser(t, g, "stats_active", user.RoleUser)
	bannedID := createSeedUser(t, g, "stats_banned", user.RoleUser)
	require.NoError(t, g.Model(&user.User{}).Where("id = ?", bannedID).
		Update("status", user.StatusBanned).Error)

	pub := &problem.Problem{Title: "公开题", Slug: "stats-public", IsPublic: true, Type: problem.TypeTraditional}
	require.NoError(t, g.Create(pub).Error)
	priv := &problem.Problem{Title: "隐藏题", Slug: "stats-private", IsPublic: false, Type: problem.TypeTraditional}
	require.NoError(t, g.Create(priv).Error)

	now := time.Now()
	y, m, d := now.Date()
	todayStart := time.Date(y, m, d, 0, 0, 0, 0, now.Location())

	ct := &contest.Contest{
		Title:     "统计比赛",
		StartTime: now.Add(-time.Hour),
		EndTime:   now.Add(time.Hour),
		Mode:      contest.ModeICPC,
	}
	require.NoError(t, g.Create(ct).Error)

	// 今日与昨日各一条提交。昨日提交固定为“今日本地零点前一小时”，
	// 必然早于“今日”起点，且不受 DST 影响。
	todaySub := &submission.Submission{
		UserID: activeID, ProblemID: pub.ID, Language: submission.LanguageCPP,
		Code: "int main(){}", CreatedAt: now,
	}
	require.NoError(t, g.Create(todaySub).Error)
	yesterdaySub := &submission.Submission{
		UserID: activeID, ProblemID: pub.ID, Language: submission.LanguageCPP,
		Code: "int main(){}", CreatedAt: todayStart.Add(-time.Hour),
	}
	require.NoError(t, g.Create(yesterdaySub).Error)

	stats, err := svc.Stats(ctx, false)
	require.NoError(t, err)
	assert.Equal(t, int64(2), stats.Users)
	assert.Equal(t, int64(1), stats.ActiveUsers)
	assert.Equal(t, int64(1), stats.BannedUsers)
	assert.Equal(t, int64(2), stats.Problems)
	assert.Equal(t, int64(1), stats.PublicProblems)
	assert.Equal(t, int64(1), stats.Contests)
	assert.Equal(t, int64(2), stats.Submissions)
	assert.Equal(t, int64(1), stats.TodaySubmissions)
	assert.Equal(t, int64(9), stats.Roles)
	assert.NotNil(t, stats.RecentAudit)
	assert.Empty(t, stats.RecentAudit)
	require.Len(t, stats.ActivityTrend, 7)
	assert.Equal(t, todayStart.AddDate(0, 0, -6).Format("2006-01-02"), stats.ActivityTrend[0].Date)
	assert.Equal(t, todayStart.Format("2006-01-02"), stats.ActivityTrend[6].Date)
	assert.EqualValues(t, 1, stats.ActivityTrend[6].Submissions)
	assert.EqualValues(t, 1, stats.ActivityTrend[5].Submissions)
}

func TestStatsRecentAudit(t *testing.T) {
	g := testutil.PG(t)
	ctx := context.Background()
	require.NoError(t, rbac.Seed(ctx, g))
	svc := rbac.NewService(g)

	base := time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 12; i++ {
		insertAuditRow(t, g, int64(i+1), "role.create", "role", nil, base.Add(time.Duration(i)*time.Minute))
	}

	// includeAudit=false 不返回最近审计。
	stats, err := svc.Stats(ctx, false)
	require.NoError(t, err)
	assert.NotNil(t, stats.RecentAudit)
	assert.Empty(t, stats.RecentAudit)

	// includeAudit=true 返回最近 10 条，按时间倒序。
	stats, err = svc.Stats(ctx, true)
	require.NoError(t, err)
	require.Len(t, stats.RecentAudit, 10)
	assert.Equal(t, int64(12), stats.RecentAudit[0].ActorID)
	assert.True(t, stats.RecentAudit[0].CreatedAt.Equal(base.Add(11*time.Minute)))
	assert.Equal(t, int64(3), stats.RecentAudit[9].ActorID)
	assert.True(t, stats.RecentAudit[9].CreatedAt.Equal(base.Add(2*time.Minute)))
}

func TestStatsActivityTrend(t *testing.T) {
	g := testutil.PG(t)
	ctx := context.Background()
	require.NoError(t, rbac.Seed(ctx, g))
	svc := rbac.NewService(g)

	userID := createSeedUser(t, g, "trend_user", user.RoleUser)
	pub := &problem.Problem{Title: "趋势题", Slug: "stats-trend", IsPublic: true, Type: problem.TypeTraditional}
	require.NoError(t, g.Create(pub).Error)

	now := time.Now()
	y, m, d := now.Date()
	todayStart := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	firstDay := todayStart.AddDate(0, 0, -6)
	firstDate := firstDay.Format("2006-01-02")
	twoDaysAgoStart := todayStart.AddDate(0, 0, -2)
	twoDaysAgo := twoDaysAgoStart.Format("2006-01-02")
	today := todayStart.Format("2006-01-02")

	// 访问 IP：今天 2 个唯一 IP，两天前 1 个，六天前 1 个；重复 IP 由主键去重。
	for _, row := range []struct{ date, ip string }{
		{today, "203.0.113.1"},
		{today, "203.0.113.2"},
		{today, "203.0.113.1"},
		{twoDaysAgo, "203.0.113.1"},
		{firstDate, "203.0.113.9"},
	} {
		require.NoError(t, g.Exec(`
			INSERT INTO site_daily_visit_ips (visit_date, ip, created_at)
			VALUES (?::date, ?, now())
			ON CONFLICT (visit_date, ip) DO NOTHING`, row.date, row.ip).Error)
	}

	// 登录次数：今天 2 次，两天前 1 次。
	require.NoError(t, g.Exec(`
		INSERT INTO user_login_days (user_id, login_date, created_at, login_count)
		VALUES (?, ?::date, now(), 2)`, userID, today).Error)
	require.NoError(t, g.Exec(`
		INSERT INTO user_login_days (user_id, login_date, created_at, login_count)
		VALUES (?, ?::date, now(), 1)`, userID+1000, twoDaysAgo).Error)

	// 提交：今天 1 条，两天前 2 条，窗口外 1 条不应计入。
	for _, createdAt := range []time.Time{
		now,
		twoDaysAgoStart.Add(9 * time.Hour),
		twoDaysAgoStart.Add(10 * time.Hour),
		firstDay.Add(-time.Hour),
	} {
		require.NoError(t, g.Create(&submission.Submission{
			UserID: userID, ProblemID: pub.ID, Language: submission.LanguageCPP,
			Code: "int main(){}", CreatedAt: createdAt,
		}).Error)
	}

	stats, err := svc.Stats(ctx, false)
	require.NoError(t, err)
	require.Len(t, stats.ActivityTrend, 7)

	byDate := make(map[string]rbac.ActivityDay, len(stats.ActivityTrend))
	for _, day := range stats.ActivityTrend {
		byDate[day.Date] = day
	}
	assert.Equal(t, rbac.ActivityDay{Date: firstDate, Visits: 1}, byDate[firstDate])
	assert.Equal(t, rbac.ActivityDay{Date: twoDaysAgo, Visits: 1, Logins: 1, Submissions: 2}, byDate[twoDaysAgo])
	assert.Equal(t, rbac.ActivityDay{Date: today, Visits: 2, Logins: 2, Submissions: 1}, byDate[today])
	// 没有数据的日期也返回且补 0。
	emptyDay := todayStart.AddDate(0, 0, -3).Format("2006-01-02")
	assert.Equal(t, rbac.ActivityDay{Date: emptyDay}, byDate[emptyDay])
}

func TestStatsVisitorTop(t *testing.T) {
	g := testutil.PG(t)
	ctx := context.Background()
	require.NoError(t, rbac.Seed(ctx, g))
	svc := rbac.NewService(g)

	now := time.Now()
	y, m, d := now.Date()
	todayStart := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	today := todayStart.Format("2006-01-02")
	yesterday := todayStart.AddDate(0, 0, -1).Format("2006-01-02")
	outside := todayStart.AddDate(0, 0, -8).Format("2006-01-02")

	for _, row := range []struct {
		date, ip string
		count    int64
	}{
		{today, "114.114.114.114", 3},
		{yesterday, "114.114.114.114", 2},
		{today, "8.8.8.8", 4},
		{today, "223.5.5.5", 2},
		{today, "127.0.0.1", 1},
		{outside, "1.1.1.1", 10},
	} {
		require.NoError(t, g.Exec(`
			INSERT INTO site_daily_visit_ips (visit_date, ip, visit_count, created_at)
			VALUES (?::date, ?, ?, now())
			ON CONFLICT (visit_date, ip) DO UPDATE SET visit_count = ?`,
			row.date, row.ip, row.count, row.count).Error)
	}

	stats, err := svc.Stats(ctx, false)
	require.NoError(t, err)
	assert.Equal(t, []rbac.VisitorIP{
		{IP: "114.114.114.114", Province: "江苏省", Visits: 5},
		{IP: "8.8.8.8", Province: "海外/其他", Visits: 4},
		{IP: "223.5.5.5", Province: "浙江省", Visits: 2},
		{IP: "127.0.0.1", Province: "内网/本地", Visits: 1},
	}, stats.TopIps)
	assert.Equal(t, []rbac.VisitorProvince{
		{Province: "江苏省", Visits: 5, IPCount: 1},
		{Province: "海外/其他", Visits: 4, IPCount: 1},
		{Province: "浙江省", Visits: 2, IPCount: 1},
		{Province: "内网/本地", Visits: 1, IPCount: 1},
	}, stats.TopProvinces)
}
