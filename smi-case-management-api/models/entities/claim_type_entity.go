package entities

type ClaimType struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
	Description *string `json:"description"`
}

func NewClaimType() *ClaimType {
	return &ClaimType{
		Name: nil,
	}
}
