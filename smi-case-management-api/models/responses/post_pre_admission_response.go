package responses

import "time"

type PostPreAdmission struct {
	Id                  int        `json:"id"`
	MedicalServiceId    int        `json:"medicalServiceId"`
	SubMedicalServiceId int        `json:"subMedicalServiceId"`
	PlanId              int        `json:"planId"`
	ProviderId          int        `json:"providerId"`
	BeneficiaryId       int        `json:"beneficiaryId"`
	ClaimTypeId         int        `json:"claimTypeId"`
	CaseStatusId        int        `json:"caseStatusId"`
	CaseNo              string     `json:"caseNo"`
	AdmissionDate       *time.Time `json:"admissionDate"`
	RegistrationDate    *time.Time `json:"registerDate"`
	Remarks             *string    `json:"remarks"`
	RequestorTypeId     int        `json:"requestorTypeId"`
	CaseId              *int       `json:"caseId"`
	CreatedBy           *string    `json:"createdBy"`
	CreatedDate         *time.Time `json:"createdDate"`
	IsDeleted           bool       `json:"isDeleted"`
	DoctorName          *string    `json:"doctorName"`
	BeneficiaryPlanId   *int       `json:"beneficiaryPlanId"`
}

func NewPostPreAdmission() *PostPreAdmission {
	return &PostPreAdmission{
		AdmissionDate:     nil,
		RegistrationDate:  nil,
		DoctorName:        nil,
		Remarks:           nil,
		CaseId:            nil,
		CreatedBy:         nil,
		CreatedDate:       nil,
		BeneficiaryPlanId: nil,
	}
}
