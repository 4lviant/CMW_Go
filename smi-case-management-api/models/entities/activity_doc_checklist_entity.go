package entities

import "time"

type ActivityDocChecklist struct {
	Id int `json:"id"`
	// ActivityId    *int       `json:"activity_id"`
	// DocSectionId  *int       `json:"doc_section_id"`
	// DocCategoryId *int       `json:"doc_category_id"`
	// DocTypeId     *int       `json:"doc_type_id"`
	IsMarked    *bool      `json:"is_marked"`
	CreatedDate *time.Time `json:"created_date"`
	CreatedBy   *string    `json:"created_by"`
	MarkedDate  *time.Time `json:"marked_date"`
	MarkedBy    *string    `json:"marked_by"`

	Activity    Activity          `json:"activity"`
	DocSection  DocSectionMaster  `json:"doc_section"`
	DocCategory DocCategoryMaster `json:"doc_category"`
	DocType     DocTypeMaster     `json:"doc_type"`
	Case        Case              `json:"case"`
	Status      Status            `json:"status"`
}

func NewActivityDocChecklist() *ActivityDocChecklist {
	return &ActivityDocChecklist{
		// ActivityId:    nil,
		// DocSectionId:  nil,
		// DocCategoryId: nil,
		// DocTypeId:     nil,
		IsMarked:    nil,
		CreatedDate: nil,
		CreatedBy:   nil,
		MarkedDate:  nil,
		MarkedBy:    nil,

		Activity:    *NewActivity(),
		DocSection:  *NewDocSectionMaster(),
		DocCategory: *NewDocCategoryMaster(),
		DocType:     *NewDocTypeMaster(),
		Case:        *NewCase(),
		Status:      *NewStatus(),
	}
}
