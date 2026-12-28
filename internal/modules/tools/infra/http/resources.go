package toolsHttp

import (
	"slogger/internal/modules/tools/internal/objects"
	"slogger/pkg/foundation/httpserver/resource"
)

type ToolLinkResource struct {
	resource.Base

	Name string `json:"name"`
	Url  string `json:"url"`
}

func NewToolLinkResource(item *objects.ToolLink) *ToolLinkResource {
	return &ToolLinkResource{
		Name: item.Name(),
		Url:  item.Url(),
	}
}
