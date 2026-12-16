package rbac

import (
	"context"
	"fmt"
	"sort"
	"time"

	"gorm.io/gorm"

	"github.com/kaptree/kapoj/apps/server/internal/contest"
	"github.com/kaptree/kapoj/apps/server/internal/ipregion"
	"github.com/kaptree/kapoj/apps/server/internal/problem"
	"github.com/kaptree/kapoj/apps/server/internal/submission"
	"github.com/kaptree/kapoj/apps/server/internal/user"
)

// recentAuditLimit 是仪表盘附带“最近审计”的条数上限。
const recentAuditLimit = 10

// ActivityDay 是管理仪表盘近 7 天活动趋势中的一天；日期按服务器本地日历日。
type ActivityDay struct {
	Date        string `json:"date"`
	Visits      int64  `json:"visits"`
	Logins      int64  `json:"logins"`
	Submissions int64  `json:"submissions"`
}

// VisitorIP 是近 7 天访问次数排行中的单个 IP。
type VisitorIP struct {
	IP       string `json:"ip"`
	Province string `json:"province"`
	Visits   int64  `json:"visits"`
}

// VisitorProvince 是近 7 天按 IP 归属省聚合的访问次数。
type VisitorProvince struct {
	Province string `json:"province"`
	Visits   int64  `json:"visits"`
	IPCount  int64  `json:"ipCount"`
}

// Stats 是管理仪表盘的聚合计数；除 RecentAudit 外不返回任何明细。
// “今日”按服务器本地日历日（当天 00:00 起）计算。
type Stats struct {
	Users            int64             `json:"users"`
	ActiveUsers      int64             `json:"activeUsers"`
	BannedUsers      int64             `json:"bannedUsers"`
	Problems         int64             `json:"problems"`
	PublicProblems   int64             `json:"publicProblems"`
	Contests         int64             `json:"contests"`
	Submissions      int64             `json:"submissions"`
	TodaySubmissions int64             `json:"todaySubmissions"`
	Roles            int64             `json:"roles"`
	ActivityTrend    []ActivityDay     `json:"activityTrend"`
	TopIps           []VisitorIP       `json:"topIps"`
	TopProvinces     []VisitorProvince `json:"topProvinces"`
	RecentAudit      []AuditItem       `json:"recentAudit"`
}

// Stats 统计用户/题目/比赛/提交/角色数量；includeAudit 为 true 时附带最近
// 10 条审计（按时间倒序）。
func (s *Service) Stats(ctx context.Context, includeAudit bool) (*Stats, error) {
	db := s.db.WithContext(ctx)
	out := &Stats{
		RecentAudit:   []AuditItem{},
		ActivityTrend: []ActivityDay{},
		TopIps:        []VisitorIP{},
		TopProvinces:  []VisitorProvince{},
	}

	if err := db.Model(&user.User{}).Count(&out.Users).Error; err != nil {
		return nil, fmt.Errorf("rbac: count users: %w", err)
	}
	if err := db.Model(&user.User{}).Where("status = ?", user.StatusActive).Count(&out.ActiveUsers).Error; err != nil {
		return nil, fmt.Errorf("rbac: count active users: %w", err)
	}
	if err := db.Model(&user.User{}).Where("status = ?", user.StatusBanned).Count(&out.BannedUsers).Error; err != nil {
		return nil, fmt.Errorf("rbac: count banned users: %w", err)
	}
	if err := db.Model(&problem.Problem{}).Count(&out.Problems).Error; err != nil {
		return nil, fmt.Errorf("rbac: count problems: %w", err)
	}
	if err := db.Model(&problem.Problem{}).Where("is_public = ?", true).Count(&out.PublicProblems).Error; err != nil {
		return nil, fmt.Errorf("rbac: count public problems: %w", err)
	}
	if err := db.Model(&contest.Contest{}).Count(&out.Contests).Error; err != nil {
		return nil, fmt.Errorf("rbac: count contests: %w", err)
	}
	if err := db.Model(&submission.Submission{}).Count(&out.Submissions).Error; err != nil {
		return nil, fmt.Errorf("rbac: count submissions: %w", err)
	}
	todayStart := startOfLocalDay(time.Now())
	if err := db.Model(&submission.Submission{}).Where("created_at >= ?", todayStart).Count(&out.TodaySubmissions).Error; err != nil {
		return nil, fmt.Errorf("rbac: count today submissions: %w", err)
	}
	if err := db.Model(&Role{}).Count(&out.Roles).Error; err != nil {
		return nil, fmt.Errorf("rbac: count roles: %w", err)
	}
	trend, err := loadActivityTrend(db, todayStart)
	if err != nil {
		return nil, err
	}
	out.ActivityTrend = trend
	topIPs, topProvinces, err := loadVisitorTop(db, todayStart)
	if err != nil {
		return nil, err
	}
	out.TopIps = topIPs
	out.TopProvinces = topProvinces

	if includeAudit {
		page, err := s.ListAudit(ctx, AuditFilter{}, 1, recentAuditLimit)
		if err != nil {
			return nil, err
		}
		out.RecentAudit = page.Items
	}
	return out, nil
}

// startOfLocalDay 返回 now 所在服务器本地日历日的 00:00:00。
func startOfLocalDay(now time.Time) time.Time {
	y, m, d := now.In(time.Local).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

const activityTrendDays = 7
const visitorTopLimit = 5

// loadActivityTrend 聚合最近 7 个服务器本地日历日（含今天，按日期升序）的
// 访问 IP 数、登录次数与提交次数；缺失日期补 0。
func loadActivityTrend(db *gorm.DB, todayStart time.Time) ([]ActivityDay, error) {
	out := make([]ActivityDay, activityTrendDays)
	index := make(map[string]int, activityTrendDays)
	firstDay := todayStart.AddDate(0, 0, -(activityTrendDays - 1))
	for i := 0; i < activityTrendDays; i++ {
		key := firstDay.AddDate(0, 0, i).Format("2006-01-02")
		out[i] = ActivityDay{Date: key}
		index[key] = i
	}
	firstDate := firstDay.Format("2006-01-02")
	lastDate := todayStart.Format("2006-01-02")

	type dayTotal struct {
		Day   string
		Total int64
	}

	var visitRows []dayTotal
	if err := db.Table("site_daily_visit_ips").
		Select("to_char(visit_date, 'YYYY-MM-DD') AS day, COUNT(*) AS total").
		Where("visit_date >= ? AND visit_date <= ?", firstDate, lastDate).
		Group("visit_date").
		Scan(&visitRows).Error; err != nil {
		return nil, fmt.Errorf("rbac: load daily visit ips: %w", err)
	}
	for _, row := range visitRows {
		if i, ok := index[row.Day]; ok {
			out[i].Visits = row.Total
		}
	}

	var loginRows []dayTotal
	if err := db.Table("user_login_days").
		Select("to_char(login_date, 'YYYY-MM-DD') AS day, CAST(COALESCE(SUM(login_count), 0) AS bigint) AS total").
		Where("login_date >= ? AND login_date <= ?", firstDate, lastDate).
		Group("login_date").
		Scan(&loginRows).Error; err != nil {
		return nil, fmt.Errorf("rbac: load daily logins: %w", err)
	}
	for _, row := range loginRows {
		if i, ok := index[row.Day]; ok {
			out[i].Logins = row.Total
		}
	}

	windowEnd := todayStart.AddDate(0, 0, 1)
	var submissionTimes []time.Time
	if err := db.Model(&submission.Submission{}).
		Where("created_at >= ? AND created_at < ?", firstDay, windowEnd).
		Pluck("created_at", &submissionTimes).Error; err != nil {
		return nil, fmt.Errorf("rbac: load daily submissions: %w", err)
	}
	loc := todayStart.Location()
	for _, createdAt := range submissionTimes {
		key := createdAt.In(loc).Format("2006-01-02")
		if i, ok := index[key]; ok {
			out[i].Submissions++
		}
	}
	return out, nil
}

// loadVisitorTop 聚合最近 7 天每个 IP 的访问次数与归属省分布，分别取前 5。
func loadVisitorTop(db *gorm.DB, todayStart time.Time) ([]VisitorIP, []VisitorProvince, error) {
	firstDate := todayStart.AddDate(0, 0, -(activityTrendDays - 1)).Format("2006-01-02")
	lastDate := todayStart.Format("2006-01-02")

	type ipTotal struct {
		IP     string
		Visits int64
	}
	var rows []ipTotal
	if err := db.Table("site_daily_visit_ips").
		Select("ip, CAST(COALESCE(SUM(visit_count), 0) AS bigint) AS visits").
		Where("visit_date >= ? AND visit_date <= ?", firstDate, lastDate).
		Group("ip").
		Order("visits DESC, ip ASC").
		Scan(&rows).Error; err != nil {
		return nil, nil, fmt.Errorf("rbac: load visitor top ips: %w", err)
	}

	topIPs := make([]VisitorIP, 0, min(visitorTopLimit, len(rows)))
	provinceMap := make(map[string]*VisitorProvince)
	for i, row := range rows {
		province := ipregion.Lookup(row.IP)
		if i < visitorTopLimit {
			topIPs = append(topIPs, VisitorIP{
				IP:       row.IP,
				Province: province,
				Visits:   row.Visits,
			})
		}
		entry, ok := provinceMap[province]
		if !ok {
			entry = &VisitorProvince{Province: province}
			provinceMap[province] = entry
		}
		entry.Visits += row.Visits
		entry.IPCount++
	}

	topProvinces := make([]VisitorProvince, 0, len(provinceMap))
	for _, entry := range provinceMap {
		topProvinces = append(topProvinces, *entry)
	}
	sort.Slice(topProvinces, func(i, j int) bool {
		if topProvinces[i].Visits != topProvinces[j].Visits {
			return topProvinces[i].Visits > topProvinces[j].Visits
		}
		return topProvinces[i].Province < topProvinces[j].Province
	})
	if len(topProvinces) > visitorTopLimit {
		topProvinces = topProvinces[:visitorTopLimit]
	}
	return topIPs, topProvinces, nil
}
