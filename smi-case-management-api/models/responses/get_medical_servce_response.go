package responses

type GetMedicalService struct {
	MedicalService GetMedicalService_MedicalService `json:"medicalService"`
	PlanMaster     GetMedicalService_PlanMaster     `json:"planMaster"`
}

func NewGetMedicalService() *GetMedicalService {
	return &GetMedicalService{
		MedicalService: *NewGetMedicalService_MedicalService(),
		PlanMaster:     *NewGetMedicalService_PlanMaster(),
	}
}

type GetMedicalService_MedicalService struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func NewGetMedicalService_MedicalService() *GetMedicalService_MedicalService {
	return &GetMedicalService_MedicalService{}
}

type GetMedicalService_PlanMaster struct {
	Id   *int    `json:"id"`
	Code *string `json:"code"`
}

func NewGetMedicalService_PlanMaster() *GetMedicalService_PlanMaster {
	return &GetMedicalService_PlanMaster{
		Id:   nil,
		Code: nil,
	}
}
