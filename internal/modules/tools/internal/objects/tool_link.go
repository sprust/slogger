package objects

type ToolLink struct {
	name string
	url  string
}

func NewToolLink(name string, url string) *ToolLink {
	return &ToolLink{
		name: name,
		url:  url,
	}
}

func (t *ToolLink) Name() string {
	return t.name
}

func (t *ToolLink) Url() string {
	return t.url
}
