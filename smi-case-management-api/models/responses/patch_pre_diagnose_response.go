package responses

type PatchPreDiagnose struct {
	CaseId                *int    `json:"caseId"`
	InitialDiagnoseIcdId  *int    `json:"initialDiagnose1"`
	InitialDiagnoseIcd2Id *int    `json:"initialDiagnose2"`
	InitialDiagnoseIcd3Id *int    `json:"initialDiagnose3"`
	InitialDiagnoseIcd4Id *int    `json:"initialDiagnose4"`
	InitialDiagnoseIcd5Id *int    `json:"initialDiagnose5"`
	InitialDiagnoseDate   *string `json:"initialDiagnoseDate"`
}

func NewPatchPreDiagnose() *PatchPreDiagnose {
	return &PatchPreDiagnose{
		CaseId:                nil,
		InitialDiagnoseIcdId:  nil,
		InitialDiagnoseIcd2Id: nil,
		InitialDiagnoseIcd3Id: nil,
		InitialDiagnoseIcd4Id: nil,
		InitialDiagnoseIcd5Id: nil,
		InitialDiagnoseDate:   nil,
	}
}
