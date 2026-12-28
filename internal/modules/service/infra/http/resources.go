package serviceHttp

import (
	"slogger/internal/modules/service/internal/objects"
	"slogger/pkg/foundation/httpserver/resource"
)

type ServiceResource struct {
	resource.Base

	Id   int    `json:"id"`
	Name string `json:"name"`
}

type ServiceDetailResource struct {
	resource.Base

	Id        int    `json:"id"`
	Name      string `json:"name"`
	UniqueKey string `json:"unique_key"`
	ApiToken  string `json:"api_token"`
	Position  int    `json:"position"`
	CreatedAt string `json:"created_at"`
}

func NewServiceResource(item *objects.RawService) *ServiceResource {
	return &ServiceResource{
		Id:   item.Id(),
		Name: item.Name(),
	}
}

func NewServiceDetailResource(item *objects.RawService) *ServiceDetailResource {
	return &ServiceDetailResource{
		Id:        item.Id(),
		Name:      item.Name(),
		UniqueKey: item.UniqueKey(),
		ApiToken:  item.ApiToken(),
		Position:  item.Position(),
		CreatedAt: resource.FormatDateTime(item.CreatedAt()),
	}
}
