package responses

type GetDocSection struct {
	Id     int     `json:"id"`
	Name   *string `json:"name"`
	Remark *string `json:"remark"`
}

func NewGetDocSection() *GetDocSection {
	return &GetDocSection{
		Name:   nil,
		Remark: nil,
	}
}
