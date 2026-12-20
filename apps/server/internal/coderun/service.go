package coderun

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/kaptree/kapoj/apps/server/internal/contest"
	"github.com/kaptree/kapoj/apps/server/internal/dbtypes"
	"github.com/kaptree/kapoj/apps/server/internal/httpx"
	"github.com/kaptree/kapoj/apps/server/internal/problem"
)

const (
	DefaultMaxActivePerUser = 1
	DefaultMaxQueueLength   = 32
	DefaultRetention        = 7 * 24 * time.Hour
	DefaultStalePending     = 10 * time.Minute
	DefaultStaleJudging     = 15 * time.Minute
	maxListPage             = 1_000_000
	maxListPageSize         = 50
)

// Viewer is the subset of submission Viewer privileges that affects online
// runs. Online runs never expose hidden testcase data, so no contest-live or
// all-code capability is granted here.
type Viewer struct {
	UserID                int64
	CanViewHiddenProblems bool
	CanManageContest      bool
}

type ProblemLookup interface {
	FindByID(ctx context.Context, id int64) (*problem.Problem, error)
}

type ContestLookup interface {
	FindByID(ctx context.Context, id int64) (*contest.Contest, error)
	IsParticipant(ctx context.Context, contestID, userID int64) (bool, error)
	FindProblem(ctx context.Context, contestID, problemID int64) (*contest.ContestProblem, error)
	IsProblemLocked(ctx context.Context, problemID int64, now time.Time) (bool, error)
}

type Enqueuer interface {
	EnqueueCodeRun(ctx context.Context, runID int64) error
}

type Limiter interface {
	Allow(ctx context.Context, userID int64) (bool, error)
}

type Publisher interface {
	Publish(ctx context.Context, runID int64)
}

// RunSupport is the extension seam for problem types. The first phase only
// implements traditional problems; special checkers and interactive protocols
// can add their own implementation without changing the traditional path.
type RunSupport interface {
	ValidateRun(ctx context.Context, p *problem.Problem, mode Mode) error
}

type traditionalRunSupport struct{}

func (traditionalRunSupport) ValidateRun(context.Context, *problem.Problem, Mode) error {
	return nil
}

type unsupportedRunSupport struct{ message string }

func (u unsupportedRunSupport) ValidateRun(context.Context, *problem.Problem, Mode) error {
	return httpx.ErrValidation(u.message)
}

// SupportForProblemType returns the online-run support policy for t.
func SupportForProblemType(t problem.Type) RunSupport {
	switch t {
	case problem.TypeTraditional:
		return traditionalRunSupport{}
	case problem.TypeSpecial:
		return unsupportedRunSupport{message: "特判题在线运行将在后续版本支持，当前仅支持正式提交"}
	case problem.TypeInteractive:
		return unsupportedRunSupport{message: "交互题在线运行将在后续版本支持"}
	case problem.TypeObjective:
		return unsupportedRunSupport{message: "客观题不支持运行代码"}
	default:
		return unsupportedRunSupport{message: "该题型暂不支持在线运行"}
	}
}

// Options tunes online-run limits. Zero values use defaults.
type Options struct {
	MaxActivePerUser int
	MaxQueueLength   int
	Retention        time.Duration
	StalePending     time.Duration
	StaleJudging     time.Duration
}

func (o Options) withDefaults() Options {
	if o.MaxActivePerUser <= 0 {
		o.MaxActivePerUser = DefaultMaxActivePerUser
	}
	if o.MaxQueueLength <= 0 {
		o.MaxQueueLength = DefaultMaxQueueLength
	}
	if o.Retention <= 0 {
		o.Retention = DefaultRetention
	}
	if o.StalePending <= 0 {
		o.StalePending = DefaultStalePending
	}
	if o.StaleJudging <= 0 {
		o.StaleJudging = DefaultStaleJudging
	}
	return o
}

type Service struct {
	repo      Repository
	problems  ProblemLookup
	contests  ContestLookup
	queue     Enqueuer
	limiter   Limiter
	publisher Publisher
	opts      Options
}

func NewService(
	repo Repository, problems ProblemLookup, contests ContestLookup,
	queue Enqueuer, limiter Limiter, publisher Publisher, opts ...Options,
) *Service {
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	return &Service{
		repo: repo, problems: problems, contests: contests,
		queue: queue, limiter: limiter, publisher: publisher,
		opts: o.withDefaults(),
	}
}

func (s *Service) publish(ctx context.Context, runID int64) {
	if s.publisher != nil {
		s.publisher.Publish(ctx, runID)
	}
}

// Create validates and queues one online run. All validation happens before
// rate limiting and insertion; only the public samples stored on the problem
// are ever made available to the judge.
func (s *Service) Create(ctx context.Context, v Viewer, userID int64, problemID int64, in Input) (*CodeRun, error) {
	if userID <= 0 {
		return nil, httpx.ErrUnauthorized
	}
	if problemID <= 0 {
		return nil, httpx.ErrNotFound
	}
	in, err := in.Normalize()
	if err != nil {
		return nil, err
	}
	p, err := s.problems.FindByID(ctx, problemID)
	if err != nil {
		if errors.Is(err, problem.ErrNotFound) {
			return nil, httpx.ErrNotFound
		}
		return nil, err
	}
	var contestID *int64
	if in.ContestID > 0 {
		c, err := s.contests.FindByID(ctx, in.ContestID)
		if err != nil {
			if errors.Is(err, contest.ErrNotFound) {
				return nil, httpx.ErrNotFound
			}
			return nil, err
		}
		now := time.Now()
		if now.Before(c.StartTime) {
			return nil, httpx.ErrValidation("比赛尚未开始")
		}
		if !now.Before(c.EndTime) {
			return nil, httpx.ErrValidation("比赛已结束")
		}
		if !v.CanManageContest {
			registered, err := s.contests.IsParticipant(ctx, c.ID, userID)
			if err != nil {
				return nil, err
			}
			if !registered {
				return nil, httpx.ErrValidation("请先报名比赛")
			}
		}
		if _, err := s.contests.FindProblem(ctx, c.ID, p.ID); err != nil {
			if errors.Is(err, contest.ErrProblemNotInContest) {
				return nil, httpx.ErrValidation("题目不属于该比赛")
			}
			return nil, err
		}
		id := c.ID
		contestID = &id
	}
	if contestID == nil && !v.CanViewHiddenProblems && !v.CanManageContest {
		locked, err := s.contests.IsProblemLocked(ctx, p.ID, time.Now())
		if err != nil {
			return nil, err
		}
		if locked {
			return nil, httpx.ErrNotFound
		}
	}
	if !p.IsPublic && !v.CanViewHiddenProblems && contestID == nil {
		return nil, httpx.ErrNotFound
	}
	if err := SupportForProblemType(p.Type).ValidateRun(ctx, p, in.Mode); err != nil {
		return nil, err
	}
	if in.Mode == ModeSample && len(p.Samples) == 0 {
		return nil, httpx.ErrValidation("该题目暂无公开样例")
	}
	if s.limiter != nil {
		allowed, err := s.limiter.Allow(ctx, userID)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, httpx.ErrTooManyCodeRuns
		}
	}

	run := &CodeRun{
		UserID: userID, ProblemID: p.ID, ContestID: contestID,
		Language: in.Language, Mode: in.Mode,
		SourceCode: in.Code, Stdin: in.Stdin, ExpectedOutput: in.ExpectedOutput,
		Status: StatusPending,
		Result: dbtypes.JSON[Result]{Data: Result{Cases: []CaseResult{}}},
	}
	if err := s.repo.CreateWithGuard(ctx, run, Limits{
		MaxActivePerUser: s.opts.MaxActivePerUser,
		MaxQueueLength:   s.opts.MaxQueueLength,
		StalePending:     s.opts.StalePending,
		StaleJudging:     s.opts.StaleJudging,
	}); err != nil {
		switch {
		case errors.Is(err, ErrTooManyActiveRuns):
			return nil, httpx.ErrTooManyCodeRuns
		case errors.Is(err, ErrQueueFull):
			return nil, httpx.ErrCodeRunQueueFull
		default:
			return nil, err
		}
	}
	s.publish(ctx, run.ID)
	if s.queue == nil {
		if markErr := s.repo.MarkSystemError(ctx, run.ID, "任务入队失败"); markErr != nil {
			slog.Error("mark code run system error failed", "run_id", run.ID, "err", markErr)
		}
		s.publish(ctx, run.ID)
		return nil, errors.New("code run queue is not configured")
	}
	if err := s.queue.EnqueueCodeRun(ctx, run.ID); err != nil {
		if markErr := s.repo.MarkSystemError(ctx, run.ID, "任务入队失败"); markErr != nil {
			slog.Error("mark code run system error failed", "run_id", run.ID, "err", markErr)
		}
		s.publish(ctx, run.ID)
		return nil, err
	}
	return run, nil
}

// Detail returns one run to its owner. Other users get ErrNotFound so the API
// does not reveal that the run id exists.
func (s *Service) Detail(ctx context.Context, userID, runID int64) (*Detail, error) {
	if userID <= 0 {
		return nil, httpx.ErrUnauthorized
	}
	if runID <= 0 {
		return nil, httpx.ErrNotFound
	}
	run, err := s.repo.FindByID(ctx, runID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, httpx.ErrNotFound
		}
		return nil, err
	}
	if run.UserID != userID {
		return nil, httpx.ErrNotFound
	}
	detail := ToDetail(run)
	return &detail, nil
}

// List returns the current user's run history only.
func (s *Service) List(
	ctx context.Context, userID int64, filter ListFilter, page, size int,
) (httpx.Page[ListItem], error) {
	if userID <= 0 {
		return httpx.Page[ListItem]{}, httpx.ErrUnauthorized
	}
	page = min(max(page, 1), maxListPage)
	size = min(max(size, 1), maxListPageSize)
	filter.UserID = userID
	rows, total, err := s.repo.ListByUser(ctx, filter, (page-1)*size, size)
	if err != nil {
		return httpx.Page[ListItem]{}, err
	}
	items := make([]ListItem, len(rows))
	for i := range rows {
		items[i] = toListItem(&rows[i])
	}
	return httpx.Page[ListItem]{Total: total, Items: items}, nil
}
