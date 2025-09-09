package requests

import "time"

type PatchMonitoringRecord struct {
	DateMonitoring        *time.Time `json:"dateMonitoring" example:"2023-01-01T00:00:00.000Z"`
	ReceivedBy            *string    `json:"receivedBy" example:"John Doe"`
	RoomBoard             *string    `json:"roomBoard" example:"Room 101"`
	Documents             *string    `json:"documents" example:"Document details"`
	SpecialInstruction    *string    `json:"specialInstruction" example:"No special instructions"`
	EstimatedCost         *string    `json:"estimatedCost" example:"1000"`
	DoctorName            *string    `json:"doctorName" example:"Dr. Smith"`
	ProviderOfficer       *string    `json:"providerOfficer" example:"Officer Name"`
	Subjective            *string    `json:"subjective" example:"Patient feels better"`
	Objective             *string    `json:"objective" example:"No visible symptoms"`
	PrimaryDiagnose       *string    `json:"primaryDiagnose" example:"Primary diagnosis details"`
	SecondaryDiagnose     *string    `json:"secondaryDiagnose" example:"Secondary diagnosis details"`
	HospitalizeIndication *string    `json:"hospitalizeIndication" example:"No hospitalization needed"`
	CurrentTheraphy       *string    `json:"currentTheraphy" example:"Current therapy details"`
	NextTheraphyPlan      *string    `json:"nextTheraphyPlan" example:"Next therapy plan details"`
	CostCheck             *string    `json:"costCheck" example:"Cost check details"`
	ActionPlan            *string    `json:"actionPlan" example:"Action plan details"`
	ODCNuType             *string    `json:"odcNuType" example:"ODC Nu Type details"`
	MedicalAdvice         *string    `json:"medicalAdvice" example:"Medical advice details"`
	UpdatedBy             *string    `json:"updatedBy" example:"Jane Doe"`
	UpdatedDate           time.Time  `json:"updatedDate" example:"2023-01-01T00:00:00.000Z"`
}

func NewPatchMonitoringRecord() *PatchMonitoringRecord {
	return &PatchMonitoringRecord{
		DateMonitoring:        nil,
		ReceivedBy:            nil,
		RoomBoard:             nil,
		Documents:             nil,
		SpecialInstruction:    nil,
		EstimatedCost:         nil,
		DoctorName:            nil,
		ProviderOfficer:       nil,
		Subjective:            nil,
		Objective:             nil,
		PrimaryDiagnose:       nil,
		SecondaryDiagnose:     nil,
		HospitalizeIndication: nil,
		CurrentTheraphy:       nil,
		NextTheraphyPlan:      nil,
		CostCheck:             nil,
		ActionPlan:            nil,
		ODCNuType:             nil,
		MedicalAdvice:         nil,
		UpdatedBy:             nil,
	}
}
