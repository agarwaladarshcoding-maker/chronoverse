//nolint:testpackage // Integration tests share package-internal helpers and constructors.
package workflows

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/hitesh22rana/chronoverse/internal/pkg/testkit"
)

func TestIntegrationSetWorkflowPaused(t *testing.T) {
	ctx := context.Background()
	pg := testkit.Postgres(t)
	repo := New(&Config{FetchLimit: 10}, pg, testkit.WorkflowPayloadCipher())
	fixture := seedWorkflowFixture(ctx, t, pg, repo, 3)

	pausedAt := func() string {
		t.Helper()
		res, err := repo.GetWorkflow(ctx, fixture.WorkflowID, fixture.UserID)
		if err != nil {
			t.Fatalf("GetWorkflow: %v", err)
		}
		return res.ToProto().GetPausedAt()
	}

	if err := repo.SetWorkflowPaused(ctx, fixture.WorkflowID, fixture.UserID, true); err != nil {
		t.Fatalf("pause: %v", err)
	}
	first := pausedAt()
	if first == "" {
		t.Fatal("paused_at is empty after pause")
	}
	if err := repo.SetWorkflowPaused(ctx, fixture.WorkflowID, fixture.UserID, true); err != nil {
		t.Fatalf("second pause: %v", err)
	}
	if got := pausedAt(); got != first {
		t.Fatalf("second pause moved paused_at from %s to %s", first, got)
	}

	list, err := repo.ListWorkflows(ctx, fixture.UserID, "", nil)
	if err != nil {
		t.Fatalf("ListWorkflows: %v", err)
	}
	if got := list.ToProto().GetWorkflows()[0].GetPausedAt(); got != first {
		t.Fatalf("listed paused_at = %q, want %q", got, first)
	}

	if err = repo.SetWorkflowPaused(ctx, fixture.WorkflowID, fixture.UserID, false); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if got := pausedAt(); got != "" {
		t.Fatalf("paused_at = %q after resume, want empty", got)
	}

	stranger := testkit.SeedUser(ctx, t, pg, "pause-stranger-"+fixtureTag()+"@chronoverse.test")
	err = repo.SetWorkflowPaused(ctx, fixture.WorkflowID, stranger, true)
	if status.Code(err) != codes.NotFound {
		t.Fatalf("another user's pause = %v, want NotFound", err)
	}

	if err = repo.TerminateWorkflow(ctx, fixture.WorkflowID, fixture.UserID); err != nil {
		t.Fatalf("terminate: %v", err)
	}
	err = repo.SetWorkflowPaused(ctx, fixture.WorkflowID, fixture.UserID, true)
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("pause after terminate = %v, want FailedPrecondition", err)
	}
}
