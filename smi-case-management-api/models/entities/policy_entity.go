package entities

import "time"

type Policy struct {
	Id                int        `json:"id"`
	PolicyNo          string     `json:"policy_no"`
	PolicyHolder      *string    `json:"policy_holder"`
	StartDate         *time.Time `json:"start_date"`
	EndDate           *time.Time `json:"end_date"`
	PolicyInformation *string    `json:"policy_information"`
}

func NewPolicy() *Policy {
	return &Policy{
		PolicyHolder:      nil,
		StartDate:         nil,
		EndDate:           nil,
		PolicyInformation: nil,
	}
}
