package responses

import "time"

type PatchFinalDiagnose struct {
	CaseId             int        `json:"caseId"`
	FinalDiagnose1     *int       `json:"finalDiagnose1"`
	FinalDiagnose2     *int       `json:"finalDiagnose2"`
	FinalDiagnose3     *int       `json:"finalDiagnose3"`
	FinalDiagnose4     *int       `json:"finalDiagnose4"`
	FinalDiagnose5     *int       `json:"finalDiagnose5"`
	FinalDiagnoseCause *string    `json:"finalDiagnoseCause"`
	UpdateBy           *string    `json:"updateBy"`
	UpdateDate         *time.Time `json:"updateDate"`
}

func NewPatchFinalDiagnose() *PatchFinalDiagnose {
	return &PatchFinalDiagnose{
		FinalDiagnose1:     nil,
		FinalDiagnose2:     nil,
		FinalDiagnose3:     nil,
		FinalDiagnose4:     nil,
		FinalDiagnose5:     nil,
		FinalDiagnoseCause: nil,
		UpdateBy:           nil,
		UpdateDate:         nil,
	}
}
