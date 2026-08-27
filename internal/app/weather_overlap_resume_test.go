package app

import (
	"context"
	"testing"
	"time"

	"dengta-field/internal/clock"
	"dengta-field/internal/domain"
	"dengta-field/internal/store"
)

func TestResolvingOverlappingWeatherKeepsRolloutPausedUntilClear(t *testing.T) {
	now := time.Date(2026, 8, 27, 14, 0, 0, 0, time.UTC)
	farmID := domain.ID("farm-weather")
	fieldID := domain.ID("field-weather")
	templateID := domain.ID("template-weather")
	versionID := domain.ID("version-weather")
	rolloutID := domain.ID("rollout-weather")
	firstEventID := domain.ID("weather-rain")
	secondEventID := domain.ID("weather-frost")

	state := store.NewState()
	state.Farms[farmID] = domain.Farm{Metadata: domain.Metadata{ID: farmID}, Active: true}
	state.Fields[fieldID] = domain.Field{Metadata: domain.Metadata{ID: fieldID}, FarmID: farmID, Status: domain.FieldActive}
	state.Templates[templateID] = domain.Template{
		Metadata: domain.Metadata{ID: templateID}, FarmID: farmID,
		Versions: []domain.TemplateVersion{{
			Metadata: domain.Metadata{ID: versionID}, TemplateID: templateID, Status: domain.TemplateApproved,
			Parameters: domain.IrrigationParameters{Weather: domain.WeatherProtection{
				PauseOnHeavyRain: true, PauseOnFrost: true, RainThresholdMM: 10,
			}},
		}},
	}
	state.Rollouts[rolloutID] = domain.Rollout{
		Metadata: domain.Metadata{ID: rolloutID, Revision: 4}, FarmID: farmID,
		TemplateVersionID: versionID, Status: domain.RolloutPausedWeather,
		Targets: []domain.RolloutTarget{{FieldID: fieldID}}, PauseReason: "weather protection",
	}
	state.WeatherEvents[firstEventID] = domain.WeatherEvent{
		Metadata: domain.Metadata{ID: firstEventID}, FarmID: farmID, FieldIDs: []domain.ID{fieldID},
		Kind: domain.WeatherHeavyRain, Severity: domain.SeverityCritical, SourceKey: "rain-overlap",
		StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), ObservedAt: now.Add(-time.Minute), RainfallMM: 30,
	}
	state.WeatherEvents[secondEventID] = domain.WeatherEvent{
		Metadata: domain.Metadata{ID: secondEventID}, FarmID: farmID, FieldIDs: []domain.ID{fieldID},
		Kind: domain.WeatherFrost, Severity: domain.SeverityWarning, SourceKey: "frost-overlap",
		StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), ObservedAt: now.Add(-time.Minute),
	}

	application := New(store.NewMemoryRepository(state, nil), clock.NewFixed(now), nil, nil)
	if _, err := application.ResolveWeather(context.Background(), firstEventID, "weather operator"); err != nil {
		t.Fatalf("resolve first weather event: %v", err)
	}
	rollout, _, err := application.GetRollout(context.Background(), rolloutID)
	if err != nil {
		t.Fatal(err)
	}
	if rollout.Status != domain.RolloutPausedWeather {
		t.Fatalf("rollout status after resolving one of two blockers = %q, want %q", rollout.Status, domain.RolloutPausedWeather)
	}

	if _, err := application.ResolveWeather(context.Background(), secondEventID, "weather operator"); err != nil {
		t.Fatalf("resolve final weather event: %v", err)
	}
	rollout, _, err = application.GetRollout(context.Background(), rolloutID)
	if err != nil {
		t.Fatal(err)
	}
	if rollout.Status != domain.RolloutRunning {
		t.Fatalf("rollout status after resolving all blockers = %q, want %q", rollout.Status, domain.RolloutRunning)
	}
}
