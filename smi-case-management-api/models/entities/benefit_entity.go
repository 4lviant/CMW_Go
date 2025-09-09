package entities

type Benefit struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

func NewBenefit() *Benefit {
	return &Benefit{}
}
