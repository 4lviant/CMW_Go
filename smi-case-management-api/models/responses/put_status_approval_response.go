package responses

type PutStatusApproval struct {
	Id           int     `json:"id"`
	CaseStatusId int     `json:"caseStatusId"`
	Reason       *string `json:"reason"`
	UpdateBy     *string `json:"updatedBy"`
	UpdateDate   *string `json:"updatedDate" example:"2023-01-01T00:00:00.000Z"`
}

func NewPutStatusApproval() *PutStatusApproval {
	return &PutStatusApproval{
		Reason:     nil,
		UpdateBy:   nil,
		UpdateDate: nil,
	}
}
