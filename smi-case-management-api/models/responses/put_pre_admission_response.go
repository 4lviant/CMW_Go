package responses

import "time"

type PutPreAdmission struct {
	MedicalServiceId    int        `json:"medicalServiceId"`
	SubMedicalServiceId int        `json:"subMedicalServiceId"`
	PlanId              int        `json:"planId"`
	ProviderId          int        `json:"providerId"`
	ClaimTypeId         int        `json:"claimTypeId"`
	AdmissionDate       *time.Time `json:"admissionDate"`
	RegisterDate        *time.Time `json:"registerDate"`
	DoctorName          *string    `json:"doctorName"`
	Remarks             *string    `json:"remarks"`
	UpdatedBy           *string    `json:"updatedBy"`
	UpdatedDate         *time.Time `json:"updatedDate"`
}

func NewPutPreAdmission() *PutPreAdmission {
	return &PutPreAdmission{
		AdmissionDate: nil,
		RegisterDate:  nil,
		DoctorName:    nil,
		Remarks:       nil,
		UpdatedBy:     nil,
		UpdatedDate:   nil,
	}
}
