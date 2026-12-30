package manager

import (
	"testing"
	"time"

	"github.com/kylecarey2/kinfra/internal/state"
)

func TestWriteFailedDeploymentPreservesLastSuccess(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	before := state.AppState{
		Name:           "demo",
		Status:         state.Pending,
		TargetCommit:   "next",
		DeployedCommit: "previous",
		DeployedAt:     time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC),
	}
	current := &state.State{Apps: []state.AppState{before}}
	if err := writeFailedDeployment(current, &current.Apps[0]); err != nil {
		t.Fatalf("write failed deployment: %v", err)
	}

	// should presere status
	saved, err := state.ReadState()
	if err != nil {
		t.Fatalf("read saved state: %v", err)
	}
	got, err := saved.GetAppState(before.Name)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != state.Failed || got.FailedAt.IsZero() {
		t.Errorf("failure not recorded: status %q, failed at %v", got.Status, got.FailedAt)
	}
	if got.TargetCommit != before.TargetCommit || got.DeployedCommit != before.DeployedCommit || !got.DeployedAt.Equal(before.DeployedAt) {
		t.Errorf("saved target, deployed commit, and deployed time = %q, %q, %v; want %q, %q, %v",
			got.TargetCommit, got.DeployedCommit, got.DeployedAt, before.TargetCommit, before.DeployedCommit, before.DeployedAt)
	}
}
