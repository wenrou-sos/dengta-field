package app

import (
	"context"
	"dengta-field/internal/clock"
	"dengta-field/internal/domain"
	"dengta-field/internal/store"
	"testing"
	"time"
)

func TestScheduledIrrigationTargetsControllerInScheduledField(t *testing.T) {
	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	farmID := domain.ID("farm-main")
	targetFieldID := domain.ID("field-z-target")
	otherFieldID := domain.ID("field-a-other")
	versionID := domain.ID("version-approved")
	scheduleID := domain.ID("schedule-target")
	correctControllerID := domain.ID("device-z-controller")

	state := store.NewState()
	state.Farms[farmID] = domain.Farm{Metadata: domain.Metadata{ID: farmID}, Active: true}
	state.Fields[targetFieldID] = domain.Field{Metadata: domain.Metadata{ID: targetFieldID}, FarmID: farmID, Status: domain.FieldActive}
	state.Fields[otherFieldID] = domain.Field{Metadata: domain.Metadata{ID: otherFieldID}, FarmID: farmID, Status: domain.FieldActive}
	state.Templates[domain.ID("template-main")] = domain.Template{
		Metadata: domain.Metadata{ID: domain.ID("template-main")}, FarmID: farmID,
		Versions: []domain.TemplateVersion{{
			Metadata: domain.Metadata{ID: versionID}, TemplateID: domain.ID("template-main"), Status: domain.TemplateApproved,
		}},
	}
	state.Schedules[scheduleID] = domain.IrrigationSchedule{
		Metadata: domain.Metadata{ID: scheduleID}, FarmID: farmID, FieldID: targetFieldID,
		TemplateVersionID: versionID, Timezone: "UTC", DaysOfWeek: []time.Weekday{now.Weekday()},
		StartMinute: 10 * 60, StartDate: "2026-08-01", Status: domain.ScheduleActive,
	}
	state.Devices[domain.ID("device-a-remote-controller")] = domain.Device{
		Metadata: domain.Metadata{ID: domain.ID("device-a-remote-controller")}, FarmID: farmID,
		FieldID: otherFieldID, Name: "A remote controller", Kind: domain.DeviceController, Status: domain.DeviceOnline,
	}
	state.Devices[domain.ID("device-a-target-sensor")] = domain.Device{
		Metadata: domain.Metadata{ID: domain.ID("device-a-target-sensor")}, FarmID: farmID,
		FieldID: targetFieldID, Name: "A target sensor", Kind: domain.DeviceSensor, Status: domain.DeviceOnline,
	}
	state.Devices[correctControllerID] = domain.Device{
		Metadata: domain.Metadata{ID: correctControllerID}, FarmID: farmID,
		FieldID: targetFieldID, Name: "Z target controller", Kind: domain.DeviceController, Status: domain.DeviceOnline,
	}

	application := New(store.NewMemoryRepository(state, nil), clock.NewFixed(now), nil, nil)
	dispatched, skipped, err := application.RunDueSchedules(context.Background(), time.Minute)
	if err != nil {
		t.Fatalf("run due schedules: %v", err)
	}
	if dispatched != 1 || skipped != 0 {
		t.Fatalf("unexpected execution counts: dispatched=%d skipped=%d", dispatched, skipped)
	}
	var commands []domain.Command
	if err := application.Repo.View(context.Background(), func(view store.View) error {
		commands = store.DueCommands(view.State(), now, 0)
		return nil
	}); err != nil {
		t.Fatalf("read commands: %v", err)
	}
	if len(commands) != 1 {
		t.Fatalf("expected one irrigation command, got %d", len(commands))
	}
	if commands[0].DeviceID != correctControllerID {
		t.Fatalf("irrigation command targeted %s, want controller %s in scheduled field", commands[0].DeviceID, correctControllerID)
	}
}
