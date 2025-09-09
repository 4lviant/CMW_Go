package responses

type GetStatusApproval struct {
	Id        int     `json:"id"`
	Name      string  `json:"name"`
	Code      *string `json:"code"`
	GroupName *string `json:"groupName"`
}

func NewGetStatusApproval() *GetStatusApproval {
	return &GetStatusApproval{
		Code:      nil,
		GroupName: nil,
	}
}
