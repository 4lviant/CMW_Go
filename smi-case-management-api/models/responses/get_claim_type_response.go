package responses

type GetClaimType struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetClaimType() *GetClaimType {
	return &GetClaimType{
		Name: nil,
	}
}
