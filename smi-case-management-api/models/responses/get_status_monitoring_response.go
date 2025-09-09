package responses

type GetStatusMonitoring struct {
	Id   int     `json:"id"`
	Name string  `json:"name"`
	Code *string `json:"code"`
}

func NewGetStatusMonitoring() *GetStatusMonitoring {
	return &GetStatusMonitoring{
		Code: nil,
	}
}
