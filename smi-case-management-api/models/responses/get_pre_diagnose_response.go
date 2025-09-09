package responses

import "time"

type GetPreDiagnose struct {
	Id                  int        `json:"id"`
	ChapterDiagnose     string   `json:"chapter"`
    DiagnoseBlock       string   `json:"block"`
	DiagnoseCode        string   `json:"code"`
	DiagnoseDesc        string   `json:"description"`
	CreatedDate         time.Time`json:"createdDate"`
	
}

func NewGetPreDiagnose() *GetPreDiagnose {
	return &GetPreDiagnose{
	}

}
