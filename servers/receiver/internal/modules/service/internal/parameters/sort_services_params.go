package parameters

type SortServicesParams struct {
	ids []int
}

func NewSortServicesParams(ids []int) *SortServicesParams {
	copied := make([]int, len(ids))
	copy(copied, ids)

	return &SortServicesParams{
		ids: copied,
	}
}

func (p *SortServicesParams) Ids() []int {
	copied := make([]int, len(p.ids))
	copy(copied, p.ids)

	return copied
}
