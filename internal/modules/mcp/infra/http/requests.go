package mcpHttp

type mcpIdRequest struct {
	Id int `path:"id" json:"-"`
}

type createMcpRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type updateMcpRequest struct {
	Id      int    `path:"id" json:"-"`
	Name    string `json:"name" validate:"required,min=1,max=255"`
	Enabled *bool  `json:"enabled" validate:"required"`
}
