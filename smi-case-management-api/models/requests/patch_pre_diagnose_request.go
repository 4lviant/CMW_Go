package requests

import "time"

type PatchPreDiagnose struct {
	InitialDiagnoseIcdId  *int       `json:"preDiagnose1" example: 1`
	InitialDiagnoseIcd2Id *int       `json:"preDiagnose2" example: 2`
	InitialDiagnoseIcd3Id *int       `json:"preDiagnose3" example: 3`
	InitialDiagnoseIcd4Id *int       `json:"preDiagnose4" example: 4`
	InitialDiagnoseIcd5Id *int       `json:"preDiagnose5" example: 5`
	InitialDiagnoseDate   *time.Time `json:"initialDiagnoseDate" example:"2023-01-01T00:00:00.000Z"`
}

func NewPatchPreDiagnose() *PatchPreDiagnose {
	return &PatchPreDiagnose{
		InitialDiagnoseIcdId:  nil,
		InitialDiagnoseIcd2Id: nil,
		InitialDiagnoseIcd3Id: nil,
		InitialDiagnoseIcd4Id: nil,
		InitialDiagnoseIcd5Id: nil,
		InitialDiagnoseDate:   nil,
	}
}
