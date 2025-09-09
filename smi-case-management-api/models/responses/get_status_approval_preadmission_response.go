package responses

type GetStatusApprovalPreAdmission struct {
	Id        int     `json:"id"`
	Name      string  `json:"name"`
	Code      *string `json:"code"`
	GroupName *string `json:"groupName"`
}

func NewGetStatusApprovalPreAdmission() *GetStatusApprovalPreAdmission {
	return &GetStatusApprovalPreAdmission{
		Code:      nil,
		GroupName: nil,
	}
}
