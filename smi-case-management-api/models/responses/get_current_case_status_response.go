package responses

type GetCurrentStatusCase struct {
	Case   GetCurrentStatusCase_Case   `json:"cases"`
	Status GetCurrentStatusCase_Status `json:"status"`
}

func NewGetCurrentStatusCase() *GetCurrentStatusCase {
	return &GetCurrentStatusCase{
		Case:   *NewGetCurrentStatusCase_Case(),
		Status: *NewGetCurrentStatusCase_Status(),
	}
}

type GetCurrentStatusCase_Case struct {
	Id           int     `json:"id"`
	CaseStatusId int     `json:"caseStatusId"`
	Reason       *string `json:"reason"`
}

func NewGetCurrentStatusCase_Case() *GetCurrentStatusCase_Case {
	return &GetCurrentStatusCase_Case{
		Reason: nil,
	}
}

type GetCurrentStatusCase_Status struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func NewGetCurrentStatusCase_Status() *GetCurrentStatusCase_Status {
	return &GetCurrentStatusCase_Status{}
}
