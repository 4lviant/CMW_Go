package entities

import "time"

type CaseMonitoringCurrent struct {
	Id                    int        `json:"id"`
	CaseId                int        `json:"case_id"`
	DateMonitoring        time.Time  `json:"date_monitoring"`
	ReceivedBy            *string    `json:"received_by"`
	RoomBoard             *string    `json:"room_board"`
	Documents             *string    `json:"documents"`
	SpecialInstruction    *string    `json:"special_instruction"`
	EstimatedCost         *string    `json:"estimated_cost"`
	DoctorName            *string    `json:"doctor_name"`
	ProviderOfficer       *string    `json:"provider_officer"`
	Subjective            *string    `json:"subjective"`
	Objective             *string    `json:"objective"`
	PrimaryDiagnose       *string    `json:"primary_diagnose"`
	SecondaryDiagnose     *string    `json:"secondary_diagnose"`
	HospitalizeIndication *string    `json:"hospitalize_indication"`
	CurrentTheraphy       *string    `json:"current_theraphy"`
	NextTheraphyPlan      *string    `json:"next_theraphy_plan"`
	CostCheck             *string    `json:"cost_check"`
	ActionPlan            *string    `json:"action_plan"`
	ODCNuType             *string    `json:"odc_nu_type"`
	MedicalAdvice         *string    `json:"medical_advice"`
	CreatedBy             *string    `json:"created_by"`
	CreatedDate           *time.Time `json:"created_date"`
	UpdatedBy             *string    `json:"updated_by"`
	UpdatedDate           *time.Time `json:"updated_date"`
}

func NewCaseMonitoringCurrent() *CaseMonitoringCurrent {
	return &CaseMonitoringCurrent{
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
		CreatedDate:           nil,
		UpdatedBy:             nil,
		UpdatedDate:           nil,
	}
}
