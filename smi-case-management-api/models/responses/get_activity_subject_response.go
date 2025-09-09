package responses

type GetActivitySubject struct {
	Id     int     `json:"id"`
	Name   *string `json:"name"`
	Remark *string `json:"remark"`
}

func NewGetActivitySubject() *GetActivitySubject {
	return &GetActivitySubject{
		Name:   nil,
		Remark: nil,
	}
}
