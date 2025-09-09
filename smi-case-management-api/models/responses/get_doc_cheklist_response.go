package responses

import (
	"time"
)

type GetDocChecklist struct {
	Cases       GetDocChecklist_Cases       `json:"cases"`
	ActivityDoc GetDocChecklist_ActivityDoc `json:"activityDoc"`
	DocSection  GetDocChecklist_DocSection  `json:"docSection"`
	DocCategory GetDocChecklist_DocCategory `json:"docCategory"`
	DocType     GetDocChecklist_DocType     `json:"docType"`
	Activity    GetDocChecklist_Activity    `json:"activity"`
	Status      GetDocChecklist_Status      `json:"status"`
}

func NewGetDocChecklist() *GetDocChecklist {
	return &GetDocChecklist{
		Cases:       *NewGetDocChecklist_Cases(),
		ActivityDoc: *NewGetDocChecklist_ActivityDoc(),
		DocSection:  *NewGetDocChecklist_DocSection(),
		DocCategory: *NewGetDocChecklist_DocCategory(),
		DocType:     *NewGetDocChecklist_DocType(),
		Activity:    *NewGetDocChecklist_Activity(),
		Status:      *NewGetDocChecklist_Status(),
	}
}

type GetDocChecklist_Cases struct {
	Id int `json:"id"`
}

func NewGetDocChecklist_Cases() *GetDocChecklist_Cases {
	return &GetDocChecklist_Cases{}
}

type GetDocChecklist_ActivityDoc struct {
	Id          int        `json:"id"`
	IsMarked    *bool      `json:"isMarked"`
	CreatedBy   *string    `json:"createdBy"`
	CreatedDate *time.Time `json:"createdDate"`
	MarkedBy    *string    `json:"markedBy"`
	MarkedDate  *time.Time `json:"markedDate"`
}

func NewGetDocChecklist_ActivityDoc() *GetDocChecklist_ActivityDoc {
	return &GetDocChecklist_ActivityDoc{
		IsMarked:    nil,
		CreatedBy:   nil,
		CreatedDate: nil,
		MarkedBy:    nil,
		MarkedDate:  nil,
	}
}

type GetDocChecklist_DocSection struct {
	Id             *int    `json:"id"`
	SectionProcess *string `json:"sectionProcess"`
}

func NewGetDocChecklist_DocSection() *GetDocChecklist_DocSection {
	return &GetDocChecklist_DocSection{
		Id:             nil,
		SectionProcess: nil,
	}
}

type GetDocChecklist_DocCategory struct {
	Id               *int    `json:"id"`
	CategoryDocument *string `json:"categoryDocument"`
}

func NewGetDocChecklist_DocCategory() *GetDocChecklist_DocCategory {
	return &GetDocChecklist_DocCategory{
		Id:               nil,
		CategoryDocument: nil,
	}
}

type GetDocChecklist_DocType struct {
	Id      *int    `json:"id"`
	DocType *string `json:"docType"`
}

func NewGetDocChecklist_DocType() *GetDocChecklist_DocType {
	return &GetDocChecklist_DocType{
		Id:      nil,
		DocType: nil,
	}
}

type GetDocChecklist_Activity struct {
	Id       int `json:"id"`
	IdStatus int `json:"idStatus"`
}

func NewGetDocChecklist_Activity() *GetDocChecklist_Activity {
	return &GetDocChecklist_Activity{}
}

type GetDocChecklist_Status struct {
	Name string `json:"name"`
}

func NewGetDocChecklist_Status() *GetDocChecklist_Status {
	return &GetDocChecklist_Status{}
}
