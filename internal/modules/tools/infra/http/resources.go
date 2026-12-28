package toolsHttp

import "slogger/internal/modules/tools/internal/objects"

type toolLinkResource struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func makeToolLinkResources(items []*objects.ToolLink) []toolLinkResource {
	resources := make([]toolLinkResource, 0, len(items))

	for _, item := range items {
		resources = append(resources, toolLinkResource{
			Name: item.Name(),
			Url:  item.Url(),
		})
	}

	return resources
}
