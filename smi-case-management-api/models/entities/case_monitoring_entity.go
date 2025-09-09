package entities

import "time"

type CaseMonitoring struct {
	Id                    int        `json:"id"`
	CaseId                int        `json:"case_id"`
	Symptom               *string    `json:"symptom"`
	SymptomDate           *time.Time `json:"symptom_date"`
	SymptomTime           *string    `json:"symptom_time"`
	Temperature           *float32   `json:"temperature"`
	Pulse                 *int       `json:"pulse"`
	Respiratory           *int       `json:"respiratory"`
	PressureSis           *int       `json:"pressure_sis"`
	PressureDis           *int       `json:"pressure_dis"`
	TherapyPlan           *string    `json:"therapy_plan"`
	MonitoringCategoryId  *int       `json:"monitoring_category_id"`
	MonitoringDate        *time.Time `json:"monitoring_date"`
	MonitoringTime        *string    `json:"monitoring_time"`
	MonitoringNote        *string    `json:"monitoring_note"`
	CreateBy              *string    `json:"create_by"`
	CreateDate            *time.Time `json:"create_date"`
	UpdateBy              *string    `json:"update_by"`
	UpdateDate            *time.Time `json:"update_date"`
	IsDeleted             *bool      `json:"is_deleted"`
	GeneralCondition      *string    `json:"general_condition"`
	HospitalizeIndication *string    `json:"hospitalize_indication"`
	Cause                 *string    `json:"cause"`

	CaseAssessment     CaseAssessment     `json:"case_assessment"`
	RoomType           RoomType           `json:"room_type"`
	RoomClass          RoomClass          `json:"room_class"`
	MonitoringCategory MonitoringCategory `json:"monitoring_category"`
}

func NewCaseMonitoring() *CaseMonitoring {
	return &CaseMonitoring{
		Symptom:               nil,
		SymptomDate:           nil,
		SymptomTime:           nil,
		Temperature:           nil,
		Pulse:                 nil,
		Respiratory:           nil,
		PressureSis:           nil,
		PressureDis:           nil,
		TherapyPlan:           nil,
		MonitoringCategoryId:  nil,
		MonitoringDate:        nil,
		MonitoringTime:        nil,
		MonitoringNote:        nil,
		CreateBy:              nil,
		CreateDate:            nil,
		UpdateBy:              nil,
		UpdateDate:            nil,
		IsDeleted:             nil,
		GeneralCondition:      nil,
		HospitalizeIndication: nil,
		Cause:                 nil,
		CaseAssessment:        *NewCaseAssessment(),
		RoomType:              *NewRoomType(),
		RoomClass:             *NewRoomClass(),
		MonitoringCategory:    *NewMonitoringCategory(),
	}
}
