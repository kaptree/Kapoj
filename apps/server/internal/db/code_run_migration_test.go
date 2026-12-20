package db_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kaptree/kapoj/apps/server/internal/testutil"
)

func TestMigrateCreatesCodeRunSchema(t *testing.T) {
	g := testutil.PG(t)

	columns := []string{
		"id", "user_id", "problem_id", "contest_id", "language", "mode",
		"source_code", "stdin", "expected_output", "status", "result", "error_message",
		"time_used_ms", "cpu_time_ms", "memory_used_kb", "created_at", "completed_at",
	}
	for _, column := range columns {
		var exists bool
		require.NoError(t, g.Raw(`
			SELECT EXISTS(
				SELECT 1 FROM information_schema.columns
				WHERE table_schema = 'public' AND table_name = 'code_runs' AND column_name = ?
			)`, column).Scan(&exists).Error)
		assert.True(t, exists, "missing code_runs.%s", column)
	}

	indexes := []string{
		"idx_code_runs_user_created",
		"idx_code_runs_problem_created",
		"idx_code_runs_status_created",
	}
	for _, index := range indexes {
		var exists bool
		require.NoError(t, g.Raw(`
			SELECT EXISTS(
				SELECT 1 FROM pg_indexes
				WHERE schemaname = 'public' AND tablename = 'code_runs' AND indexname = ?
			)`, index).Scan(&exists).Error)
		assert.True(t, exists, "missing index %s", index)
	}
}
