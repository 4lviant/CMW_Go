package requests

import "time"

type PutStatusApproval struct {
	StatusId   int        `json:"statusId"`
	Reason     *string    `json:"reason"`
	UpdateBy   *string    `json:"updateBy"`
	UpdateDate *time.Time `json:"updateDate" example:"2023-01-01T00:00:00.000Z"`
}

func NewPutStatusApproval() *PutStatusApproval {
	return &PutStatusApproval{
		Reason:     nil,
		UpdateBy:   nil,
		UpdateDate: nil,
	}
}
