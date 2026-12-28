package objects

type McpSettings struct {
	serverName  string
	endpointUrl string
}

func NewMcpSettings(serverName string, endpointUrl string) *McpSettings {
	return &McpSettings{
		serverName:  serverName,
		endpointUrl: endpointUrl,
	}
}

func (s *McpSettings) ServerName() string {
	return s.serverName
}

func (s *McpSettings) EndpointUrl() string {
	return s.endpointUrl
}
