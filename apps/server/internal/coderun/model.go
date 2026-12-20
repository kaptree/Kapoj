package coderun

import (
	"time"

	"github.com/kaptree/kapoj/apps/server/internal/dbtypes"
)

// Status is the lifecycle state of one online code run. The values match
// submission statuses so the frontend can reuse its status tags and labels.
type Status string

const (
	StatusPending             Status = "pending"
	StatusJudging             Status = "judging"
	StatusAccepted            Status = "accepted"
	StatusWrongAnswer         Status = "wrong_answer"
	StatusTimeLimitExceeded   Status = "time_limit_exceeded"
	StatusMemoryLimitExceeded Status = "memory_limit_exceeded"
	StatusRuntimeError        Status = "runtime_error"
	StatusCompileError        Status = "compile_error"
	StatusSystemError         Status = "system_error"
)

// Terminal reports whether no further judging is expected.
func (s Status) Terminal() bool {
	switch s {
	case StatusAccepted, StatusWrongAnswer, StatusTimeLimitExceeded,
		StatusMemoryLimitExceeded, StatusRuntimeError, StatusCompileError,
		StatusSystemError:
		return true
	default:
		return false
	}
}

// Language is a supported programming language for online runs.
type Language string

const (
	LanguageC       Language = "c"
	LanguageCPP     Language = "cpp"
	LanguagePython3 Language = "python3"
	LanguageJava    Language = "java"
	LanguageGo      Language = "go"
)

// ValidCode reports whether l can be compiled and executed. Objective answers
// are not executable languages.
func (l Language) ValidCode() bool {
	switch l {
	case LanguageC, LanguageCPP, LanguagePython3, LanguageJava, LanguageGo:
		return true
	default:
		return false
	}
}

// Mode selects what an online run executes.
type Mode string

const (
	ModeCustom Mode = "custom"
	ModeSample Mode = "sample"
)

func (m Mode) Valid() bool {
	return m == ModeCustom || m == ModeSample
}

// CaseResult is one public sample execution result. It is also stored in
// code_runs.result.cases; hidden testcase data is never written here.
type CaseResult struct {
	Index           int    `json:"index"`
	Status          Status `json:"status"`
	TimeMS          int    `json:"timeMs"`
	CPUTimeMS       int    `json:"cpuMs"`
	MemoryKB        int    `json:"memoryKb"`
	Message         string `json:"message,omitempty"`
	Input           string `json:"input,omitempty"`
	ExpectedOutput  string `json:"expectedOutput,omitempty"`
	Output          string `json:"output,omitempty"`
	Stderr          string `json:"stderr,omitempty"`
	OutputTruncated bool   `json:"outputTruncated,omitempty"`
}

// Result is the JSON document persisted in code_runs.result. Custom runs use
// Output/Stderr; sample runs use Cases.
type Result struct {
	Output          string       `json:"output,omitempty"`
	Stderr          string       `json:"stderr,omitempty"`
	Message         string       `json:"message,omitempty"`
	OutputTruncated bool         `json:"outputTruncated,omitempty"`
	Cases           []CaseResult `json:"cases"`
}

func normalizeResult(r Result) Result {
	if r.Cases == nil {
		r.Cases = []CaseResult{}
	}
	return r
}

// CodeRun is one online execution record. It is deliberately separate from
// submissions so runs never touch submission statistics, ratings or contests.
type CodeRun struct {
	ID             int64                `gorm:"primaryKey"`
	UserID         int64                `gorm:"not null;index:idx_code_runs_user_created,priority:1"`
	ProblemID      int64                `gorm:"not null;index:idx_code_runs_problem_created,priority:1"`
	ContestID      *int64               `gorm:"index"`
	Language       Language             `gorm:"size:20;not null"`
	Mode           Mode                 `gorm:"size:20;not null"`
	SourceCode     string               `gorm:"column:source_code;type:text;not null"`
	Stdin          string               `gorm:"column:stdin;type:text;not null;default:''"`
	ExpectedOutput string               `gorm:"column:expected_output;type:text;not null;default:''"`
	Status         Status               `gorm:"size:30;not null;default:pending"`
	Result         dbtypes.JSON[Result] `gorm:"column:result;type:jsonb;not null;default:'{}'"`
	ErrorMessage   string               `gorm:"column:error_message;type:text;not null;default:''"`
	TimeUsedMS     int                  `gorm:"column:time_used_ms;not null;default:0"`
	CPUUsedMS      int                  `gorm:"column:cpu_time_ms;not null;default:0"`
	MemoryUsedKB   int                  `gorm:"column:memory_used_kb;not null;default:0"`
	CreatedAt      time.Time            `gorm:"type:timestamptz;not null;index:idx_code_runs_user_created,priority:2,sort:desc"`
	CompletedAt    *time.Time           `gorm:"type:timestamptz"`
}

func (CodeRun) TableName() string { return "code_runs" }
