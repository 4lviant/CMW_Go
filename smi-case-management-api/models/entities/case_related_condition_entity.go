package entities

import "time"

type CaseRelatedCondition struct {
	Id                 int        `json:"id"`
	CaseId             int        `json:"case_id"`
	RelatedConditionId int        `json:"related_condition_id"`
	CreateBy           *string    `json:"create_by"`
	CreateDate         *time.Time `json:"create_date"`
	UpdateBy           *string    `json:"update_by"`
	UpdateDate         *time.Time `json:"update_date"`
	IsDeleted          *bool      `json:"is_deleted"`

	RelatedCondition RelatedCondition `json:"related_condition"`
}

func NewCaseRelatedCondition() *CaseRelatedCondition {
	return &CaseRelatedCondition{
		CreateBy:         nil,
		CreateDate:       nil,
		UpdateBy:         nil,
		UpdateDate:       nil,
		IsDeleted:        nil,
		RelatedCondition: *NewRelatedCondition(),
	}
}
