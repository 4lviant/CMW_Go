package responses

type GetActivityDocChecklist struct {
	Id          int                                       `json:"id"`
	Activity    GetActivityDocChecklist_Activity          `json:"activity"`
	DocSection  GetActivityDocChecklist_DocSectionMaster  `json:"docSection"`
	DocCategory GetActivityDocChecklist_DocCategoryMaster `json:"docCategory"`
	DocType     GetActivityDocChecklist_DocTypeMaster     `json:"docType"`
	IsMarked    *bool                                     `json:"isMarked"`
	// CreatedDate *time.Time                                `json:"createdDate"`
	CreatedDate *string `json:"createdDate"`
	CreatedBy   *string `json:"createdBy"`
	// MarkedDate  *time.Time                                `json:"markedDate"`
	MarkedDate *string `json:"markedDate"`
	MarkedBy   *string `json:"markedBy"`
}

type GetActivityDocChecklist_Activity struct {
	Id int `json:"id"`
}

type GetActivityDocChecklist_DocSectionMaster struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

type GetActivityDocChecklist_DocCategoryMaster struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

type GetActivityDocChecklist_DocTypeMaster struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetActivityDocChecklist() *GetActivityDocChecklist {
	return &GetActivityDocChecklist{
		DocSection: GetActivityDocChecklist_DocSectionMaster{
			Name: nil,
		},
		DocCategory: GetActivityDocChecklist_DocCategoryMaster{
			Name: nil,
		},
		DocType: GetActivityDocChecklist_DocTypeMaster{
			Name: nil,
		},
		IsMarked:    nil,
		CreatedDate: nil,
		CreatedBy:   nil,
		MarkedDate:  nil,
		MarkedBy:    nil,
	}
}
