package entities

type PlanMaster struct {
	Id   *int    `json:"id"`
	Name *string `json:"name"`
	Code *string `json:"code"`
}

func NewPlanMaster() *PlanMaster {
	return &PlanMaster{
		Id:   nil,
		Name: nil,
		Code: nil,
	}
}
