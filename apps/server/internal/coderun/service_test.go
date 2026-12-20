package coderun_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/kaptree/kapoj/apps/server/internal/coderun"
	"github.com/kaptree/kapoj/apps/server/internal/contest"
	"github.com/kaptree/kapoj/apps/server/internal/dbtypes"
	"github.com/kaptree/kapoj/apps/server/internal/httpx"
	"github.com/kaptree/kapoj/apps/server/internal/problem"
	"github.com/kaptree/kapoj/apps/server/internal/testutil"
)

type fakeQueue struct {
	ids []int64
	err error
}

func (q *fakeQueue) EnqueueCodeRun(_ context.Context, id int64) error {
	if q.err != nil {
		return q.err
	}
	q.ids = append(q.ids, id)
	return nil
}

type fakeLimiter struct {
	allow bool
	err   error
	calls int
}

func (l *fakeLimiter) Allow(context.Context, int64) (bool, error) {
	l.calls++
	return l.allow, l.err
}

type fakePublisher struct{ ids []int64 }

func (p *fakePublisher) Publish(_ context.Context, runID int64) {
	p.ids = append(p.ids, runID)
}

type env struct {
	svc      *coderun.Service
	repo     coderun.Repository
	problems problem.Repository
	contests contest.Repository
	db       *gorm.DB
	queue    *fakeQueue
	limiter  *fakeLimiter
	pub      *fakePublisher
}

func newEnv(t *testing.T, opts ...coderun.Options) *env {
	t.Helper()
	g := testutil.PG(t)
	repo := coderun.NewGormRepository(g)
	problems := problem.NewGormRepository(g)
	contests := contest.NewGormRepository(g)
	queue := &fakeQueue{}
	limiter := &fakeLimiter{allow: true}
	pub := &fakePublisher{}
	return &env{
		svc:      coderun.NewService(repo, problems, contests, queue, limiter, pub, opts...),
		repo:     repo,
		problems: problems,
		contests: contests,
		db:       g,
		queue:    queue,
		limiter:  limiter,
		pub:      pub,
	}
}

func createUser(t *testing.T, g *gorm.DB, id int64) {
	t.Helper()
	require.NoError(t, g.Exec(
		`INSERT INTO users (id, username, nickname, email, password_hash, created_at, updated_at)
		 VALUES (?, ?, ?, ?, 'x', now(), now())`,
		id, fmt.Sprintf("user%d", id), fmt.Sprintf("nick%d", id), fmt.Sprintf("u%d@example.com", id),
	).Error)
}

func (e *env) createProblem(t *testing.T, p *problem.Problem) *problem.Problem {
	t.Helper()
	require.NoError(t, e.problems.Create(context.Background(), p))
	return p
}

func publicProblem(slug string) *problem.Problem {
	return &problem.Problem{
		Title: "Problem " + slug, Slug: slug, StatementMD: "statement",
		Type: problem.TypeTraditional, Difficulty: 1, TimeLimitMS: 1000, MemoryLimitMB: 256,
		IsPublic: true, CreatedBy: 1,
	}
}

func assertCode(t *testing.T, err error, code int) {
	t.Helper()
	var appErr *httpx.AppError
	if assert.True(t, errors.As(err, &appErr), "want AppError %d, got %v", code, err) {
		assert.Equal(t, code, appErr.Code)
	}
}

func customInput() coderun.Input {
	return coderun.Input{
		Language: coderun.LanguageCPP, Code: "int main(){}",
		Mode: coderun.ModeCustom, Stdin: "1 2\n",
	}
}

func TestCreateCustomRunQueuesWithoutTouchingSubmissions(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	createUser(t, e.db, 7)
	p := e.createProblem(t, publicProblem("custom-ok"))

	in := customInput()
	in.ExpectedOutput = "3\n"
	run, err := e.svc.Create(ctx, coderun.Viewer{UserID: 7}, 7, p.ID, in)
	require.NoError(t, err)
	assert.NotZero(t, run.ID)
	assert.Equal(t, coderun.StatusPending, run.Status)
	assert.Equal(t, coderun.ModeCustom, run.Mode)
	assert.Equal(t, "1 2\n", run.Stdin)
	assert.Equal(t, "3\n", run.ExpectedOutput)
	assert.Equal(t, []int64{run.ID}, e.queue.ids)
	assert.Equal(t, []int64{run.ID}, e.pub.ids, "pending event is published")

	detail, err := e.svc.Detail(ctx, 7, run.ID)
	require.NoError(t, err)
	assert.Equal(t, run.ID, detail.ID)
	assert.Equal(t, "int main(){}", detail.SourceCode)
	assert.Equal(t, "1 2\n", detail.Stdin)
	assert.Equal(t, "3\n", detail.ExpectedOutput)
	assert.Empty(t, detail.Result.Cases)

	var submissions, submitCount, acceptCount int
	require.NoError(t, e.db.Raw(`SELECT count(*) FROM submissions`).Scan(&submissions).Error)
	row := e.db.Raw(`SELECT submit_count, accept_count FROM problems WHERE id = ?`, p.ID).Row()
	require.NoError(t, row.Scan(&submitCount, &acceptCount))
	assert.Zero(t, submissions)
	assert.Zero(t, submitCount)
	assert.Zero(t, acceptCount)
}

func TestCreateSampleModeIgnoresStdinAndRequiresPublicSamples(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	createUser(t, e.db, 1)
	p := e.createProblem(t, publicProblem("samples"))
	in := coderun.Input{
		Language: coderun.LanguagePython3, Code: "print(1)", Mode: coderun.ModeSample,
		Stdin: "should be ignored", ExpectedOutput: "should be ignored too",
	}
	_, err := e.svc.Create(ctx, coderun.Viewer{UserID: 1}, 1, p.ID, in)
	assertCode(t, err, 40001)

	require.NoError(t, e.problems.AddTestcase(ctx, &problem.Testcase{
		ProblemID: p.ID, InputFile: "a.in", OutputFile: "a.out", Score: 10,
	}))
	p.Samples = dbtypes.List[problem.Sample]{{Input: "1 2", Output: "3"}}
	require.NoError(t, e.problems.Update(ctx, p))
	run, err := e.svc.Create(ctx, coderun.Viewer{UserID: 1}, 1, p.ID, in)
	require.NoError(t, err)
	assert.Empty(t, run.Stdin)
	assert.Empty(t, run.ExpectedOutput)
}

func TestCreateValidatesPayloadAndProblemType(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	createUser(t, e.db, 2)
	p := e.createProblem(t, publicProblem("validate"))

	cases := []struct {
		name string
		edit func(*coderun.Input)
		code int
	}{
		{"unsupported language", func(in *coderun.Input) { in.Language = "answer" }, 40001},
		{"unknown language", func(in *coderun.Input) { in.Language = "rust" }, 40001},
		{"empty code", func(in *coderun.Input) { in.Code = "   " }, 40001},
		{"code too large", func(in *coderun.Input) { in.Code = strings.Repeat("a", 65537) }, 40001},
		{"invalid mode", func(in *coderun.Input) { in.Mode = "batch" }, 40001},
		{"stdin too large", func(in *coderun.Input) { in.Stdin = strings.Repeat("a", 65537) }, 40001},
		{"expected too large", func(in *coderun.Input) { in.ExpectedOutput = strings.Repeat("a", 65537) }, 40001},
		{"negative contest", func(in *coderun.Input) { in.ContestID = -1 }, 40001},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := customInput()
			tc.edit(&in)
			_, err := e.svc.Create(ctx, coderun.Viewer{UserID: 2}, 2, p.ID, in)
			assertCode(t, err, tc.code)
		})
	}
	assert.Empty(t, e.queue.ids)

	for _, typ := range []problem.Type{problem.TypeSpecial, problem.TypeInteractive, problem.TypeObjective} {
		t.Run(string(typ), func(t *testing.T) {
			other := publicProblem("type-" + string(typ))
			other.Type = typ
			e.createProblem(t, other)
			in := customInput()
			in.Mode = coderun.ModeCustom
			_, err := e.svc.Create(ctx, coderun.Viewer{UserID: 2}, 2, other.ID, in)
			assertCode(t, err, 40001)
		})
	}

	hidden := publicProblem("hidden-run")
	hidden.IsPublic = false
	e.createProblem(t, hidden)
	_, err := e.svc.Create(ctx, coderun.Viewer{UserID: 2}, 2, hidden.ID, customInput())
	assertCode(t, err, 40400)
	_, err = e.svc.Create(ctx, coderun.Viewer{UserID: 2}, 2, 999999, customInput())
	assertCode(t, err, 40400)
}

func TestCreateLimiterAndInfrastructureErrors(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	createUser(t, e.db, 3)
	p := e.createProblem(t, publicProblem("limit"))
	e.limiter.allow = false
	_, err := e.svc.Create(ctx, coderun.Viewer{UserID: 3}, 3, p.ID, customInput())
	assertCode(t, err, 42907)
	assert.Empty(t, e.queue.ids)
	var n int64
	require.NoError(t, e.db.Model(&coderun.CodeRun{}).Count(&n).Error)
	assert.Zero(t, n)

	e.limiter.allow = true
	e.limiter.err = errors.New("redis down")
	_, err = e.svc.Create(ctx, coderun.Viewer{UserID: 3}, 3, p.ID, customInput())
	require.Error(t, err)
	var appErr *httpx.AppError
	assert.False(t, errors.As(err, &appErr), "limiter outage must not become 429")
}

func TestCreateEnforcesPerUserConcurrencyAndQueueLength(t *testing.T) {
	t.Run("per-user active cap", func(t *testing.T) {
		e := newEnv(t)
		ctx := context.Background()
		createUser(t, e.db, 4)
		p := e.createProblem(t, publicProblem("concurrent"))
		first, err := e.svc.Create(ctx, coderun.Viewer{UserID: 4}, 4, p.ID, customInput())
		require.NoError(t, err)
		_, err = e.svc.Create(ctx, coderun.Viewer{UserID: 4}, 4, p.ID, customInput())
		assertCode(t, err, 42907)
		assert.Equal(t, []int64{first.ID}, e.queue.ids)
	})

	t.Run("global pending queue cap", func(t *testing.T) {
		e := newEnv(t, coderun.Options{MaxActivePerUser: 10, MaxQueueLength: 1})
		ctx := context.Background()
		createUser(t, e.db, 5)
		createUser(t, e.db, 6)
		p := e.createProblem(t, publicProblem("queue"))
		_, err := e.svc.Create(ctx, coderun.Viewer{UserID: 5}, 5, p.ID, customInput())
		require.NoError(t, err)
		_, err = e.svc.Create(ctx, coderun.Viewer{UserID: 6}, 6, p.ID, customInput())
		assertCode(t, err, 42908)
		assert.Len(t, e.queue.ids, 1)
	})
}

func TestCreateEnqueueFailureMarksSystemError(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	createUser(t, e.db, 8)
	p := e.createProblem(t, publicProblem("enqueue-fail"))
	e.queue.err = errors.New("redis down")
	_, err := e.svc.Create(ctx, coderun.Viewer{UserID: 8}, 8, p.ID, customInput())
	require.Error(t, err)

	var run coderun.CodeRun
	require.NoError(t, e.db.First(&run).Error)
	assert.Equal(t, coderun.StatusSystemError, run.Status)
	assert.NotEmpty(t, run.ErrorMessage)
	assert.NotNil(t, run.CompletedAt)
	assert.Equal(t, []int64{run.ID, run.ID}, e.pub.ids)
}

func TestCreateEnforcesContestAccessAndKeepsContext(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	createUser(t, e.db, 9)
	p := e.createProblem(t, publicProblem("contest-run"))
	now := time.Now()
	c := &contest.Contest{
		Title: "Contest", StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour),
		Mode: contest.ModeICPC, IsPublic: true, RegisterType: contest.RegisterOpen, CreatedBy: 1,
	}
	require.NoError(t, e.contests.Create(ctx, c, []contest.ContestProblem{
		{ProblemID: p.ID, DisplayID: "A", Score: 100},
	}))

	// The problem is locked by the running contest without contest context.
	withoutContest := customInput()
	_, err := e.svc.Create(ctx, coderun.Viewer{UserID: 9}, 9, p.ID, withoutContest)
	assertCode(t, err, 40400)

	// Not registered yet.
	in := customInput()
	in.ContestID = c.ID
	_, err = e.svc.Create(ctx, coderun.Viewer{UserID: 9}, 9, p.ID, in)
	assertCode(t, err, 40001)

	require.NoError(t, e.contests.AddParticipant(ctx, c.ID, 9))
	run, err := e.svc.Create(ctx, coderun.Viewer{UserID: 9}, 9, p.ID, in)
	require.NoError(t, err)
	require.NotNil(t, run.ContestID)
	assert.Equal(t, c.ID, *run.ContestID)

	// Contest managers may test hidden/locked contest problems without joining.
	createUser(t, e.db, 10)
	managerRun, err := e.svc.Create(ctx, coderun.Viewer{UserID: 10, CanManageContest: true}, 10, p.ID, in)
	require.NoError(t, err)
	assert.NotZero(t, managerRun.ID)

	require.NoError(t, e.db.Exec(
		`UPDATE contests SET start_time = ?, end_time = ? WHERE id = ?`,
		now.Add(-3*time.Hour), now.Add(-2*time.Hour), c.ID,
	).Error)
	_, err = e.svc.Create(ctx, coderun.Viewer{UserID: 9}, 9, p.ID, in)
	assertCode(t, err, 40001)
}

func TestDetailAndListAreIsolatedByUser(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	createUser(t, e.db, 11)
	createUser(t, e.db, 12)
	p := e.createProblem(t, publicProblem("isolation"))
	now := time.Now()
	run := &coderun.CodeRun{
		UserID: 11, ProblemID: p.ID, Language: coderun.LanguageCPP,
		Mode: coderun.ModeCustom, SourceCode: "code", Status: coderun.StatusAccepted,
		Result:    dbtypes.JSON[coderun.Result]{Data: coderun.Result{Cases: []coderun.CaseResult{}}},
		CreatedAt: now, CompletedAt: &now, TimeUsedMS: 5,
	}
	require.NoError(t, e.repo.CreateWithGuard(ctx, run, coderun.Limits{}))

	detail, err := e.svc.Detail(ctx, 11, run.ID)
	require.NoError(t, err)
	assert.Equal(t, "code", detail.SourceCode)

	_, err = e.svc.Detail(ctx, 12, run.ID)
	assertCode(t, err, 40400)
	_, err = e.svc.Detail(ctx, 11, 999999)
	assertCode(t, err, 40400)

	page, err := e.svc.List(ctx, 11, coderun.ListFilter{ProblemID: p.ID}, 1, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(1), page.Total)
	require.Len(t, page.Items, 1)
	assert.Equal(t, run.ID, page.Items[0].ID)

	other, err := e.svc.List(ctx, 12, coderun.ListFilter{ProblemID: p.ID}, 1, 20)
	require.NoError(t, err)
	assert.Zero(t, other.Total)
	assert.Empty(t, other.Items)
}

func TestCleanerFailsStaleAndDeletesExpiredRuns(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	createUser(t, e.db, 13)
	p := e.createProblem(t, publicProblem("cleanup"))
	now := time.Now()
	makeRun := func(status coderun.Status, created time.Time, completed *time.Time) *coderun.CodeRun {
		run := &coderun.CodeRun{
			UserID: 13, ProblemID: p.ID, Language: coderun.LanguageCPP,
			Mode: coderun.ModeCustom, SourceCode: "code", Status: status,
			Result:    dbtypes.JSON[coderun.Result]{Data: coderun.Result{Cases: []coderun.CaseResult{}}},
			CreatedAt: created, CompletedAt: completed,
		}
		require.NoError(t, e.repo.CreateWithGuard(ctx, run, coderun.Limits{}))
		return run
	}
	stalePending := makeRun(coderun.StatusPending, now.Add(-time.Hour), nil)
	staleJudging := makeRun(coderun.StatusJudging, now.Add(-time.Hour), nil)
	freshPending := makeRun(coderun.StatusPending, now.Add(-time.Minute), nil)
	oldDone := makeRun(coderun.StatusAccepted, now.Add(-10*24*time.Hour), ptrTime(now.Add(-10*24*time.Hour)))
	recentDone := makeRun(coderun.StatusAccepted, now.Add(-time.Hour), ptrTime(now.Add(-time.Hour)))

	cleaner := coderun.NewCleaner(e.repo)
	stale, deleted, err := cleaner.Cleanup(ctx, now)
	require.NoError(t, err)
	assert.Equal(t, int64(2), stale)
	assert.Equal(t, int64(1), deleted)

	reload := func(id int64) (*coderun.CodeRun, error) {
		return e.repo.FindByID(ctx, id)
	}
	got, err := reload(stalePending.ID)
	require.NoError(t, err)
	assert.Equal(t, coderun.StatusSystemError, got.Status)
	assert.NotNil(t, got.CompletedAt)
	got, err = reload(staleJudging.ID)
	require.NoError(t, err)
	assert.Equal(t, coderun.StatusSystemError, got.Status)
	got, err = reload(freshPending.ID)
	require.NoError(t, err)
	assert.Equal(t, coderun.StatusPending, got.Status)
	_, err = reload(oldDone.ID)
	assert.ErrorIs(t, err, coderun.ErrNotFound)
	_, err = reload(recentDone.ID)
	require.NoError(t, err)
}

func ptrTime(t time.Time) *time.Time { return &t }
