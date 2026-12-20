package coderun

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

var (
	ErrNotFound          = errors.New("code run not found")
	ErrTooManyActiveRuns = errors.New("too many active code runs")
	ErrQueueFull         = errors.New("code run queue is full")
)

const codeRunAdvisoryLock = int64(0x6b61706f6a636f72)

// Limits caps the number of in-flight runs. A zero value disables that limit.
type Limits struct {
	MaxActivePerUser int
	MaxQueueLength   int
	// StalePending/StaleJudging, when positive, fail abandoned rows for the
	// requesting user before counting active runs so a crashed worker cannot
	// lock the user out until the next scheduled cleanup.
	StalePending time.Duration
	StaleJudging time.Duration
}

// ListFilter narrows GET /api/runs. UserID is always applied by the repository.
type ListFilter struct {
	UserID    int64
	ProblemID int64
	ContestID *int64
}

// Repository persists online run records.
type Repository interface {
	// CreateWithGuard serializes run creation, enforces per-user concurrency
	// and the global pending queue cap, then inserts run.
	CreateWithGuard(ctx context.Context, run *CodeRun, limits Limits) error
	FindByID(ctx context.Context, id int64) (*CodeRun, error)
	ListByUser(ctx context.Context, f ListFilter, offset, limit int) ([]CodeRun, int64, error)
	MarkSystemError(ctx context.Context, id int64, message string) error
	FailStale(ctx context.Context, pendingBefore, judgingBefore time.Time) (int64, error)
	DeleteCompletedBefore(ctx context.Context, before time.Time) (int64, error)
}

type gormRepository struct{ db *gorm.DB }

func NewGormRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

func (r *gormRepository) CreateWithGuard(ctx context.Context, run *CodeRun, limits Limits) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// One short global lock makes the queue-length check and insert atomic
		// across API instances. Code-run creation is low volume, so this does
		// not contend with the main submission path.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", codeRunAdvisoryLock).Error; err != nil {
			return err
		}
		now := time.Now()
		staleUpdates := map[string]any{
			"status":        StatusSystemError,
			"error_message": "运行任务超时，已终止",
			"completed_at":  now,
		}
		if limits.StalePending > 0 {
			if err := tx.Model(&CodeRun{}).
				Where("user_id = ? AND status = ? AND created_at < ?",
					run.UserID, StatusPending, now.Add(-limits.StalePending)).
				Updates(staleUpdates).Error; err != nil {
				return err
			}
		}
		if limits.StaleJudging > 0 {
			if err := tx.Model(&CodeRun{}).
				Where("user_id = ? AND status = ? AND created_at < ?",
					run.UserID, StatusJudging, now.Add(-limits.StaleJudging)).
				Updates(staleUpdates).Error; err != nil {
				return err
			}
		}
		if limits.MaxActivePerUser > 0 {
			var active int64
			if err := tx.Model(&CodeRun{}).
				Where("user_id = ? AND status IN ?", run.UserID, []Status{StatusPending, StatusJudging}).
				Count(&active).Error; err != nil {
				return err
			}
			if active >= int64(limits.MaxActivePerUser) {
				return ErrTooManyActiveRuns
			}
		}
		if limits.MaxQueueLength > 0 {
			var pending int64
			if err := tx.Model(&CodeRun{}).Where("status = ?", StatusPending).Count(&pending).Error; err != nil {
				return err
			}
			if pending >= int64(limits.MaxQueueLength) {
				return ErrQueueFull
			}
		}
		return tx.Create(run).Error
	})
}

func (r *gormRepository) FindByID(ctx context.Context, id int64) (*CodeRun, error) {
	var run CodeRun
	if err := r.db.WithContext(ctx).First(&run, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &run, nil
}

func (r *gormRepository) ListByUser(ctx context.Context, f ListFilter, offset, limit int) ([]CodeRun, int64, error) {
	q := r.db.WithContext(ctx).Model(&CodeRun{}).Where("user_id = ?", f.UserID)
	if f.ProblemID > 0 {
		q = q.Where("problem_id = ?", f.ProblemID)
	}
	if f.ContestID != nil {
		if *f.ContestID == 0 {
			q = q.Where("contest_id IS NULL")
		} else {
			q = q.Where("contest_id = ?", *f.ContestID)
		}
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []CodeRun
	err := q.Select(`id, user_id, problem_id, contest_id, language, mode, status,
		time_used_ms, cpu_time_ms, memory_used_kb, created_at, completed_at`).
		Order("created_at DESC, id DESC").Offset(offset).Limit(limit).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *gormRepository) MarkSystemError(ctx context.Context, id int64, message string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&CodeRun{}).
		Where("id = ? AND status IN ?", id, []Status{StatusPending, StatusJudging}).
		Updates(map[string]any{
			"status":        StatusSystemError,
			"error_message": message,
			"completed_at":  now,
		}).Error
}

func (r *gormRepository) FailStale(ctx context.Context, pendingBefore, judgingBefore time.Time) (int64, error) {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&CodeRun{}).
		Where("(status = ? AND created_at < ?) OR (status = ? AND created_at < ?)",
			StatusPending, pendingBefore, StatusJudging, judgingBefore).
		Updates(map[string]any{
			"status":        StatusSystemError,
			"error_message": "运行任务超时，已终止",
			"completed_at":  now,
		})
	return res.RowsAffected, res.Error
}

func (r *gormRepository) DeleteCompletedBefore(ctx context.Context, before time.Time) (int64, error) {
	res := r.db.WithContext(ctx).
		Where("status IN ? AND COALESCE(completed_at, created_at) < ?",
			[]Status{StatusAccepted, StatusWrongAnswer, StatusTimeLimitExceeded,
				StatusMemoryLimitExceeded, StatusRuntimeError, StatusCompileError, StatusSystemError},
			before).
		Delete(&CodeRun{})
	return res.RowsAffected, res.Error
}
