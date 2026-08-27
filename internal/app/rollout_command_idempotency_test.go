package app

import (
	"context"
	"dengta-field/internal/clock"
	"dengta-field/internal/domain"
	"dengta-field/internal/gateway"
	"dengta-field/internal/store"
	"io"
	"log/slog"
	"testing"
	"time"
)

func TestRepeatedRolloutCreatesCommandInNewScope(t *testing.T) {
	now := time.Date(2026, 8, 27, 9, 0, 0, 0, time.UTC)
	farmID := domain.NewID("farm")
	deviceID := domain.NewID("dev")
	versionID := domain.NewID("ver")
	oldRolloutID := domain.NewID("roll")
	newRolloutID := domain.NewID("roll")

	oldKey := "rollout:wave:1:device:" + deviceID.String() + ":version:" + versionID.String()
	oldCommand, err := domain.NewCommand(farmID, deviceID, domain.CommandApply, oldKey, now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	oldCommand.RolloutID = oldRolloutID
	oldCommand.TargetVersionID = versionID

	state := store.NewState()
	state.Devices[deviceID] = domain.Device{Metadata: domain.Metadata{ID: deviceID, Revision: 1}, FarmID: farmID, Status: domain.DeviceOnline}
	state.Commands[oldCommand.ID] = oldCommand
	state.Rollouts[oldRolloutID] = domain.Rollout{Metadata: domain.Metadata{ID: oldRolloutID, Revision: 2}, FarmID: farmID, TemplateVersionID: versionID, Status: domain.RolloutCompleted}
	state.Rollouts[newRolloutID] = domain.Rollout{
		Metadata: domain.Metadata{ID: newRolloutID, Revision: 1},
		FarmID: farmID,
		TemplateVersionID: versionID,
		Status: domain.RolloutReady,
		Waves: []domain.Wave{{Number: 1, Status: domain.WavePending, DeviceIDs: []domain.ID{deviceID}, Pending: 1}},
	}

	repo := store.NewMemoryRepository(state, nil)
	application := New(repo, clock.NewFixed(now), gateway.NewSimulator(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	started, err := application.StartRollout(context.Background(), newRolloutID, "release operator", 1)
	if err != nil {
		t.Fatal(err)
	}
	if started.Status != domain.RolloutRunning {
		t.Fatalf("status=%s, want running", started.Status)
	}

	_, commands, err := application.GetRollout(context.Background(), newRolloutID)
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != 1 {
		t.Fatalf("new rollout commands=%d, want 1", len(commands))
	}
	if commands[0].RolloutID != newRolloutID {
		t.Fatalf("command rollout=%s, want %s", commands[0].RolloutID, newRolloutID)
	}
	if commands[0].IdempotencyKey == oldCommand.IdempotencyKey {
		t.Fatalf("new rollout reused old idempotency key %q", commands[0].IdempotencyKey)
	}
}
