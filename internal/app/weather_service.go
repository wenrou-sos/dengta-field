package app

import (
	"context"
	"dengta-field/internal/domain"
	"dengta-field/internal/store"
)

func (a *App) ListWeather(ctx context.Context, farmID domain.ID) ([]domain.WeatherEvent, error) {
	var result []domain.WeatherEvent
	err := a.Repo.View(ctx, func(view store.View) error {
		for _, event := range view.State().WeatherEvents {
			if event.FarmID == farmID {
				result = append(result, event)
			}
		}
		return nil
	})
	return result, err
}

func (a *App) RecordWeather(ctx context.Context, event domain.WeatherEvent, actor string) (domain.WeatherEvent, int, error) {
	now := a.Clock.Now()
	paused := 0
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		for _, existing := range tx.State().WeatherEvents {
			if existing.SourceKey == event.SourceKey {
				event = existing
				return nil
			}
		}
		if _, err := tx.Farm(event.FarmID); err != nil {
			return err
		}
		for _, fieldID := range event.FieldIDs {
			field, err := tx.Field(fieldID)
			if err != nil {
				return err
			}
			if field.FarmID != event.FarmID {
				return domain.NewError(domain.CodeInvalid, "天气事件包含其他农场地块")
			}
		}
		tx.State().WeatherEvents[event.ID] = event
		for id, rollout := range tx.State().Rollouts {
			if rollout.FarmID != event.FarmID || rollout.Status != domain.RolloutRunning {
				continue
			}
			version, err := tx.TemplateVersion(rollout.TemplateVersionID)
			if err != nil {
				continue
			}
			if domain.WeatherBlocksAnyTarget(version.Parameters, event, rollout.Targets, now) {
				if err := rollout.Pause("天气保护："+string(event.Kind), true, now); err == nil {
					tx.State().Rollouts[id] = rollout
					paused++
				}
			}
		}
		audit, err := domain.NewAudit(event.FarmID, actor, "weather.recorded", "weather_event", event.ID, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(audit.WithDetail("paused_rollouts", integer(paused)))
		return nil
	})
	return event, paused, err
}

func (a *App) ResolveWeather(ctx context.Context, id domain.ID, actor string) (domain.WeatherEvent, error) {
	now := a.Clock.Now()
	var result domain.WeatherEvent
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		event, err := tx.WeatherEvent(id)
		if err != nil {
			return err
		}
		if err := event.Resolve(now); err != nil {
			return err
		}
		tx.State().WeatherEvents[id] = event
		for rolloutID, rollout := range tx.State().Rollouts {
			if rollout.FarmID != event.FarmID || rollout.Status != domain.RolloutPausedWeather {
				continue
			}
			affected := false
			for _, target := range rollout.Targets {
				if event.Covers(target.FieldID) {
					affected = true
					break
				}
			}
			if !affected {
				continue
			}
			version, err := tx.TemplateVersion(rollout.TemplateVersionID)
			if err != nil {
				continue
			}
			if domain.AnyWeatherBlocksTargets(version.Parameters, farmWeatherEvents(tx.State(), rollout.FarmID), rollout.Targets, now) {
				continue
			}
			if err := rollout.Resume(now); err != nil {
				return err
			}
			tx.State().Rollouts[rolloutID] = rollout
		}
		audit, err := domain.NewAudit(event.FarmID, actor, "weather.resolved", "weather_event", id, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(audit)
		result = event
		return nil
	})
	return result, err
}

func (a *App) HasWeatherBlock(ctx context.Context, farmID, fieldID, versionID domain.ID) (bool, error) {
	blocked := false
	now := a.Clock.Now()
	err := a.Repo.View(ctx, func(view store.View) error {
		version, err := view.TemplateVersion(versionID)
		if err != nil {
			return err
		}
		for _, event := range store.ActiveWeatherForField(view.State(), farmID, fieldID, now) {
			if domain.WeatherBlocks(version.Parameters, event, now) {
				blocked = true
				break
			}
		}
		return nil
	})
	return blocked, err
}

// farmWeatherEvents 返回指定农场下当前记录的全部天气事件。
// 是否真正阻断由调用方依据模板参数与事件有效性（WeatherBlocks/ActiveAt）判断，
// 已解除或已过期的事件会被 WeatherBlocks 过滤掉，不参与恢复阻断判断。
func farmWeatherEvents(state *store.State, farmID domain.ID) []domain.WeatherEvent {
	var values []domain.WeatherEvent
	for _, event := range state.WeatherEvents {
		if event.FarmID == farmID {
			values = append(values, event)
		}
	}
	return values
}
