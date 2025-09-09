package responses

import "time"

type GetActivityDocChecklistSec struct {
	Activity             GetActivityDocChecklistSec_Activity             `json:"activity"`
	ActivityCategory     GetActivityDocChecklistSec_ActivityCategory     `json:"activityCategory"`
	ActivitySubject      GetActivityDocChecklistSec_ActivitySubject      `json:"activitySubject"`
	Status               GetActivityDocChecklistSec_Status               `json:"status"`
	ActivityRemark       GetActivityDocChecklistSec_ActivityRemark       `json:"activityRemark"`
	ActivityDocChecklist GetActivityDocChecklistSec_ActivityDocChecklist `json:"documentChecklist"`
	DocCategory          GetActivityDocChecklistSec_DocCategory          `json:"docCategory"`
	DocSection           GetActivityDocChecklistSec_DocSection           `json:"docSection"`
	DocType              GetActivityDocChecklistSec_DocType              `json:"docType"`
}

func NewGetActivityDocChecklistSecResponse() GetActivityDocChecklistSec {
	return GetActivityDocChecklistSec{
		Activity:             *NewGetActivityDocChecklistSec_Activity(),
		ActivityCategory:     *NewGetActivityDocChecklistSec_ActivityCategory(),
		ActivitySubject:      *NewGetActivityDocChecklistSec_ActivitySubject(),
		Status:               *NewGetActivityDocChecklistSec_Status(),
		ActivityRemark:       *NewGetActivityDocChecklistSec_ActivityRemark(),
		ActivityDocChecklist: *NewGetActivityDocChecklistSec_ActivityDocChecklist(),
		DocCategory:          *NewGetActivityDocChecklistSec_DocCategory(),
		DocSection:           *NewGetActivityDocChecklistSec_DocSection(),
		DocType:              *NewGetActivityDocChecklistSec_DocType(),
	}
}

type GetActivityDocChecklistSec_Activity struct {
	Id              int    `json:"id"`
    CaseId          int    `json:"caseId"`
	ActivityProcess string `json:"activityProcess"`
	Notes           string `json:"notes"`
}

func NewGetActivityDocChecklistSec_Activity() *GetActivityDocChecklistSec_Activity {
	return &GetActivityDocChecklistSec_Activity{}
}

type GetActivityDocChecklistSec_ActivityCategory struct {
	Id     int    `json:"id"`
	Name   *string `json:"name"`
}

func NewGetActivityDocChecklistSec_ActivityCategory() *GetActivityDocChecklistSec_ActivityCategory {
	return &GetActivityDocChecklistSec_ActivityCategory{
		Name:   nil,
	}
}

type GetActivityDocChecklistSec_ActivitySubject struct {
	Id   int    `json:"id"`
	Name *string `json:"name"`
}

func NewGetActivityDocChecklistSec_ActivitySubject() *GetActivityDocChecklistSec_ActivitySubject {
	return &GetActivityDocChecklistSec_ActivitySubject{
		Name:   nil,
	}
}

type GetActivityDocChecklistSec_Status struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func NewGetActivityDocChecklistSec_Status() *GetActivityDocChecklistSec_Status {
	return &GetActivityDocChecklistSec_Status{}
}

type GetActivityDocChecklistSec_ActivityRemark struct {
	Id            int       `json:"id"`
	Caller        *string    `json:"caller"`
	CallerContact *string    `json:"callerContact"`
	Remark        *string    `json:"remark"`
	CreatedBy     *string    `json:"createdBy"`
	CreatedDate   *time.Time `json:"createdDate"`
	
}

func NewGetActivityDocChecklistSec_ActivityRemark() *GetActivityDocChecklistSec_ActivityRemark {
	return &GetActivityDocChecklistSec_ActivityRemark{
		Caller:        nil,
		CallerContact: nil,
		Remark:        nil,
		CreatedDate:   nil,
		CreatedBy:     nil,
	}
}

type GetActivityDocChecklistSec_ActivityDocChecklist struct {
	Id            int       `json:"id"`
	IsMarked    *bool      `json:"isMarked"`
	CreatedBy   *string    `json:"createdBy"`
	CreatedDate *time.Time `json:"createdDate"`
	MarkedDate  *time.Time `json:"markedDate"`
	MarkedBy    *string    `json:"markedBy"`
}

func NewGetActivityDocChecklistSec_ActivityDocChecklist() *GetActivityDocChecklistSec_ActivityDocChecklist {
	return &GetActivityDocChecklistSec_ActivityDocChecklist{
		IsMarked:    nil,
		CreatedDate: nil,
		CreatedBy:   nil,
		MarkedDate:  nil,
		MarkedBy:    nil,
	}
}

type GetActivityDocChecklistSec_DocCategory struct {
	Id          *int       `json:"id"`
	Name        *string    `json:"name"`
}

func NewGetActivityDocChecklistSec_DocCategory() *GetActivityDocChecklistSec_DocCategory {
	return &GetActivityDocChecklistSec_DocCategory{
		Id:          nil,
		Name:        nil,
	}
}

type GetActivityDocChecklistSec_DocSection struct {
	Id          *int       `json:"id"`
	Name        *string    `json:"name"`
}

func NewGetActivityDocChecklistSec_DocSection() *GetActivityDocChecklistSec_DocSection {
	return &GetActivityDocChecklistSec_DocSection{
		Id:          nil,
		Name:        nil,
	}
}

type GetActivityDocChecklistSec_DocType struct {
	Id          *int       `json:"id"`
	Name        *string    `json:"name"`
}

func NewGetActivityDocChecklistSec_DocType() *GetActivityDocChecklistSec_DocType {
	return &GetActivityDocChecklistSec_DocType{
		Id:          nil,
		Name:        nil,
	}
}
