package entities

type IndPolicy struct {
	Id       *int    `json:"id"`        // should be not null
	PolicyNo *string `json:"policy_no"` // should be not null
}

func NewIndPolicy() *IndPolicy {
	return &IndPolicy{
		Id:       nil,
		PolicyNo: nil,
	}
}
