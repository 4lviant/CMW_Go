package responses

type GetProviderList struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetProviderList() *GetProviderList {
	return &GetProviderList{
		Name: nil,
	}
}
