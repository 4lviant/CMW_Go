package entities

type MedicalService struct {
	Id   int     `json:"id"`
	Name string  `json:"name"`
	Code *string `json:"code"`
}

func NewMedicalService() *MedicalService {
	return &MedicalService{
		Code: nil,
	}
}
