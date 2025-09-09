package requests

import "time"

type PostSearchCase struct {
	PayerId        *int       `json:"payerID" example:"156"`
	CorporateId    *int       `json:"corporateID" example:"156"`
	ClientCardNo   *string    `json:"clientCardNo" example:"12039424983124"`
	AdmissionDate  *time.Time `json:"admissionDate,omitempty" example:"2023-01-01T00:00:00.000Z"`
	ProviderId     *int       `json:"providerID" example:"50"`
	CaseStatusId   *int       `json:"caseStatusID" example:"50"`
	ClientMemberId *string    `json:"clientMemberID" example:"2351454234"`
	ClaimTypeId    *int       `json:"claimTypeID" example:"50"`
}

func NewPostSearchCase() *PostSearchCase {
	return &PostSearchCase{
		PayerId:        nil,
		CorporateId:    nil,
		ClientCardNo:   nil,
		AdmissionDate:  nil,
		ProviderId:     nil,
		CaseStatusId:   nil,
		ClientMemberId: nil,
		ClaimTypeId:    nil,
	}
}
