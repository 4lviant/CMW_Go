package requests

import "time"

type PostPreAdmissionAssessment struct {  
	CaseMonitoring        PostPreAdmissionAssessment_CaseMonitoring         `json:"caseMonitoring"`                                      
	CaseAssessment        PostPreAdmissionAssessment_CaseAssessment         `json:"caseAssessment"`
	CaseRelatedCondition  []PostPreAdmissionAssessment_CaseRelatedCondition `json:"caseRelatedCondition"`
}
     

func NewPostPreAdmissionAssessment() *PostPreAdmissionAssessment {
	return &PostPreAdmissionAssessment{
		CaseMonitoring:        *NewPostPreAdmissionAssessment_CaseMonitoring(),
		CaseAssessment:        *NewPostPreAdmissionAssessment_CaseAssessment(),
		CaseRelatedCondition:  []PostPreAdmissionAssessment_CaseRelatedCondition{},
	}
}

type PostPreAdmissionAssessment_CaseMonitoring struct {
	CaseId                int                                                `json:"caseId"`
	Symptom               *string                                            `json:"symptom"`
	SymptomDate           *time.Time                                         `json:"symptomDate"`
	Temperature           *float32                                           `json:"temperature"`
	Pulse                 *int                                               `json:"pulse"`
	Respiratory           *int                                               `json:"respiratory"`
	PressureSis           *int                                               `json:"pressureSis"`
	PressureDis           *int                                               `json:"pressureDis"`
	TherapyPlan           *string                                            `json:"therapyPlan"`
	MonitoringCategoryId  *int                                               `json:"monitoringCategoryId"`
	MonitoringDate        *time.Time                                         `json:"monitoringDate"`
	MonitoringNote        *string                                            `json:"monitoringNote"`
	MonitoringTime        *string                                            `json:"monitoringTime"`
	GeneralCondition      *string                                            `json:"generalCondition"`
	HospitalizeIndication *string                                            `json:"hospitalizeIndication"`
	Cause                 *string                                            `json:"cause"`
	CreateBy              *string                                            `json:"createBy"`
	CreateDate            time.Time                                          `json:"createDate"`
	IsDeleted             *bool                                              `json:"isDeleted"`
}

func NewPostPreAdmissionAssessment_CaseMonitoring() *PostPreAdmissionAssessment_CaseMonitoring {
	return &PostPreAdmissionAssessment_CaseMonitoring{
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
		CreateBy:              nil,
		IsDeleted:             nil,
	}
}

type PostPreAdmissionAssessment_CaseAssessment struct {
	RoomTypeId       int       `json:"roomTypeId"`
	RoomClassId      int       `json:"roomClassId"`
	MedicNo          *string   `json:"medicNo"`
	RoomNo           *string   `json:"roomNo"`
	Procedures       *string   `json:"procedures"`
	PractitionerName *string   `json:"practitionerName"`
	RoomPrice        *float64  `json:"roomPrice"`
	CreateBy         *string   `json:"createBy"`
	CreateDate       time.Time `json:"createDate"`
}

func NewPostPreAdmissionAssessment_CaseAssessment() *PostPreAdmissionAssessment_CaseAssessment {
	return &PostPreAdmissionAssessment_CaseAssessment{
		MedicNo:          nil,
		RoomNo:           nil,
		Procedures:       nil,
		PractitionerName: nil,
		RoomPrice:        nil,
		CreateBy:         nil,
	
	}
}


type PostPreAdmissionAssessment_CaseRelatedCondition struct {
	CaseId             int       `json:"caseId"`
	RelatedConditionId int       `json:"relatedConditionId"`
	CreateBy           *string   `json:"createBy"`
	CreateDate         time.Time `json:"createDate"`
	IsDeleted          *bool     `json:"isDeleted"`
}

func NewPostPreAdmissionAssessment_CaseRelatedCondition() *PostPreAdmissionAssessment_CaseRelatedCondition {
	return &PostPreAdmissionAssessment_CaseRelatedCondition{
		CreateBy:  nil,
		IsDeleted: nil,
		
	}
}

