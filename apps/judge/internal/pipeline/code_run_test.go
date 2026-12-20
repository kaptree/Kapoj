package pipeline_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kaptree/kapoj/apps/judge/internal/model"
	"github.com/kaptree/kapoj/apps/judge/internal/sandbox"
	"github.com/kaptree/kapoj/apps/judge/internal/testutil"
)

type codeRunRow struct {
	Status       string
	Result       model.CodeRunResult
	ErrorMessage string
	TimeUsedMS   int
	CPUTimeMS    int
	MemoryUsedKB int
	CompletedAt  *time.Time
}

func readCodeRun(t *testing.T, pool *pgxpool.Pool, id int64) codeRunRow {
	t.Helper()
	var (
		row codeRunRow
		raw []byte
	)
	require.NoError(t, pool.QueryRow(context.Background(), `
		SELECT status, result, error_message, time_used_ms, cpu_time_ms, memory_used_kb, completed_at
		FROM code_runs WHERE id = $1`, id).
		Scan(&row.Status, &raw, &row.ErrorMessage, &row.TimeUsedMS, &row.CPUTimeMS, &row.MemoryUsedKB, &row.CompletedAt))
	require.NoError(t, json.Unmarshal(raw, &row.Result))
	return row
}

func setSamples(t *testing.T, pool *pgxpool.Pool, problemID int64, samples []model.Sample) {
	t.Helper()
	raw, err := json.Marshal(samples)
	require.NoError(t, err)
	_, err = pool.Exec(context.Background(),
		`UPDATE problems SET samples_json = $1::jsonb WHERE id = $2`, string(raw), problemID)
	require.NoError(t, err)
}

func TestRunCodeRunCustomAccepted(t *testing.T) {
	e := newEnv(t, "traditional")
	runID := testutil.InsertCodeRun(t, e.pool, e.userID, e.problem, "cpp", "custom", "int main(){}", "1 2\n")
	e.sb.compileFn = func(req sandbox.CompileRequest) (sandbox.CompileResult, error) {
		assert.Equal(t, "cpp", req.Language)
		assert.Equal(t, "int main(){}", string(req.Source))
		return sandbox.CompileResult{ArtifactDir: "/artifact"}, nil
	}
	e.sb.runFn = func(req sandbox.RunRequest) (sandbox.RunResult, error) {
		input, err := os.ReadFile(req.InputPath)
		require.NoError(t, err)
		assert.Equal(t, "1 2\n", string(input))
		assert.Equal(t, 1000, req.TimeLimitMS)
		assert.Equal(t, 256, req.MemoryLimitMB)
		assert.Equal(t, 64<<10, req.OutputLimitBytes)
		return sandbox.RunResult{
			Output: []byte("3\n"), Stderr: []byte("warning\n"), ExitCode: 0,
			TimeMS: 12, CPUTimeMS: 9, MemoryKB: 345,
		}, nil
	}

	require.NoError(t, e.pipe.RunCodeRun(context.Background(), runID))

	got := readCodeRun(t, e.pool, runID)
	assert.Equal(t, "accepted", got.Status)
	assert.Equal(t, "3\n", got.Result.Output)
	assert.Equal(t, "warning\n", got.Result.Stderr)
	assert.Empty(t, got.Result.Cases)
	assert.Empty(t, got.ErrorMessage)
	assert.Equal(t, 12, got.TimeUsedMS)
	assert.Equal(t, 9, got.CPUTimeMS)
	assert.Equal(t, 345, got.MemoryUsedKB)
	assert.NotNil(t, got.CompletedAt)
	assert.Equal(t, []int64{runID, runID}, e.pub.runIDs, "judging and terminal events are published")
	assert.Len(t, e.sb.cleaned, 1, "compiled artifacts are cleaned up")

	var submissions, submitCount, acceptCount int
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT count(*) FROM submissions`).Scan(&submissions))
	require.NoError(t, e.pool.QueryRow(context.Background(),
		`SELECT submit_count, accept_count FROM problems WHERE id = $1`, e.problem).
		Scan(&submitCount, &acceptCount))
	assert.Zero(t, submissions, "online runs must never create submissions")
	assert.Zero(t, submitCount, "online runs must not change submit_count")
	assert.Zero(t, acceptCount, "online runs must not change accept_count")
}

func TestRunCodeRunCustomExpectedOutputComparison(t *testing.T) {
	t.Run("match accepted", func(t *testing.T) {
		e := newEnv(t, "traditional")
		runID := testutil.InsertCodeRunWithExpected(t, e.pool, e.userID, e.problem,
			"cpp", "custom", "code", "1 2\n", "3\n")
		e.sb.runFn = func(sandbox.RunRequest) (sandbox.RunResult, error) {
			return sandbox.RunResult{Output: []byte("3 \r\n"), TimeMS: 5, MemoryKB: 100}, nil
		}
		require.NoError(t, e.pipe.RunCodeRun(context.Background(), runID))
		got := readCodeRun(t, e.pool, runID)
		assert.Equal(t, "accepted", got.Status)
		assert.Equal(t, "3 \r\n", got.Result.Output)
	})

	t.Run("mismatch wrong answer", func(t *testing.T) {
		e := newEnv(t, "traditional")
		runID := testutil.InsertCodeRunWithExpected(t, e.pool, e.userID, e.problem,
			"cpp", "custom", "code", "1 2\n", "3\n")
		e.sb.runFn = func(sandbox.RunRequest) (sandbox.RunResult, error) {
			return sandbox.RunResult{Output: []byte("4\n"), ExitCode: 0}, nil
		}
		require.NoError(t, e.pipe.RunCodeRun(context.Background(), runID))
		got := readCodeRun(t, e.pool, runID)
		assert.Equal(t, "wrong_answer", got.Status)
		assert.Contains(t, got.Result.Message, "答案错误")
	})
}

func TestRunCodeRunCompileError(t *testing.T) {
	e := newEnv(t, "traditional")
	runID := testutil.InsertCodeRun(t, e.pool, e.userID, e.problem, "cpp", "custom", "bad", "")
	e.sb.compileFn = func(sandbox.CompileRequest) (sandbox.CompileResult, error) {
		return sandbox.CompileResult{Failed: true, ErrorOutput: "syntax error near bad"}, nil
	}

	require.NoError(t, e.pipe.RunCodeRun(context.Background(), runID))

	got := readCodeRun(t, e.pool, runID)
	assert.Equal(t, "compile_error", got.Status)
	assert.Contains(t, got.ErrorMessage, "syntax error")
	assert.Empty(t, got.Result.Cases)
	assert.Empty(t, e.sb.runs, "compile errors must not execute user code")
	assert.Equal(t, []int64{runID, runID}, e.pub.runIDs)
}

func TestRunCodeRunRuntimeAndLimitVerdicts(t *testing.T) {
	tests := []struct {
		name       string
		run        sandbox.RunResult
		wantStatus string
		wantMsg    string
	}{
		{
			name:       "runtime error",
			run:        sandbox.RunResult{ExitCode: 1, Stderr: []byte("boom\n")},
			wantStatus: "runtime_error",
			wantMsg:    "boom",
		},
		{
			name:       "timeout",
			run:        sandbox.RunResult{TimedOut: true, ExitCode: -1, TimeMS: 1001},
			wantStatus: "time_limit_exceeded",
			wantMsg:    "运行超时",
		},
		{
			name:       "oom killed",
			run:        sandbox.RunResult{ExitCode: 137, OOMKilled: true},
			wantStatus: "memory_limit_exceeded",
			wantMsg:    "内存超限",
		},
		{
			name:       "oom marker",
			run:        sandbox.RunResult{ExitCode: 1, Stderr: []byte("MemoryError")},
			wantStatus: "memory_limit_exceeded",
			wantMsg:    "内存超限",
		},
		{
			name:       "output truncated",
			run:        sandbox.RunResult{Output: []byte("xxxx"), OutputTruncated: true},
			wantStatus: "wrong_answer",
			wantMsg:    "输出超过限制",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t, "traditional")
			runID := testutil.InsertCodeRun(t, e.pool, e.userID, e.problem, "cpp", "custom", "code", "")
			e.sb.runFn = func(sandbox.RunRequest) (sandbox.RunResult, error) {
				return tt.run, nil
			}
			require.NoError(t, e.pipe.RunCodeRun(context.Background(), runID))
			got := readCodeRun(t, e.pool, runID)
			assert.Equal(t, tt.wantStatus, got.Status)
			assert.Contains(t, got.Result.Message, tt.wantMsg)
		})
	}
}

func TestRunCodeRunSamplesCompareAllAndNeverTouchHiddenCases(t *testing.T) {
	e := newEnv(t, "traditional")
	// Refer to testcase files that do not exist: sample runs must only read
	// problems.samples_json and never attempt to open hidden testcase storage.
	testutil.InsertTestcase(t, e.pool, e.problem, "hidden/missing.in", "hidden/missing.out", 10, 1)
	samples := []model.Sample{
		{Input: "1 2\n", Output: "3\n"},
		{Input: "2 3\n", Output: "5\n"},
	}
	setSamples(t, e.pool, e.problem, samples)
	runID := testutil.InsertCodeRun(t, e.pool, e.userID, e.problem, "cpp", "sample", "code", "ignored")

	e.sb.runBatchFn = func(req sandbox.RunBatchRequest) ([]sandbox.RunResult, error) {
		require.Len(t, req.Cases, 2)
		first, err := os.ReadFile(req.Cases[0].InputPath)
		require.NoError(t, err)
		second, err := os.ReadFile(req.Cases[1].InputPath)
		require.NoError(t, err)
		assert.Equal(t, "1 2\n", string(first))
		assert.Equal(t, "2 3\n", string(second))
		assert.Equal(t, 64<<10, req.OutputLimitBytes)
		return []sandbox.RunResult{
			{Output: []byte("3\n"), TimeMS: 5, CPUTimeMS: 3, MemoryKB: 100},
			{Output: []byte("4\n"), TimeMS: 8, CPUTimeMS: 6, MemoryKB: 200},
		}, nil
	}

	require.NoError(t, e.pipe.RunCodeRun(context.Background(), runID))

	got := readCodeRun(t, e.pool, runID)
	assert.Equal(t, "wrong_answer", got.Status)
	require.Len(t, got.Result.Cases, 2)
	assert.Equal(t, 1, got.Result.Cases[0].Index)
	assert.Equal(t, "accepted", string(got.Result.Cases[0].Status))
	assert.Equal(t, "1 2\n", got.Result.Cases[0].Input)
	assert.Equal(t, "3\n", got.Result.Cases[0].ExpectedOutput)
	assert.Equal(t, "3\n", got.Result.Cases[0].Output)
	assert.Equal(t, 2, got.Result.Cases[1].Index)
	assert.Equal(t, "wrong_answer", string(got.Result.Cases[1].Status))
	assert.Equal(t, "5\n", got.Result.Cases[1].ExpectedOutput)
	assert.Equal(t, "4\n", got.Result.Cases[1].Output)
	assert.Equal(t, 8, got.TimeUsedMS)
	assert.Equal(t, 6, got.CPUTimeMS)
	assert.Equal(t, 200, got.MemoryUsedKB)
}

func TestRunCodeRunSamplesAccepted(t *testing.T) {
	e := newEnv(t, "traditional")
	setSamples(t, e.pool, e.problem, []model.Sample{
		{Input: "1 2\n", Output: "3\n"},
		{Input: "4 5\n", Output: "9\n"},
	})
	runID := testutil.InsertCodeRun(t, e.pool, e.userID, e.problem, "python3", "sample", "print(3)", "")
	e.sb.runBatchFn = func(req sandbox.RunBatchRequest) ([]sandbox.RunResult, error) {
		return []sandbox.RunResult{
			{Output: []byte("3 \r\n"), TimeMS: 3, MemoryKB: 80},
			{Output: []byte("9\n"), TimeMS: 4, MemoryKB: 90},
		}, nil
	}
	require.NoError(t, e.pipe.RunCodeRun(context.Background(), runID))
	got := readCodeRun(t, e.pool, runID)
	assert.Equal(t, "accepted", got.Status)
	require.Len(t, got.Result.Cases, 2)
	assert.Equal(t, "accepted", string(got.Result.Cases[0].Status))
	assert.Equal(t, "accepted", string(got.Result.Cases[1].Status))
}

func TestRunCodeRunRejectsUnsupportedProblemType(t *testing.T) {
	e := newEnv(t, "special")
	runID := testutil.InsertCodeRun(t, e.pool, e.userID, e.problem, "cpp", "custom", "code", "")
	require.NoError(t, e.pipe.RunCodeRun(context.Background(), runID))
	got := readCodeRun(t, e.pool, runID)
	assert.Equal(t, "system_error", got.Status)
	assert.Contains(t, got.ErrorMessage, "不支持")
	assert.Empty(t, e.sb.compiles)
	assert.Empty(t, e.sb.runs)
	assert.NotNil(t, got.CompletedAt)
}

func TestRunCodeRunInfrastructureErrorLeavesJudging(t *testing.T) {
	e := newEnv(t, "traditional")
	runID := testutil.InsertCodeRun(t, e.pool, e.userID, e.problem, "cpp", "custom", "code", "")
	e.sb.runFn = func(sandbox.RunRequest) (sandbox.RunResult, error) {
		return sandbox.RunResult{}, assert.AnError
	}
	err := e.pipe.RunCodeRun(context.Background(), runID)
	require.Error(t, err)
	got := readCodeRun(t, e.pool, runID)
	assert.Equal(t, "judging", got.Status)
	assert.Nil(t, got.CompletedAt)
	assert.Equal(t, []int64{runID}, e.pub.runIDs, "only the judging event is published before retry")
}

func TestRunCodeRunOutputLimitScalesForLargeSampleExpectedOutput(t *testing.T) {
	e := newEnv(t, "traditional")
	large := strings.Repeat("x", 100<<10)
	setSamples(t, e.pool, e.problem, []model.Sample{{Input: "1\n", Output: large}})
	runID := testutil.InsertCodeRun(t, e.pool, e.userID, e.problem, "cpp", "sample", "code", "")
	e.sb.runBatchFn = func(req sandbox.RunBatchRequest) ([]sandbox.RunResult, error) {
		assert.Equal(t, len(large)+1024, req.OutputLimitBytes)
		return []sandbox.RunResult{{Output: []byte(large)}}, nil
	}
	require.NoError(t, e.pipe.RunCodeRun(context.Background(), runID))
	got := readCodeRun(t, e.pool, runID)
	assert.Equal(t, "accepted", got.Status)
}
