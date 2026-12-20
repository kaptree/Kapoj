package coderun

import (
	"context"
	"time"

	"github.com/kaptree/kapoj/apps/server/internal/jobs"
)

// JobKey is the stable key of the expired code-run cleanup job.
const JobKey = "code_run.cleanup"

// CleanupStore is the subset of Repository used by the cleanup job.
type CleanupStore interface {
	FailStale(ctx context.Context, pendingBefore, judgingBefore time.Time) (int64, error)
	DeleteCompletedBefore(ctx context.Context, before time.Time) (int64, error)
}

// Cleaner fails abandoned runs and deletes expired terminal runs.
type Cleaner struct {
	repo CleanupStore
	opts Options
}

func NewCleaner(repo CleanupStore, opts ...Options) *Cleaner {
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	return &Cleaner{repo: repo, opts: o.withDefaults()}
}

// Cleanup marks stale pending/judging runs as system_error and removes terminal
// records older than the retention window. Old outputs are therefore never
// kept forever in the database.
func (c *Cleaner) Cleanup(ctx context.Context, now time.Time) (stale, deleted int64, err error) {
	if now.IsZero() {
		now = time.Now()
	}
	stale, err = c.repo.FailStale(ctx, now.Add(-c.opts.StalePending), now.Add(-c.opts.StaleJudging))
	if err != nil {
		return 0, 0, err
	}
	deleted, err = c.repo.DeleteCompletedBefore(ctx, now.Add(-c.opts.Retention))
	if err != nil {
		return stale, 0, err
	}
	return stale, deleted, nil
}

// RegisterCleanupJob registers the daily expired code-run cleanup job.
func RegisterCleanupJob(reg *jobs.Service, cleaner *Cleaner) {
	if reg == nil || cleaner == nil {
		return
	}
	reg.Register(jobs.Definition{
		Key:         JobKey,
		Name:        "清理过期在线运行记录",
		Description: "将超时卡住的在线运行标记为系统错误，并删除超过保留期的历史运行记录。",
		DefaultCron: "30 4 * * *",
		Timezone:    "Asia/Shanghai",
		Handler: func(ctx context.Context, _ *jobs.Run, reporter jobs.Reporter) error {
			stale, deleted, err := cleaner.Cleanup(ctx, time.Now())
			if reporter != nil {
				reporter.SetStats(map[string]any{
					"stale":   stale,
					"deleted": deleted,
				})
			}
			return err
		},
	})
}
