package responses

type GetActivityCategory struct {
	Id     int     `json:"id"`
	Name   *string `json:"name"`
	Remark *string `json:"remark"`
}

func NewGetActivityCategory() *GetActivityCategory {
	return &GetActivityCategory{
		Name:   nil,
		Remark: nil,
	}
}
