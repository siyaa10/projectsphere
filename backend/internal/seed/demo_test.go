package seed_test

import (
	"context"
	"testing"

	"github.com/aurex/projectsphere/backend/internal/seed"
	"github.com/aurex/projectsphere/backend/internal/testutil"
)

func TestSeedDemoDataIdempotencyAndProductionGuard(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	// Production must be rejected
	if _, err := seed.SeedDemoData(ctx, env.Client, "production", env.Logger); err == nil {
		t.Fatal("expected demo seed to be blocked in production")
	}

	// First run creates demo org, 7 users, 3 projects, 12 tasks, and memberships
	first, err := seed.SeedDemoData(ctx, env.Client, "development", env.Logger)
	if err != nil {
		t.Fatalf("first demo seed failed: %v", err)
	}
	if first.UsersCreated != 7 || first.ProjectsCreated != 3 || first.TasksCreated != 12 {
		t.Fatalf("unexpected first seed counts: %+v", first)
	}

	// Second run must be completely idempotent (0 new records)
	second, err := seed.SeedDemoData(ctx, env.Client, "development", env.Logger)
	if err != nil {
		t.Fatalf("second demo seed failed: %v", err)
	}
	if second.UsersCreated != 0 || second.ProjectsCreated != 0 || second.MembersCreated != 0 || second.TasksCreated != 0 {
		t.Fatalf("expected 0 records created on idempotent re-run, got: %+v", second)
	}
}
