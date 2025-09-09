package entities

import (
	"time"
)

type CaseAssessment struct {
	Id               int        `json:"id"`
	CaseMonitoringId int        `json:"case_monitoring_id"`
	RoomTypeId       int        `json:"room_type_id"`
	RoomClassId      int        `json:"room_class_id"`
	MedicNo          *string    `json:"medic_no"`
	RoomNo           *string    `json:"room_no"`
	Procedures       *string    `json:"procedures"`
	PractitionerName *string    `json:"practitioner_name"`
	RoomPrice        *float64   `json:"room_price"`
	CreateBy         *string    `json:"create_by"`
	CreateDate       *time.Time `json:"create_date"`
	UpdateBy         *string    `json:"update_by"`
	UpdateDate       *time.Time `json:"update_date"`
	IsDeleted        bool       `json:"is_deleted"`
}

func NewCaseAssessment() *CaseAssessment {
	return &CaseAssessment{
		MedicNo:          nil,
		RoomNo:           nil,
		Procedures:       nil,
		PractitionerName: nil,
		RoomPrice:        nil,
		CreateBy:         nil,
		CreateDate:       nil,
		UpdateBy:         nil,
		UpdateDate:       nil,
	}
}
