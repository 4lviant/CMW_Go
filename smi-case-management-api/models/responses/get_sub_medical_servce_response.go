package responses

type GetSubMedicalService struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func NewGetSubMedicalService() *GetSubMedicalService {
	return &GetSubMedicalService{}
}
