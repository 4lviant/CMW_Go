package responses

type PostActivityDocumentChecklist struct {
	Id          int                                             `json:"id"`
	Activity    PostActivityDocumentChecklist_Activity          `json:"activity"`
	DocSection  PostActivityDocumentChecklist_DocSectionMaster  `json:"docSection"`
	DocCategory PostActivityDocumentChecklist_DocCategoryMaster `json:"docCategory"`
	DocType     PostActivityDocumentChecklist_DocTypeMaster     `json:"docType"`
	IsMarked    *bool                                           `json:"isMarked"`
	// CreatedDate *time.Time                                      `json:"createdDate"`
	CreatedDate *string `json:"createdDate"`
	CreatedBy   *string `json:"createdBy"`
	// MarkedDate  *time.Time                                      `json:"markedDate"`
	MarkedDate *string `json:"markedDate"`
	MarkedBy   *string `json:"markedBy"`
}

type PostActivityDocumentChecklist_Activity struct {
	Id int `json:"id"`
}

type PostActivityDocumentChecklist_DocSectionMaster struct {
	Id   *int    `json:"id"`
	Name *string `json:"name"`
}

type PostActivityDocumentChecklist_DocCategoryMaster struct {
	Id   *int    `json:"id"`
	Name *string `json:"name"`
}

type PostActivityDocumentChecklist_DocTypeMaster struct {
	Id   *int    `json:"id"`
	Name *string `json:"name"`
}

func NewPostActivityDocumentChecklist() *PostActivityDocumentChecklist {
	return &PostActivityDocumentChecklist{
		DocSection: PostActivityDocumentChecklist_DocSectionMaster{
			Id:   nil,
			Name: nil,
		},
		DocCategory: PostActivityDocumentChecklist_DocCategoryMaster{
			Id:   nil,
			Name: nil,
		},
		DocType: PostActivityDocumentChecklist_DocTypeMaster{
			Id:   nil,
			Name: nil,
		},
		IsMarked:    nil,
		CreatedDate: nil,
		CreatedBy:   nil,
		MarkedDate:  nil,
		MarkedBy:    nil,
	}
}
