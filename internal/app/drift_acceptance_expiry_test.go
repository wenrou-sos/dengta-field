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

func TestAcceptedDriftReopensInPlaceAfterExpiry(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 12, 2, 0, 0, 0, time.UTC)
	clk := clock.NewFixed(now)
	repo := store.NewMemoryRepository(store.NewState(), nil)
	application := New(repo, clk, gateway.NewSimulator(), slog.New(slog.NewTextHandler(io.Discard, nil)))

	seed, err := application.SeedDemo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	devices, err := application.ListDevices(ctx, seed.FarmID)
	if err != nil || len(devices) == 0 {
		t.Fatalf("devices=%d err=%v", len(devices), err)
	}
	deviceID := devices[0].ID
	if err := repo.Update(ctx, func(tx store.Tx) error {
		device, err := tx.Device(deviceID)
		if err != nil {
			return err
		}
		device.ExpectedVersionID = seed.VersionID
		device.AppliedVersionID = domain.ID("version-outdated")
		device.AppliedDigest = "digest-outdated"
		tx.State().Devices[device.ID] = device
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	created, updated, err := application.ScanDrifts(ctx)
	if err != nil || created != 1 || updated != 0 {
		t.Fatalf("initial scan created=%d updated=%d err=%v", created, updated, err)
	}
	drifts, err := application.ListDrifts(ctx, seed.FarmID)
	if err != nil || len(drifts) != 1 {
		t.Fatalf("initial drifts=%d err=%v", len(drifts), err)
	}
	originalID := drifts[0].ID
	acceptedUntil := now.Add(time.Hour)
	if _, err := application.AcceptDrift(ctx, originalID, "值班工程师", "计划维护期间接受偏差", acceptedUntil); err != nil {
		t.Fatal(err)
	}

	clk.Advance(30 * time.Minute)
	created, updated, err = application.ScanDrifts(ctx)
	if err != nil || created != 0 || updated != 1 {
		t.Fatalf("pre-expiry scan created=%d updated=%d err=%v", created, updated, err)
	}
	drifts, err = application.ListDrifts(ctx, seed.FarmID)
	if err != nil || len(drifts) != 1 || drifts[0].Status != domain.DriftAccepted {
		t.Fatalf("pre-expiry drifts=%+v err=%v", drifts, err)
	}

	clk.Advance(31 * time.Minute)
	created, updated, err = application.ScanDrifts(ctx)
	if err != nil || created != 0 || updated != 1 {
		t.Fatalf("expiry scan created=%d updated=%d err=%v", created, updated, err)
	}
	drifts, err = application.ListDrifts(ctx, seed.FarmID)
	if err != nil {
		t.Fatal(err)
	}
	if len(drifts) != 1 {
		t.Fatalf("drift count after expiry=%d, want 1", len(drifts))
	}
	if drifts[0].ID != originalID || drifts[0].Status != domain.DriftOpen || drifts[0].AcceptedUntil != nil {
		t.Fatalf("expired drift=%+v, want original record reopened", drifts[0])
	}

	created, updated, err = application.ScanDrifts(ctx)
	if err != nil || created != 0 || updated != 1 {
		t.Fatalf("repeat scan created=%d updated=%d err=%v", created, updated, err)
	}
}
