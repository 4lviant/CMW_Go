package entities

type Payer struct {
	Id        int     `json:"id"`
	PayerCode string  `json:"payer_code"`
	PayerName *string `json:"payer_name"`
}

func NewPayer() *Payer {
	return &Payer{
		PayerName: nil,
	}
}
