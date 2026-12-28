package parameters

type UpsertSettingParams struct {
	key   string
	value string
}

func NewUpsertSettingParams(key string, value string) *UpsertSettingParams {
	return &UpsertSettingParams{
		key:   key,
		value: value,
	}
}

func (p *UpsertSettingParams) Key() string {
	return p.key
}

func (p *UpsertSettingParams) Value() string {
	return p.value
}
