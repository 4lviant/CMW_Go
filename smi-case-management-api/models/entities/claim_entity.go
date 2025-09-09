package entities

import (
	"time"
)

type Claim struct {
	Id                         *int       `json:"id"`
	CaseId                     int        `json:"case_id"`
	PlanId                     int        `json:"plan_id"`
	ClaimProcessStatusId       int        `json:"claim_process_status_id"`
	ClaimNo                    *string    `json:"claim_no"`
	ClaimNoInternal            *string    `json:"claim_no_internal"`
	AmountIncurred             float64    `json:"amount_incurred"`
	AmountCovered              float64    `json:"amount_covered"`
	AmountExcess               float64    `json:"amount_excess"`
	ReasonCodeId               *int       `json:"reason_code_id"`
	Remarks                    *string    `json:"remarks"`
	Version                    *int       `json:"version"`
	ProviderInvoiceNo          *string    `json:"provider_invoice_no"`
	ProviderExcessPaid         *int       `json:"provider_excess_paid"`
	CreateBy                   *string    `json:"create_by"`
	CreateDate                 time.Time  `json:"create_date"`
	UpdateBy                   *string    `json:"update_by"`
	UpdateDate                 time.Time  `json:"update_date"`
	IsDeleted                  bool       `json:"isDeleted"`
	BN                         *string    `json:"bn"`
	PaymentOpenDate            *time.Time `json:"payment_open_date"`
	PaymentOpenDateUser        *string    `json:"payment_open_date_user"`
	PaymentRequestDate         *time.Time `json:"payment_request_date"`
	PaymentRequestDateUser     *string    `json:"payment_request_date_user"`
	PaymentApprovalDate        *time.Time `json:"payment_approval_date"`
	PaymentApprovalDateUser    *string    `json:"payment_approval_date_user"`
	PaymentInstructionDate     *time.Time `json:"payment_instruction_date"`
	PaymentInstructionDateUser *string    `json:"payment_instruction_date_user"`
	PaymentPaidDate            *time.Time `json:"payment_paid_date"`
	PaymentPaidDateUser        *string    `json:"payment_paid_date_user"`
	PaymentPendingDate         *time.Time `json:"payment_pending_date"`
	PaymentPendingDateUser     *string    `json:"payment_pending_date_user"`
	MemberExcessPaid           *int       `json:"member_excess_paid"`
}

func NewClaim() *Claim {
	return &Claim{
		Id:                         nil,
		ClaimNo:                    nil,
		ClaimNoInternal:            nil,
		ReasonCodeId:               nil,
		Remarks:                    nil,
		Version:                    nil,
		ProviderInvoiceNo:          nil,
		ProviderExcessPaid:         nil,
		CreateBy:                   nil,
		PaymentOpenDate:            nil,
		PaymentOpenDateUser:        nil,
		PaymentRequestDate:         nil,
		PaymentRequestDateUser:     nil,
		PaymentApprovalDate:        nil,
		PaymentApprovalDateUser:    nil,
		PaymentInstructionDate:     nil,
		PaymentInstructionDateUser: nil,
		PaymentPaidDate:            nil,
		PaymentPaidDateUser:        nil,
		PaymentPendingDate:         nil,
		PaymentPendingDateUser:     nil,
		MemberExcessPaid:           nil,
	}
}
