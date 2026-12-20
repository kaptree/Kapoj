package pipeline

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/kaptree/kapoj/apps/judge/internal/db"
	"github.com/kaptree/kapoj/apps/judge/internal/model"
	"github.com/kaptree/kapoj/apps/judge/internal/sandbox"
	"github.com/kaptree/kapoj/apps/judge/internal/verdict"
)

const (
	// codeRunOutputLimitBytes bounds custom run output and each sample output.
	// Everything is truncated in the sandbox, so oversized output never reaches
	// the database or browser.
	codeRunOutputLimitBytes = 64 << 10
	// codeRunMaxOutputLimitBytes allows a public sample whose expected output
	// is larger than the default limit, without letting a user raise the cap.
	codeRunMaxOutputLimitBytes = 256 << 10
)

// RunCodeRun executes one online run. User errors (CE/RE/TLE/MLE/WA) are
// written as terminal states and return nil; infrastructure failures are
// returned so Asynq retries and the worker eventually records system_error.
func (p *Pipeline) RunCodeRun(ctx context.Context, runID int64) error {
	run, err := p.repo.ClaimCodeRun(ctx, runID)
	if errors.Is(err, db.ErrSkip) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("claim code run: %w", err)
	}
	p.publishCodeRun(ctx, run.ID)

	if run.Problem.Type != "traditional" {
		return p.finishCodeRun(ctx, run.ID, db.CodeRunFinishInput{
			Status:       model.StatusSystemError,
			ErrorMessage: "当前题型暂不支持在线运行",
			Result:       model.CodeRunResult{Cases: []model.CodeRunCaseResult{}},
		})
	}
	if !run.Language.Valid() {
		return fmt.Errorf("unsupported language %q", run.Language)
	}

	work, err := os.MkdirTemp("", "kapoj-code-run-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(work) }()

	compiled, err := p.sandbox.Compile(ctx, sandbox.CompileRequest{
		Language: string(run.Language), Source: []byte(run.Code),
	})
	if err != nil {
		return fmt.Errorf("compile code run: %w", err)
	}
	if compiled.ArtifactDir != "" {
		defer p.sandbox.Cleanup(compiled.ArtifactDir)
	}
	if compiled.Failed {
		return p.finishCodeRun(ctx, run.ID, db.CodeRunFinishInput{
			Status:       model.StatusCompileError,
			ErrorMessage: truncate(compiled.ErrorOutput, maxCompileMessageSize),
			Result:       model.CodeRunResult{Cases: []model.CodeRunCaseResult{}},
		})
	}

	if run.Mode == model.CodeRunModeSample {
		return p.runCodeRunSamples(ctx, work, run, compiled.ArtifactDir)
	}
	return p.runCodeRunCustom(ctx, work, run, compiled.ArtifactDir)
}

func (p *Pipeline) runCodeRunCustom(ctx context.Context, work string, run *model.CodeRun, artifactDir string) error {
	inputPath := filepath.Join(work, "input.txt")
	if err := os.WriteFile(inputPath, []byte(run.Stdin), 0o644); err != nil {
		return err
	}
	result, err := p.sandbox.Run(ctx, sandbox.RunRequest{
		Language: string(run.Language), ArtifactDir: artifactDir, InputPath: inputPath,
		TimeLimitMS: run.Problem.TimeLimitMS, MemoryLimitMB: run.Problem.MemoryLimitMB,
		OutputLimitBytes: codeRunOutputLimitBytes,
	})
	if err != nil {
		return fmt.Errorf("run code: %w", err)
	}
	status, message := codeRunStatus(run.Problem, result)
	if status == model.StatusAccepted && strings.TrimSpace(run.ExpectedOutput) != "" &&
		!verdict.Compare(result.Output, []byte(run.ExpectedOutput)) {
		status, message = model.StatusWrongAnswer, "答案错误"
	}
	return p.finishCodeRun(ctx, run.ID, db.CodeRunFinishInput{
		Status: status,
		Result: model.CodeRunResult{
			Output: string(result.Output), Stderr: string(result.Stderr),
			Message: message, OutputTruncated: result.OutputTruncated,
			Cases: []model.CodeRunCaseResult{},
		},
		TimeUsedMS: result.TimeMS, CPUTimeMS: result.CPUTimeMS, MemoryUsedKB: result.MemoryKB,
	})
}

func (p *Pipeline) runCodeRunSamples(ctx context.Context, work string, run *model.CodeRun, artifactDir string) error {
	samples := run.Problem.Samples
	if len(samples) == 0 {
		return p.finishCodeRun(ctx, run.ID, db.CodeRunFinishInput{
			Status:       model.StatusSystemError,
			ErrorMessage: "题目暂无公开样例",
			Result:       model.CodeRunResult{Cases: []model.CodeRunCaseResult{}},
		})
	}
	cases := make([]sandbox.RunCase, len(samples))
	for i := range samples {
		inputPath := filepath.Join(work, fmt.Sprintf("sample%d.in", i+1))
		if err := os.WriteFile(inputPath, []byte(samples[i].Input), 0o644); err != nil {
			return err
		}
		cases[i] = sandbox.RunCase{InputPath: inputPath}
	}
	results, err := p.sandbox.RunBatch(ctx, sandbox.RunBatchRequest{
		Language: string(run.Language), ArtifactDir: artifactDir, Cases: cases,
		TimeLimitMS: run.Problem.TimeLimitMS, MemoryLimitMB: run.Problem.MemoryLimitMB,
		OutputLimitBytes: sampleOutputLimit(samples),
	})
	if err != nil {
		return fmt.Errorf("run samples: %w", err)
	}
	if len(results) != len(samples) {
		return fmt.Errorf("run samples: expected %d results, got %d", len(samples), len(results))
	}

	out := make([]model.CodeRunCaseResult, 0, len(results))
	status := model.StatusAccepted
	timeMS, cpuMS, memoryKB := 0, 0, 0
	overallMessage := ""
	for i, result := range results {
		caseStatus, message := codeRunStatus(run.Problem, result)
		if caseStatus == model.StatusAccepted && !verdict.Compare(result.Output, []byte(samples[i].Output)) {
			caseStatus, message = model.StatusWrongAnswer, "答案错误"
		}
		if caseStatus != model.StatusAccepted && status == model.StatusAccepted {
			status, overallMessage = caseStatus, message
		}
		out = append(out, model.CodeRunCaseResult{
			Index: i + 1, Status: caseStatus,
			TimeMS: result.TimeMS, CPUTimeMS: result.CPUTimeMS, MemoryKB: result.MemoryKB,
			Message: message, Input: samples[i].Input, ExpectedOutput: samples[i].Output,
			Output: string(result.Output), Stderr: string(result.Stderr),
			OutputTruncated: result.OutputTruncated,
		})
		if result.TimeMS > timeMS {
			timeMS = result.TimeMS
		}
		if result.CPUTimeMS > cpuMS {
			cpuMS = result.CPUTimeMS
		}
		if result.MemoryKB > memoryKB {
			memoryKB = result.MemoryKB
		}
	}
	return p.finishCodeRun(ctx, run.ID, db.CodeRunFinishInput{
		Status:     status,
		Result:     model.CodeRunResult{Message: overallMessage, Cases: out},
		TimeUsedMS: timeMS, CPUTimeMS: cpuMS, MemoryUsedKB: memoryKB,
	})
}

func codeRunStatus(prob model.CodeRunProblem, run sandbox.RunResult) (model.Status, string) {
	switch {
	case run.TimedOut || (prob.TimeLimitMS > 0 && run.CPUTimeMS > prob.TimeLimitMS):
		return model.StatusTimeLimitExceeded, "运行超时"
	case run.OOMKilled || (run.ExitCode != 0 && looksLikeOOM(run.Stderr)):
		return model.StatusMemoryLimitExceeded, "内存超限"
	case run.OutputTruncated:
		return model.StatusWrongAnswer, "输出超过限制"
	case run.ExitCode != 0:
		message := truncate(string(run.Stderr), maxMessageBytes)
		if strings.TrimSpace(message) == "" {
			message = "运行错误"
		}
		return model.StatusRuntimeError, message
	default:
		return model.StatusAccepted, ""
	}
}

func sampleOutputLimit(samples []model.Sample) int {
	limit := codeRunOutputLimitBytes
	for _, sample := range samples {
		need := len(sample.Output) + 1024
		if need > limit {
			limit = need
		}
	}
	if limit > codeRunMaxOutputLimitBytes {
		limit = codeRunMaxOutputLimitBytes
	}
	return limit
}

func (p *Pipeline) finishCodeRun(ctx context.Context, runID int64, in db.CodeRunFinishInput) error {
	if err := p.repo.FinishCodeRun(ctx, runID, in); err != nil {
		return err
	}
	p.publishCodeRun(ctx, runID)
	return nil
}

func (p *Pipeline) publishCodeRun(ctx context.Context, runID int64) {
	pub, ok := p.publisher.(eventsCodeRunPublisher)
	if !ok {
		return
	}
	pub.PublishCodeRun(ctx, runID)
}

type eventsCodeRunPublisher interface {
	PublishCodeRun(ctx context.Context, runID int64)
}

// MarkCodeRunSystemError records the final failure after Asynq retries are
// exhausted, or when the judge infrastructure reports an unrecoverable error.
func (p *Pipeline) MarkCodeRunSystemError(ctx context.Context, runID int64, cause error) {
	message := "判题系统错误"
	if cause != nil {
		message = truncate(cause.Error(), maxMessageBytes)
	}
	if err := p.repo.MarkCodeRunSystemError(ctx, runID, message); err != nil {
		slog.Error("mark code run system error failed", "run_id", runID, "err", err)
		return
	}
	p.publishCodeRun(ctx, runID)
}
