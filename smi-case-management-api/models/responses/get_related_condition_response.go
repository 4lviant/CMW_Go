package responses

type GetRelatedConditions struct {
	Id   int     `json:"id" example:"1"`
	Name *string `json:"name" example:"Related Condition 1"`
}

func NewGetRelatedConditions() *GetRelatedConditions {
	return &GetRelatedConditions{
		Name: nil,
	}
}
