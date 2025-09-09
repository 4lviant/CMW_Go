package responses

type GetDocType struct {
	Id     int     `json:"id"`
	Name   *string `json:"name"`
	Remark *string `json:"remark"`
}

func NewGetDocType() *GetDocType {
	return &GetDocType{
		Name:   nil,
		Remark: nil,
	}
}
