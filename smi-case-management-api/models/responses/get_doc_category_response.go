package responses

type GetDocCategory struct {
	Id     int     `json:"id"`
	Name   *string `json:"name"`
	Remark *string `json:"remark"`
}

func NewGetDocCategory() *GetDocCategory {
	return &GetDocCategory{
		Name:   nil,
		Remark: nil,
	}
}
