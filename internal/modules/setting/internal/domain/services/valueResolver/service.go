package valueResolver

import (
	"strconv"
	"sync"
	"time"

	"slogger/internal/modules/setting/internal/objects"
)

var once sync.Once
var instance *Service

type Service struct{}

func Get() *Service {
	once.Do(func() {
		instance = New()
	})

	return instance
}

func New() *Service {
	return &Service{}
}

func (s *Service) IsValid(definition *objects.SettingDefinition, value int) bool {
	if definition == nil {
		return false
	}

	return value >= definition.Min() && value <= definition.Max()
}

// ResolveStored parses a stored setting value and verifies it is within the allowed range.
// Out-of-range or non-integer rows are treated as unset so the caller falls back to default.
func (s *Service) ResolveStored(
	definition *objects.SettingDefinition,
	raw *objects.RawSetting,
) (*int, *time.Time) {
	if definition == nil || raw == nil {
		return nil, nil
	}

	parsed, err := strconv.Atoi(raw.Value())

	if err != nil || !s.IsValid(definition, parsed) {
		return nil, nil
	}

	return &parsed, raw.UpdatedAt()
}
