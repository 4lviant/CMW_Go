package requests

import "time"

type PutPreAdmission struct {
	MedicalServiceId    int        `json:"medicalServiceId" example:"1"`
	SubMedicalServiceId int        `json:"subMedicalServiceId" example:"1"`
	PlanId              int        `json:"planId" example:"1"`
	ProviderId          int        `json:"providerId" example:"1"`
	ClaimTypeId         int        `json:"claimTypeId" example:"1"`
	AdmissionDate       time.Time  `json:"admissionDate" example:"2023-01-01T00:00:00.000Z"`
	RegisterDate        *time.Time `json:"registerDate" example:"2023-01-01T00:00:00.000Z"`
	DoctorName          string     `json:"doctorName" example:"wensky"`
	Remarks             *string    `json:"remarks" example:"wensky"`
	UpdatedBy           string     `json:"updatedBy" example:"wensky"`
	UpdatedDate         time.Time  `json:"updatedDate" example:"2023-01-01T00:00:00.000Z"`
}

func NewPutPreAdmission() *PutPreAdmission {
	return &PutPreAdmission{
		Remarks:      nil,
		RegisterDate: nil,
	}
}
