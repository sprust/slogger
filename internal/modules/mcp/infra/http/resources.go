package mcpHttp

import (
	"slogger/internal/modules/mcp/internal/objects"
	"slogger/pkg/foundation/httpserver/resource"
)

type McpResource struct {
	resource.Base

	Id            int     `json:"id"`
	Name          string  `json:"name"`
	Token         string  `json:"token"`
	Enabled       bool    `json:"enabled"`
	RequestsCount int64   `json:"requests_count"`
	LastUsedAt    *string `json:"last_used_at"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type McpSettingsResource struct {
	resource.Base

	ServerName  string `json:"server_name"`
	EndpointUrl string `json:"endpoint_url"`
}

func NewMcpResource(item *objects.RawMcp) *McpResource {
	return &McpResource{
		Id:            item.Id(),
		Name:          item.Name(),
		Token:         item.Token(),
		Enabled:       item.Enabled(),
		RequestsCount: item.RequestsCount(),
		LastUsedAt:    resource.FormatNullableDateTime(item.LastUsedAt()),
		CreatedAt:     resource.FormatDateTime(item.CreatedAt()),
		UpdatedAt:     resource.FormatDateTime(item.UpdatedAt()),
	}
}

func NewMcpSettingsResource(settings *objects.McpSettings) *McpSettingsResource {
	return &McpSettingsResource{
		ServerName:  settings.ServerName(),
		EndpointUrl: settings.EndpointUrl(),
	}
}
