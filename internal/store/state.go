package store

import (
	"dengta-field/internal/domain"
	"maps"
	"slices"
	"time"
)

const CurrentSchemaVersion = 1

type State struct {
	SchemaVersion int                                     `json:"schema_version"`
	Commit        uint64                                  `json:"commit"`
	SavedAt       time.Time                               `json:"saved_at"`
	Farms         map[domain.ID]domain.Farm               `json:"farms"`
	Fields        map[domain.ID]domain.Field              `json:"fields"`
	Devices       map[domain.ID]domain.Device             `json:"devices"`
	Templates     map[domain.ID]domain.Template           `json:"templates"`
	Rollouts      map[domain.ID]domain.Rollout            `json:"rollouts"`
	Commands      map[domain.ID]domain.Command            `json:"commands"`
	Reports       map[domain.ID]domain.DeviceReport       `json:"reports"`
	WeatherEvents map[domain.ID]domain.WeatherEvent       `json:"weather_events"`
	Drifts        map[domain.ID]domain.Drift              `json:"drifts"`
	Schedules     map[domain.ID]domain.IrrigationSchedule `json:"schedules"`
	ScheduleRuns  map[domain.ID]domain.ScheduleRun        `json:"schedule_runs"`
	Audits        []domain.AuditEvent                     `json:"audits"`
	Idempotency   map[string]domain.IdempotencyRecord     `json:"idempotency"`
	Observations  map[domain.ID]domain.SensorObservation  `json:"observations"`
	WaterUsage    map[domain.ID]domain.WaterUsage         `json:"water_usage"`
	Alerts        map[domain.ID]domain.Alert              `json:"alerts"`
}

func NewState() *State {
	return &State{
		SchemaVersion: CurrentSchemaVersion,
		Farms:         map[domain.ID]domain.Farm{}, Fields: map[domain.ID]domain.Field{}, Devices: map[domain.ID]domain.Device{},
		Templates: map[domain.ID]domain.Template{}, Rollouts: map[domain.ID]domain.Rollout{}, Commands: map[domain.ID]domain.Command{},
		Reports: map[domain.ID]domain.DeviceReport{}, WeatherEvents: map[domain.ID]domain.WeatherEvent{}, Drifts: map[domain.ID]domain.Drift{},
		Schedules: map[domain.ID]domain.IrrigationSchedule{}, ScheduleRuns: map[domain.ID]domain.ScheduleRun{}, Idempotency: map[string]domain.IdempotencyRecord{},
		Observations: map[domain.ID]domain.SensorObservation{}, WaterUsage: map[domain.ID]domain.WaterUsage{}, Alerts: map[domain.ID]domain.Alert{},
	}
}

func (s *State) Normalize() {
	if s.Farms == nil {
		s.Farms = map[domain.ID]domain.Farm{}
	}
	if s.Fields == nil {
		s.Fields = map[domain.ID]domain.Field{}
	}
	if s.Devices == nil {
		s.Devices = map[domain.ID]domain.Device{}
	}
	if s.Templates == nil {
		s.Templates = map[domain.ID]domain.Template{}
	}
	if s.Rollouts == nil {
		s.Rollouts = map[domain.ID]domain.Rollout{}
	}
	if s.Commands == nil {
		s.Commands = map[domain.ID]domain.Command{}
	}
	if s.Reports == nil {
		s.Reports = map[domain.ID]domain.DeviceReport{}
	}
	if s.WeatherEvents == nil {
		s.WeatherEvents = map[domain.ID]domain.WeatherEvent{}
	}
	if s.Drifts == nil {
		s.Drifts = map[domain.ID]domain.Drift{}
	}
	if s.Schedules == nil {
		s.Schedules = map[domain.ID]domain.IrrigationSchedule{}
	}
	if s.ScheduleRuns == nil {
		s.ScheduleRuns = map[domain.ID]domain.ScheduleRun{}
	}
	if s.Idempotency == nil {
		s.Idempotency = map[string]domain.IdempotencyRecord{}
	}
	if s.Observations == nil {
		s.Observations = map[domain.ID]domain.SensorObservation{}
	}
	if s.WaterUsage == nil {
		s.WaterUsage = map[domain.ID]domain.WaterUsage{}
	}
	if s.Alerts == nil {
		s.Alerts = map[domain.ID]domain.Alert{}
	}
}

func (s *State) Empty() bool {
	return len(s.Farms) == 0 && len(s.Fields) == 0 && len(s.Devices) == 0 && len(s.Templates) == 0
}

func (s *State) CloneCollections() *State {
	target := *s
	target.Farms = maps.Clone(s.Farms)
	target.Fields = cloneFields(s.Fields)
	target.Devices = cloneDevices(s.Devices)
	target.Templates = cloneTemplates(s.Templates)
	target.Rollouts = cloneRollouts(s.Rollouts)
	target.Commands = maps.Clone(s.Commands)
	target.Reports = maps.Clone(s.Reports)
	target.WeatherEvents = cloneWeatherEvents(s.WeatherEvents)
	target.Drifts = maps.Clone(s.Drifts)
	target.Schedules = cloneSchedules(s.Schedules)
	target.ScheduleRuns = maps.Clone(s.ScheduleRuns)
	target.Idempotency = cloneIdempotency(s.Idempotency)
	target.Observations = cloneObservations(s.Observations)
	target.WaterUsage = maps.Clone(s.WaterUsage)
	target.Alerts = maps.Clone(s.Alerts)
	target.Audits = slices.Clone(s.Audits)
	return &target
}

// 事务在克隆副本上执行时，可能通过元素指针（如 &template.Versions[i]、&rollout.Waves[i]）
// 原地改写嵌套集合的底层数组。以下 clone* 函数在复制顶层 map 之外，还复制聚合内部的
// slice 字段，避免共享底层数组导致失败事务泄漏到提交前的内存状态。

func cloneFields(source map[domain.ID]domain.Field) map[domain.ID]domain.Field {
	target := maps.Clone(source)
	for id, field := range target {
		field.Windows = slices.Clone(field.Windows)
		target[id] = field
	}
	return target
}

func cloneDevices(source map[domain.ID]domain.Device) map[domain.ID]domain.Device {
	target := maps.Clone(source)
	for id, device := range target {
		device.Capabilities.Features = slices.Clone(device.Capabilities.Features)
		target[id] = device
	}
	return target
}

func cloneTemplates(source map[domain.ID]domain.Template) map[domain.ID]domain.Template {
	target := maps.Clone(source)
	for id, template := range target {
		template.Versions = slices.Clone(template.Versions)
		target[id] = template
	}
	return target
}

func cloneRollouts(source map[domain.ID]domain.Rollout) map[domain.ID]domain.Rollout {
	target := maps.Clone(source)
	for id, rollout := range target {
		rollout.Targets = slices.Clone(rollout.Targets)
		rollout.Waves = slices.Clone(rollout.Waves)
		for index := range rollout.Waves {
			rollout.Waves[index].DeviceIDs = slices.Clone(rollout.Waves[index].DeviceIDs)
		}
		target[id] = rollout
	}
	return target
}

func cloneWeatherEvents(source map[domain.ID]domain.WeatherEvent) map[domain.ID]domain.WeatherEvent {
	target := maps.Clone(source)
	for id, event := range target {
		event.FieldIDs = slices.Clone(event.FieldIDs)
		target[id] = event
	}
	return target
}

func cloneSchedules(source map[domain.ID]domain.IrrigationSchedule) map[domain.ID]domain.IrrigationSchedule {
	target := maps.Clone(source)
	for id, schedule := range target {
		schedule.DaysOfWeek = slices.Clone(schedule.DaysOfWeek)
		target[id] = schedule
	}
	return target
}

func cloneIdempotency(source map[string]domain.IdempotencyRecord) map[string]domain.IdempotencyRecord {
	target := maps.Clone(source)
	for key, record := range target {
		record.Response = slices.Clone(record.Response)
		target[key] = record
	}
	return target
}

func cloneObservations(source map[domain.ID]domain.SensorObservation) map[domain.ID]domain.SensorObservation {
	target := maps.Clone(source)
	for id, observation := range target {
		observation.QualityReasons = slices.Clone(observation.QualityReasons)
		target[id] = observation
	}
	return target
}
