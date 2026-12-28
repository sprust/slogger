package serviceHttp

type serviceIdRequest struct {
	Id int `path:"id" json:"-"`
}

type createServiceRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type updateServiceRequest struct {
	Id   int    `path:"id" json:"-"`
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type sortServicesRequest struct {
	Ids *[]int `json:"ids" validate:"omitempty,unique"`
}
