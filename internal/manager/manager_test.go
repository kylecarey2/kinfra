package manager

import (
	"testing"
	"time"

	"github.com/kylecarey2/kinfra/internal/state"
)

func TestDecideSync(t *testing.T) {
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	deployed := state.AppState{Status: state.Deployed, DeployedCommit: "old"}
	failed := state.AppState{
		Status:         state.Failed,
		DeployedCommit: "old",
		TargetCommit:   "failed",
		FailedAt:       now.Add(-14 * time.Minute),
	}
	expired := failed
	expired.FailedAt = now.Add(-15 * time.Minute) // set to 15 minutes ago (end of timeout)

	tests := []struct {
		name   string
		app    state.AppState
		commit string
		want   syncDecision
	}{
		{"already deployed", deployed, "old", syncUnchanged},
		{"branch moved", deployed, "new", syncDeploy},
		{"failed commit in cooldown", failed, "failed", syncCoolingDown},
		{"new commit during cooldown", failed, "new", syncDeploy},
		{"failed commit at cooldown expiry", expired, "failed", syncDeploy},
	}
	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			if got := decideSync(&tst.app, tst.commit, now); got != tst.want {
				t.Errorf("decideSync() = %v, want %v", got, tst.want)
			}
		})
	}
}
