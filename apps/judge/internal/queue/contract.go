// Package queue holds the Asynq contract shared with the Web service.
package queue

const (
	TypeSubmission         = "judge:submission"
	TypeCodeRun            = "judge:code-run"
	TypeTestcaseGeneration = "judge:testcase-generation"
	QueueName              = "judge"
	// CodeRunQueueName is the dedicated queue for online runs, processed by a
	// separate worker pool so runs cannot starve formal contest submissions.
	CodeRunQueueName = "code-run"
)

// Payload is the JSON body of a judge task. Keep it in sync with apps/server.
type Payload struct {
	SubmissionID int64 `json:"submissionId"`
}

// CodeRunPayload is the JSON body of an online code-run task. Keep it in sync
// with apps/server.
type CodeRunPayload struct {
	CodeRunID int64 `json:"codeRunId"`
}

// TestcaseGenerationPayload is the JSON body of an AI testcase generation task.
// Keep it in sync with apps/server.
type TestcaseGenerationPayload struct {
	GenerationID int64 `json:"generationId"`
}
