package entities

type BeneficiaryPlan struct {
	Id     int  `json:"id"`
	PlanId *int `json:"plan_id"`
}

func NewBeneficiaryPlan() *BeneficiaryPlan {
	return &BeneficiaryPlan{
		PlanId: nil,
	}
}
