package responses

type GetInitialAndFinalDiagnose struct {
	CaseId             int                              `json:"caseID"`
	PreDiagnose        []GetInitialAndFinalDiagnose_Icd `json:"preDiagnose"`
	PreDiagnoseCause   *string                          `json:"preDiagnoseCause"`
	PreDiagnoseDate    *string                          `json:"preDiagnoseDate"`
	FinalDiagnose      []GetInitialAndFinalDiagnose_Icd `json:"finalDiagnose"`
	FinalDiagnoseCause *string                          `json:"finalDiagnoseCause"`
}

func NewGetInitialAndFinalDiagnose() *GetInitialAndFinalDiagnose {
	return &GetInitialAndFinalDiagnose{
		PreDiagnose:        make([]GetInitialAndFinalDiagnose_Icd, 5),
		PreDiagnoseCause:   nil,
		PreDiagnoseDate:    nil,
		FinalDiagnose:      make([]GetInitialAndFinalDiagnose_Icd, 5),
		FinalDiagnoseCause: nil,
	}
}

type GetInitialAndFinalDiagnose_Icd struct {
	Id   *int    `json:"id"`
	Code *string `json:"icdCode"`
	Desc *string `json:"icdDescription"`
}

func NewGetInitialAndFinalDiagnose_Icd() *GetInitialAndFinalDiagnose_Icd {
	return &GetInitialAndFinalDiagnose_Icd{
		Id:   nil,
		Code: nil,
		Desc: nil,
	}
}
