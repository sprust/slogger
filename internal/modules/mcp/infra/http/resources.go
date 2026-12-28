package mcpHttp

import (
	"time"

	"slogger/internal/modules/mcp/internal/objects"
)

const dateTimeFormat = "2006-01-02 15:04:05"

type mcpResource struct {
	Id            int     `json:"id"`
	Name          string  `json:"name"`
	Token         string  `json:"token"`
	Enabled       bool    `json:"enabled"`
	RequestsCount int64   `json:"requests_count"`
	LastUsedAt    *string `json:"last_used_at"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type mcpSettingsResource struct {
	ServerName  string `json:"server_name"`
	EndpointUrl string `json:"endpoint_url"`
}

func makeMcpResource(item *objects.RawMcp) mcpResource {
	return mcpResource{
		Id:            item.Id(),
		Name:          item.Name(),
		Token:         item.Token(),
		Enabled:       item.Enabled(),
		RequestsCount: item.RequestsCount(),
		LastUsedAt:    formatNullableDateTime(item.LastUsedAt()),
		CreatedAt:     formatDateTime(item.CreatedAt()),
		UpdatedAt:     formatDateTime(item.UpdatedAt()),
	}
}

func makeMcpResources(items []*objects.RawMcp) []mcpResource {
	resources := make([]mcpResource, 0, len(items))

	for _, item := range items {
		resources = append(resources, makeMcpResource(item))
	}

	return resources
}

func makeMcpSettingsResource(settings *objects.McpSettings) mcpSettingsResource {
	return mcpSettingsResource{
		ServerName:  settings.ServerName(),
		EndpointUrl: settings.EndpointUrl(),
	}
}

func formatDateTime(value *time.Time) string {
	if value == nil {
		return ""
	}

	return value.UTC().Format(dateTimeFormat)
}

func formatNullableDateTime(value *time.Time) *string {
	if value == nil {
		return nil
	}

	formatted := value.UTC().Format(dateTimeFormat)

	return &formatted
}
