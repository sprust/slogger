package mcpHttp

type createMcpRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type updateMcpRequest struct {
	Name    string `json:"name" validate:"required,min=1,max=255"`
	Enabled *bool  `json:"enabled" validate:"required"`
}
