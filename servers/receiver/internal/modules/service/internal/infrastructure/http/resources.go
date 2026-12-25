package serviceHttp

import "slogger/internal/modules/service/internal/objects"

const dateTimeLayout = "2006-01-02 15:04:05"

type ServiceResource struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type ServiceDetailResource struct {
	Id        int    `json:"id"`
	Name      string `json:"name"`
	UniqueKey string `json:"unique_key"`
	ApiToken  string `json:"api_token"`
	Position  int    `json:"position"`
	CreatedAt string `json:"created_at"`
}

func makeServiceResources(items []*objects.RawService) []ServiceResource {
	result := make([]ServiceResource, 0, len(items))

	for _, item := range items {
		result = append(result, ServiceResource{
			Id:   item.Id(),
			Name: item.Name(),
		})
	}

	return result
}

func makeServiceDetailResource(item *objects.RawService) ServiceDetailResource {
	createdAt := ""
	if item.CreatedAt() != nil {
		createdAt = item.CreatedAt().UTC().Format(dateTimeLayout)
	}

	return ServiceDetailResource{
		Id:        item.Id(),
		Name:      item.Name(),
		UniqueKey: item.UniqueKey(),
		ApiToken:  item.ApiToken(),
		Position:  item.Position(),
		CreatedAt: createdAt,
	}
}
