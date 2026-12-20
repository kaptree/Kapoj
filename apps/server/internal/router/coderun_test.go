package router

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kaptree/kapoj/apps/server/internal/coderun"
	"github.com/kaptree/kapoj/apps/server/internal/config"
	"github.com/kaptree/kapoj/apps/server/internal/dbtypes"
	"github.com/kaptree/kapoj/apps/server/internal/problem"
	"github.com/kaptree/kapoj/apps/server/internal/storage"
	"github.com/kaptree/kapoj/apps/server/internal/testutil"
)

type codeRunQueue struct{ ids []int64 }

func (q *codeRunQueue) EnqueueCodeRun(_ context.Context, runID int64) error {
	q.ids = append(q.ids, runID)
	return nil
}

func TestRouterCodeRunAPIEndToEnd(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	g := testutil.PG(t)
	queue := &codeRunQueue{}
	h := New(Deps{
		DB: g, Redis: rdb, Storage: store,
		Config: &config.Config{
			JWTSecret:       strings.Repeat("s", 32),
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: time.Hour,
			SubmitCooldown:  time.Second,
			CodeRunCooldown: time.Second,
		},
		Enqueuer:        noopQueue{},
		CodeRunEnqueuer: queue,
	})

	repo := problem.NewGormRepository(g)
	p := &problem.Problem{
		Title: "Run Problem", Slug: "run-problem", StatementMD: "statement",
		Type: problem.TypeTraditional, Difficulty: 1, TimeLimitMS: 1000, MemoryLimitMB: 256,
		IsPublic: true, CreatedBy: 1,
	}
	require.NoError(t, repo.Create(context.Background(), p))
	require.NoError(t, repo.AddTestcase(context.Background(), &problem.Testcase{
		ProblemID: p.ID, InputFile: "a.in", OutputFile: "a.out", Score: 10,
	}))

	// Guests cannot create or read runs.
	w, resp := call(h, http.MethodPost, fmt.Sprintf("/api/problems/%d/runs", p.ID), "",
		`{"language":"cpp","code":"int main(){}","mode":"custom","stdin":"1\n"}`)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.EqualValues(t, 40100, resp["code"])
	w, _ = call(h, http.MethodGet, "/api/runs/1", "", "")
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	w, resp = call(h, http.MethodPost, "/api/auth/register", "",
		`{"username":"runner1","email":"runner1@example.com","password":"correct-horse"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	token1 := registerSession(t, resp)["accessToken"].(string)

	w, resp = call(h, http.MethodPost, fmt.Sprintf("/api/problems/%d/runs", p.ID), token1,
		`{"language":"cpp","code":"int main(){}","mode":"custom","stdin":"1\n"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	data := resp["data"].(map[string]any)
	runID := int64(data["id"].(float64))
	assert.Equal(t, "pending", data["status"])
	assert.Equal(t, []int64{runID}, queue.ids)

	var saved coderun.CodeRun
	require.NoError(t, g.First(&saved, runID).Error)
	assert.Equal(t, "1\n", saved.Stdin)
	assert.Equal(t, coderun.StatusPending, saved.Status)

	// Owner can read the detail; a different user gets 404 and an empty list.
	w, resp = call(h, http.MethodGet, fmt.Sprintf("/api/runs/%d", runID), token1, "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	detail := resp["data"].(map[string]any)
	assert.Equal(t, "int main(){}", detail["sourceCode"])
	assert.Equal(t, "1\n", detail["stdin"])

	w, resp = call(h, http.MethodGet, fmt.Sprintf("/api/runs?problemId=%d", p.ID), token1, "")
	require.Equal(t, http.StatusOK, w.Code)
	assert.EqualValues(t, 1, resp["data"].(map[string]any)["total"])

	w, resp = call(h, http.MethodPost, "/api/auth/register", "",
		`{"username":"runner2","email":"runner2@example.com","password":"correct-horse"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	token2 := registerSession(t, resp)["accessToken"].(string)

	w, resp = call(h, http.MethodGet, fmt.Sprintf("/api/runs/%d", runID), token2, "")
	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.EqualValues(t, 40400, resp["code"])

	w, resp = call(h, http.MethodGet, fmt.Sprintf("/api/runs?problemId=%d", p.ID), token2, "")
	require.Equal(t, http.StatusOK, w.Code)
	assert.EqualValues(t, 0, resp["data"].(map[string]any)["total"])

	// Sample mode without public samples is rejected.
	w, resp = call(h, http.MethodPost, fmt.Sprintf("/api/problems/%d/runs", p.ID), token1,
		`{"language":"cpp","code":"int main(){}","mode":"sample"}`)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.EqualValues(t, 40001, resp["code"])

	// Online runs must not create submissions or alter problem counters.
	var submissions, submitCount int
	require.NoError(t, g.Raw(`SELECT count(*) FROM submissions`).Scan(&submissions).Error)
	require.NoError(t, g.Raw(`SELECT submit_count FROM problems WHERE id = ?`, p.ID).Scan(&submitCount).Error)
	assert.Zero(t, submissions)
	assert.Zero(t, submitCount)
}

func TestRouterCodeRunSampleModeAndSpecialRejection(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	g := testutil.PG(t)
	queue := &codeRunQueue{}
	h := New(Deps{
		DB: g, Redis: rdb, Storage: store,
		Config: &config.Config{
			JWTSecret: strings.Repeat("s", 32), AccessTokenTTL: 15 * time.Minute,
			RefreshTokenTTL: time.Hour, SubmitCooldown: time.Second, CodeRunCooldown: time.Second,
		},
		Enqueuer: noopQueue{}, CodeRunEnqueuer: queue,
	})
	w, resp := call(h, http.MethodPost, "/api/auth/register", "",
		`{"username":"runner3","email":"runner3@example.com","password":"correct-horse"}`)
	require.Equal(t, http.StatusCreated, w.Code)
	token := registerSession(t, resp)["accessToken"].(string)

	repo := problem.NewGormRepository(g)
	p := &problem.Problem{
		Title: "Sample Problem", Slug: "sample-problem", StatementMD: "statement",
		Type: problem.TypeTraditional, Difficulty: 1, TimeLimitMS: 1000, MemoryLimitMB: 256,
		IsPublic: true, CreatedBy: 1,
		Samples: dbtypes.List[problem.Sample]{{Input: "1 2\n", Output: "3\n"}},
	}
	require.NoError(t, repo.Create(context.Background(), p))
	w, resp = call(h, http.MethodPost, fmt.Sprintf("/api/problems/%d/runs", p.ID), token,
		`{"language":"python3","code":"print(3)","mode":"sample"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Len(t, queue.ids, 1)

	special := &problem.Problem{
		Title: "Special Problem", Slug: "special-problem", StatementMD: "statement",
		Type: problem.TypeSpecial, Difficulty: 1, TimeLimitMS: 1000, MemoryLimitMB: 256,
		IsPublic: true, CreatedBy: 1,
	}
	require.NoError(t, repo.Create(context.Background(), special))
	w, resp = call(h, http.MethodPost, fmt.Sprintf("/api/problems/%d/runs", special.ID), token,
		`{"language":"cpp","code":"int main(){}","mode":"custom"}`)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.EqualValues(t, 40001, resp["code"])
}
