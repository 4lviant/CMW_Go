package responses

import (
	"time"
)

type GetMonitoring struct {
	CurrentMonitoring GetMonitoring_MonitoringCurrent  `json:"currentMonitoring"`
	MonitoringRecords []GetMonitoring_MonitoringRecord `json:"monitoringRecords"`
}

func NewGetMonitoring() *GetMonitoring {
	return &GetMonitoring{
		CurrentMonitoring: *NewGetMonitoring_MonitoringCurrent(),
		MonitoringRecords: []GetMonitoring_MonitoringRecord{},
	}
}

type GetMonitoring_MonitoringCurrent struct {
	Id                    int        `json:"id"`
	CaseId                int        `json:"caseId"`
	DateMonitoring        time.Time  `json:"dateMonitoring"`
	ReceivedBy            *string    `json:"receivedBy"`
	RoomBoard             *string    `json:"roomBoard"`
	Documents             *string    `json:"documents"`
	SpecialInstruction    *string    `json:"specialInstruction"`
	EstimatedCost         *string    `json:"estimatedCost"`
	DoctorName            *string    `json:"doctorName"`
	ProviderOfficer       *string    `json:"providerOfficer"`
	Subjective            *string    `json:"subjective"`
	Objective             *string    `json:"objective"`
	PrimaryDiagnose       *string    `json:"primaryDiagnose"`
	SecondaryDiagnose     *string    `json:"secondaryDiagnose"`
	HospitalizeIndication *string    `json:"hospitalizeIndication"`
	CurrentTheraphy       *string    `json:"currentTheraphy"`
	NextTheraphyPlan      *string    `json:"nextTheraphyPlan"`
	CostCheck             *string    `json:"costCheck"`
	ActionPlan            *string    `json:"actionPlan"`
	ODCNuType             *string    `json:"odcNuType"`
	MedicalAdvice         *string    `json:"medicalAdvice"`
	CreatedBy             *string    `json:"createdBy"`
	CreatedDate           *time.Time `json:"createdDate"`
	UpdatedBy             *string    `json:"updatedBy"`
	UpdatedDate           *time.Time `json:"updatedDate"`
}

func NewGetMonitoring_MonitoringCurrent() *GetMonitoring_MonitoringCurrent {
	return &GetMonitoring_MonitoringCurrent{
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
	}
}

type GetMonitoring_MonitoringRecord struct {
	Id                    int        `json:"id"`
	CaseId                int        `json:"caseId"`
	DateMonitoring        time.Time  `json:"dateMonitoring"`
	ReceivedBy            *string    `json:"receivedBy"`
	RoomBoard             *string    `json:"roomBoard"`
	Documents             *string    `json:"documents"`
	SpecialInstruction    *string    `json:"specialInstruction"`
	EstimatedCost         *string    `json:"estimatedCost"`
	DoctorName            *string    `json:"doctorName"`
	ProviderOfficer       *string    `json:"providerOfficer"`
	Subjective            *string    `json:"subjective"`
	Objective             *string    `json:"objective"`
	PrimaryDiagnose       *string    `json:"primaryDiagnose"`
	SecondaryDiagnose     *string    `json:"secondaryDiagnose"`
	HospitalizeIndication *string    `json:"hospitalizeIndication"`
	CurrentTheraphy       *string    `json:"currentTheraphy"`
	NextTheraphyPlan      *string    `json:"nextTheraphyPlan"`
	CostCheck             *string    `json:"costCheck"`
	ActionPlan            *string    `json:"actionPlan"`
	ODCNuType             *string    `json:"oDCNuType"`
	MedicalAdvice         *string    `json:"medicalAdvice"`
	CreatedBy             *string    `json:"createdBy"`
	CreatedDate           *time.Time `json:"createdDate"`
	UpdatedBy             *string    `json:"updatedBy"`
	UpdatedDate           *time.Time `json:"updatedDate"`
}

func NewGetMonitoring_MonitoringRecord() *GetMonitoring_MonitoringRecord {
	return &GetMonitoring_MonitoringRecord{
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
	}
}
