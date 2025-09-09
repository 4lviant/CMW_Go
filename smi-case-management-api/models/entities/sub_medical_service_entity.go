package entities

type SubMedicalService struct {
	Id   int     `json:"id"`
	Name string  `json:"name"`
	Code *string `json:"code"`
}

func NewSubMedicalService() *SubMedicalService {
	return &SubMedicalService{
		Code: nil,
	}
}
