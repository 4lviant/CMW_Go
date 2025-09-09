package requests

import "time"

type PutPreAdmissionAssessment struct {
	//MonitoringId          int                                              `json:"monitoringId"`
	Symptom               *string                                          `json:"symptom"`
	SymptomDate           *time.Time                                       `json:"symptomDate"`
	Temperature           *float32                                         `json:"temperature"`
	Pulse                 *int                                             `json:"pulse"`
	Respiratory           *int                                             `json:"respiratory"`
	PressureSis           *int                                             `json:"pressureSis"`
	PressureDis           *int                                             `json:"pressureDis"`
	TherapyPlan           *string                                          `json:"therapyPlan"`
	MonitoringCategoryId  *int                                             `json:"monitoringCategoryId"`
	MonitoringDate        *time.Time                                       `json:"monitoringDate"`
	MonitoringNote        *string                                          `json:"monitoringNote"`
	MonitoringTime        *string                                          `json:"monitoringTime"`
	GeneralCondition      *string                                          `json:"generalCondition"`
	HospitalizeIndication *string                                          `json:"hospitalizeIndication"`
	Cause                 *string                                          `json:"cause"`
	UpdateBy              *string                                          `json:"updateBy"`
	UpdateDate            time.Time                                        `json:"updateDate"`
	IsDeleted             *bool                                            `json:"isDeleted"`
	CaseAssessment        PutPreAdmissionAssessment_CaseAssessment         `json:"caseAssessment"`
	CaseRelatedCondition  []PutPreAdmissionAssessment_CaseRelatedCondition `json:"caseRelatedCondition"`
}

func NewPutPreAdmissionAssessment() *PutPreAdmissionAssessment {
	return &PutPreAdmissionAssessment{
		Symptom:               nil,
		SymptomDate:           nil,
		Temperature:           nil,
		Pulse:                 nil,
		Respiratory:           nil,
		PressureSis:           nil,
		PressureDis:           nil,
		TherapyPlan:           nil,
		MonitoringCategoryId:  nil,
		MonitoringDate:        nil,
		MonitoringNote:        nil,
		MonitoringTime:        nil,
		GeneralCondition:      nil,
		HospitalizeIndication: nil,
		Cause:                 nil,
		UpdateBy:              nil,
		IsDeleted:             nil,
		CaseAssessment:        *NewPutPreAdmissionAssessment_CaseAssessment(),
		CaseRelatedCondition:  []PutPreAdmissionAssessment_CaseRelatedCondition{},
	}
}

type PutPreAdmissionAssessment_CaseRelatedCondition struct {
	//CaseId             int       `json:"caseId"`
	RelatedConditionId int       `json:"relatedConditionId"`
	UpdateBy           *string   `json:"updateBy"`
	UpdateDate         time.Time `json:"updateDate"`
	IsDeleted          *bool     `json:"isDeleted"`
}

func NewPutPreAdmissionAssessment_CaseRelatedCondition() *PutPreAdmissionAssessment_CaseRelatedCondition {
	return &PutPreAdmissionAssessment_CaseRelatedCondition{
		UpdateBy:  nil,
		IsDeleted: nil,
	}
}

type PutPreAdmissionAssessment_CaseAssessment struct {
	RoomTypeId       int       `json:"roomTypeId"`
	RoomClassId      int       `json:"roomClassId"`
	MedicNo          *string   `json:"medicNo"`
	RoomNo           *string   `json:"roomNo"`
	Procedures       *string   `json:"procedures"`
	PractitionerName *string   `json:"practitionerName"`
	RoomPrice        *float64  `json:"roomPrice"`
	UpdateBy         *string   `json:"updateBy"`
	UpdateDate       time.Time `json:"updateDate"`
}

func NewPutPreAdmissionAssessment_CaseAssessment() *PutPreAdmissionAssessment_CaseAssessment {
	return &PutPreAdmissionAssessment_CaseAssessment{
		MedicNo:          nil,
		RoomNo:           nil,
		Procedures:       nil,
		PractitionerName: nil,
		RoomPrice:        nil,
		UpdateBy:         nil,
	}
}
