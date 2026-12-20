package coderun

import "time"

// Created is returned by POST /api/problems/:id/runs.
type Created struct {
	ID     int64  `json:"id"`
	Status Status `json:"status"`
}

func ToCreated(run *CodeRun) Created {
	return Created{ID: run.ID, Status: run.Status}
}

// ListItem is one row of GET /api/runs. Only the owner's rows are returned.
type ListItem struct {
	ID           int64      `json:"id"`
	UserID       int64      `json:"userId"`
	ProblemID    int64      `json:"problemId"`
	ContestID    *int64     `json:"contestId"`
	Language     Language   `json:"language"`
	Mode         Mode       `json:"mode"`
	Status       Status     `json:"status"`
	TimeUsedMS   int        `json:"timeUsedMs"`
	CPUUsedMS    int        `json:"cpuUsedMs"`
	MemoryUsedKB int        `json:"memoryUsedKb"`
	CreatedAt    time.Time  `json:"createdAt"`
	CompletedAt  *time.Time `json:"completedAt"`
}

// Detail is GET /api/runs/:id. The source and stdin are only returned to the
// run owner. Result only contains public sample or user-provided data.
type Detail struct {
	ListItem
	SourceCode     string `json:"sourceCode"`
	Stdin          string `json:"stdin"`
	ExpectedOutput string `json:"expectedOutput"`
	ErrorMessage   string `json:"errorMessage"`
	Result         Result `json:"result"`
}

func toListItem(run *CodeRun) ListItem {
	return ListItem{
		ID: run.ID, UserID: run.UserID, ProblemID: run.ProblemID,
		ContestID: run.ContestID, Language: run.Language, Mode: run.Mode,
		Status: run.Status, TimeUsedMS: run.TimeUsedMS, CPUUsedMS: run.CPUUsedMS,
		MemoryUsedKB: run.MemoryUsedKB, CreatedAt: run.CreatedAt, CompletedAt: run.CompletedAt,
	}
}

func ToDetail(run *CodeRun) Detail {
	return Detail{
		ListItem: toListItem(run), SourceCode: run.SourceCode, Stdin: run.Stdin,
		ExpectedOutput: run.ExpectedOutput, ErrorMessage: run.ErrorMessage,
		Result: normalizeResult(run.Result.Data),
	}
}
