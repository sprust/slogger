package serviceHttp

type createServiceRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type updateServiceRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type sortServicesRequest struct {
	Ids *[]int `json:"ids" validate:"omitempty,unique"`
}
