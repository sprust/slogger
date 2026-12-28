package definitionFinder

import (
	"sync"

	"slogger/internal/config"
	"slogger/internal/modules/setting/entities"
	"slogger/internal/modules/setting/internal/objects"
)

var once sync.Once
var instance *Service

type Service struct {
	tracesLifetimeHours int
	logsNginxKeepDays   int
}

func Get() *Service {
	once.Do(func() {
		conf := config.Get().Setting()

		instance = New(
			conf.TracesLifetimeHours(),
			conf.LogsNginxKeepDays(),
		)
	})

	return instance
}

func New(tracesLifetimeHours int, logsNginxKeepDays int) *Service {
	return &Service{
		tracesLifetimeHours: tracesLifetimeHours,
		logsNginxKeepDays:   logsNginxKeepDays,
	}
}

func (s *Service) FindAll() []*objects.SettingDefinition {
	keys := entities.AllSettingKeys()
	definitions := make([]*objects.SettingDefinition, 0, len(keys))

	for _, key := range keys {
		if def := s.Find(key); def != nil {
			definitions = append(definitions, def)
		}
	}

	return definitions
}

func (s *Service) Find(key entities.SettingKey) *objects.SettingDefinition {
	switch key {
	case entities.SettingKeyTracesLifetimeHours:
		return objects.NewSettingDefinition(
			key,
			"TRACES_LIFETIME_HOURS",
			s.tracesLifetimeHours,
			1,
			8760,
			"How many hours traces are kept. It is also the longest period MCP tools may search.",
		)
	case entities.SettingKeyLogsNginxKeepDays:
		return objects.NewSettingDefinition(
			key,
			"LOGS_NGINX_KEEP_DAYS",
			s.logsNginxKeepDays,
			1,
			3650,
			"How many days nginx access logs are kept.",
		)
	default:
		return nil
	}
}
