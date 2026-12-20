package db

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/kaptree/kapoj/apps/judge/internal/model"
)

// CodeRunFinishInput is the terminal result of one online code run.
type CodeRunFinishInput struct {
	Status       model.Status
	Result       model.CodeRunResult
	ErrorMessage string
	TimeUsedMS   int
	CPUTimeMS    int
	MemoryUsedKB int
}

// ClaimCodeRun moves a pending/retrying run to judging and loads only the
// public problem fields needed to execute it. It never queries testcase rows
// or hidden testcase storage keys.
func (r *Repository) ClaimCodeRun(ctx context.Context, id int64) (*model.CodeRun, error) {
	var (
		run      model.CodeRun
		language string
		mode     string
	)
	err := r.pool.QueryRow(ctx, `
		UPDATE code_runs SET status = 'judging'
		WHERE id = $1 AND status IN ('pending', 'judging')
		RETURNING id, user_id, problem_id, language, mode, source_code, stdin, expected_output`, id,
	).Scan(&run.ID, &run.UserID, &run.ProblemID, &language, &mode, &run.Code, &run.Stdin,
		&run.ExpectedOutput)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSkip
	}
	if err != nil {
		return nil, err
	}
	run.Language = model.Language(language)
	run.Mode = model.CodeRunMode(mode)

	var samplesJSON []byte
	err = r.pool.QueryRow(ctx, `
		SELECT id, type, time_limit_ms, memory_limit_mb, samples_json
		FROM problems WHERE id = $1`, run.ProblemID,
	).Scan(&run.Problem.ID, &run.Problem.Type, &run.Problem.TimeLimitMS,
		&run.Problem.MemoryLimitMB, &samplesJSON)
	if err != nil {
		return nil, err
	}
	if len(samplesJSON) > 0 {
		if err := json.Unmarshal(samplesJSON, &run.Problem.Samples); err != nil {
			return nil, err
		}
	}
	if run.Problem.Samples == nil {
		run.Problem.Samples = []model.Sample{}
	}
	return &run, nil
}

// FinishCodeRun writes a terminal result. Like Finish it is idempotent and
// never touches submission counters, problem statistics or ratings.
func (r *Repository) FinishCodeRun(ctx context.Context, id int64, in CodeRunFinishInput) error {
	if in.Result.Cases == nil {
		in.Result.Cases = []model.CodeRunCaseResult{}
	}
	raw, err := json.Marshal(in.Result)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE code_runs SET
			status = $2::varchar,
			result = $3::jsonb,
			error_message = $4,
			time_used_ms = $5,
			cpu_time_ms = $6,
			memory_used_kb = $7,
			completed_at = now()
		WHERE id = $1 AND status = 'judging'`,
		id, string(in.Status), string(raw), in.ErrorMessage,
		in.TimeUsedMS, in.CPUTimeMS, in.MemoryUsedKB)
	return err
}

// MarkCodeRunSystemError terminates an open run after retries are exhausted.
func (r *Repository) MarkCodeRunSystemError(ctx context.Context, id int64, message string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE code_runs SET status = 'system_error', error_message = $2, completed_at = now()
		WHERE id = $1 AND status IN ('pending', 'judging')`, id, message)
	return err
}
