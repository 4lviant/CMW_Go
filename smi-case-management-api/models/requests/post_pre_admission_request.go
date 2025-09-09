package requests

import "time"

type PostPreAdmission struct {
	MedicalServiceId    int        `json:"medicalServiceId"`
	SubMedicalServiceId int        `json:"subMedicalServiceId"`
	PlanId              int        `json:"planId"`
	ProviderId          int        `json:"providerId"`
	BeneficiaryId       int        `json:"beneficiaryId"`
	ClaimTypeId         int        `json:"claimTypeId"`
	CaseStatusId        int        `json:"caseStatusId"`
	CaseNo              string     `json:"caseNo"`
	AdmissionDate       time.Time  `json:"admissionDate"`
	RegistrationDate    *time.Time `json:"registrationDate"`
	Remarks             *string    `json:"remarks"`
	RequestorTypeId     int        `json:"requestorTypeId"`
	CaseId              int        `json:"caseId"`
	CreatedBy           string     `json:"createdBy"`
	CreatedDate         time.Time  `json:"createdDate"`
	IsDeleted           int        `json:"isDeleted"`
	DoctorName          string     `json:"doctorName"`
	BeneficiaryPlanId   int        `json:"beneficiaryPlanId"`
}

func NewPostPreAdmission() *PostPreAdmission {
	return &PostPreAdmission{
		Remarks:          nil,
		RegistrationDate: nil,
	}
}
