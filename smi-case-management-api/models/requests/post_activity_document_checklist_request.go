package requests

import "time"

type PostActivityDocumentChecklist struct {
	DocSectionId  *int       `json:"docSectionID" example:"1"`
	DocCategoryId *int       `json:"docCategoryID" example:"1"`
	DocTypeId     *int       `json:"docTypeID" example:"1"`
	IsMarked      *bool      `json:"isMarked,omitempty" example:"true"`
	CreatedDate   *time.Time `json:"createdDate,omitempty" example:"2023-01-01T00:00:00.000Z"`
	CreatedBy     *string    `json:"createdBy,omitempty" example:"wensky"`
}

func NewPostActivityDocumentChecklist() *PostActivityDocumentChecklist {
	return &PostActivityDocumentChecklist{
		DocSectionId:  nil,
		DocCategoryId: nil,
		DocTypeId:     nil,
		IsMarked:      nil,
		CreatedDate:   nil,
		CreatedBy:     nil,
	}
}
