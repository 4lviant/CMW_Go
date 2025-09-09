package entities

type RelatedCondition struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewRelatedCondition() *RelatedCondition {
	return &RelatedCondition{
		Name: nil,
	}
}
