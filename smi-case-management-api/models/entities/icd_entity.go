package entities

import "time"

type Icd struct {
	Id                int       `json:"id"`
	ChapterDiagnose  *string    `json:"chapterDiagnose"`
	DiagnoseBlock    *string    `json:"diagnoseBlock"`
	DiagnoseCode     *string    `json:"diagnoseCode"`
	DiagnoseDesc     *string    `json:"diagnoseDesc"`
	CreatedDate      *time.Time `json:"createdDate"`

}

func NewIcd() *Icd {
	return &Icd{
		ChapterDiagnose : nil,
		DiagnoseBlock   : nil,
		DiagnoseCode    : nil,
		DiagnoseDesc    : nil,
		CreatedDate     : nil,

	}
}
