//nolint:testpackage // Integration tests share package-internal helpers and constructors.
package scheduler

import (
	"context"
	"testing"
	"time"

	"github.com/hitesh22rana/chronoverse/internal/pkg/testkit"
)

func TestIntegrationPausedWorkflowIsNotDispatched(t *testing.T) {
	ctx := context.Background()
	pg := testkit.Postgres(t)
	repo := New(&Config{BatchSize: 100}, pg)

	workflowID, jobID := seedUserWorkflowJob(ctx, t, pg, -time.Minute)
	if _, err := pg.Exec(ctx, `UPDATE workflows SET paused_at = now() AT TIME ZONE 'utc' WHERE id = $1`, workflowID); err != nil {
		t.Fatalf("pause: %v", err)
	}

	jobStatus := func() (status string) {
		t.Helper()
		if err := pg.QueryRow(ctx, `SELECT status FROM jobs WHERE id = $1`, jobID).Scan(&status); err != nil {
			t.Fatalf("fetch job: %v", err)
		}
		return status
	}

	if _, err := repo.Run(ctx); err != nil {
		t.Fatalf("Run while paused: %v", err)
	}
	if got := jobStatus(); got != "PENDING" {
		t.Fatalf("job status while paused = %q, want PENDING", got)
	}

	if _, err := pg.Exec(ctx, `UPDATE workflows SET paused_at = NULL WHERE id = $1`, workflowID); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if _, err := repo.Run(ctx); err != nil {
		t.Fatalf("Run after resume: %v", err)
	}
	if got := jobStatus(); got != "QUEUED" {
		t.Fatalf("job status after resume = %q, want QUEUED", got)
	}
}
