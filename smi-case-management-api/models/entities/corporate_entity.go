package entities

type Corporate struct {
	Id            int     `json:"id"`
	CorporateCode string  `json:"corporate_code"`
	CorporateName *string `json:"corporate_name"`
}

func NewCorporate() *Corporate {
	return &Corporate{
		CorporateName: nil,
	}
}
