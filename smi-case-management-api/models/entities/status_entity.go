package entities

type Status struct {
	Id         int     `json:"id"`
	Name       string  `json:"name"`
	Code       *string `json:"code"`
	GroupName  *string `json:"group_name"`
	StatusDesc *string `json:"status_desc"`
}

func NewStatus() *Status {
	return &Status{
		Code:       nil,
		GroupName:  nil,
		StatusDesc: nil,
	}
}
