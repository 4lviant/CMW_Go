package entities

import (
	"time"
)

type ClaimDetail struct {
	Id               int        `json:"id"`
	ClaimId          int        `json:"claim_id"`
	BenefitId        int        `json:"plan_id"`
	ReasonCodeId     *int       `json:"reason_code_id"`
	AmountIncurred   float64    `json:"amount_incurred"`
	AmountCovered    float64    `json:"amount_covered"`
	AmountExcess     float64    `json:"amount_excess"`
	Remarks          *string    `json:"remarks"`
	Version          *int       `json:"version"`
	CreateBy         *string    `json:"create_by"`
	CreateDate       *time.Time `json:"create_date"`
	UpdateBy         *string    `json:"update_by"`
	UpdateDate       *time.Time `json:"update_date"`
	IsDeleted        bool       `json:"isDeleted"`
	MemberExcessPaid int        `json:"member_excess_paid"`
	Qty              int        `json:"qty"`
}

func NewClaimDetail() *ClaimDetail {
	return &ClaimDetail{
		ReasonCodeId: nil,
		Remarks:      nil,
		Version:      nil,
		CreateBy:     nil,
		CreateDate:   nil,
		UpdateBy:     nil,
		UpdateDate:   nil,
	}
}
