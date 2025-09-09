package requests

import "time"

type PostMonitoringRecord struct {
	CaseId                int       `json:"caseId" binding:"required"`
	DateMonitoring        time.Time `json:"dateMonitoring" binding:"required"`
	ReceivedBy            *string   `json:"receivedBy"`
	RoomBoard             *string   `json:"roomBoard"`
	Documents             *string   `json:"documents"`
	SpecialInstruction    *string   `json:"specialInstruction"`
	EstimatedCost         *string   `json:"estimatedCost"`
	DoctorName            *string   `json:"doctorName"`
	ProviderOfficer       *string   `json:"providerOfficer"`
	Subjective            *string   `json:"subjective"`
	Objective             *string   `json:"objective"`
	PrimaryDiagnose       *string   `json:"primaryDiagnose"`
	SecondaryDiagnose     *string   `json:"secondaryDiagnose"`
	HospitalizeIndication *string   `json:"hospitalizeIndication"`
	CurrentTheraphy       *string   `json:"currentTheraphy"`
	NextTheraphyPlan      *string   `json:"nextTheraphyPlan"`
	CostCheck             *string   `json:"costCheck"`
	ActionPlan            *string   `json:"actionPlan"`
	ODCNuType             *string   `json:"odcNuType"`
	MedicalAdvice         *string   `json:"medicalAdvice"`
	CreatedBy             *string   `json:"createdBy"`
	CreatedDate           time.Time `json:"createdDate"`
	UpdatedBy             *string   `json:"updatedBy"`
	UpdatedDate           time.Time `json:"updatedDate"`
}

func NewPostMonitoringRecord() *PostMonitoringRecord {
	return &PostMonitoringRecord{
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
		CreatedBy:             nil,
		UpdatedBy:             nil,
	}
}
