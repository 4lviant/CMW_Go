package entities

import "time"

type Beneficiary struct {
	Id                  int        `json:"id"`
	PolicyId            int        `json:"policy_id"`
	MemberId            int        `json:"member_id"`
	MemberName          string     `json:"member_name"`
	ClientMemberId      *string    `json:"client_member_id"`  // should be not null
	EmployeeMemberId    *string    `json:"employee_memberId"` // should be not null
	ClientCardNo        *string    `json:"card_number"`
	JoinDate            *time.Time `json:"join_date"`
	EffectiveDate       time.Time  `json:"effective_date"`
	ExpiredDate         time.Time  `json:"expired_date"`
	BeneficiaryStatusId int        `json:"beneficiary_status_id"`
	Birthdate           time.Time  `json:"birthdate"`

	BeneficiaryPlan BeneficiaryPlan `json:"beneficiary_plan"`
	IndPolicy       IndPolicy       `json:"ind_policy"`
	Policy          Policy          `json:"policy"`
	Corporate       Corporate       `json:"corporate"`
	Payer           Payer           `json:"payer"`
}

func NewBeneficiary() *Beneficiary {
	return &Beneficiary{
		ClientMemberId:   nil,
		EmployeeMemberId: nil,
		ClientCardNo:     nil,
		JoinDate:         nil,
		BeneficiaryPlan:  *NewBeneficiaryPlan(),
		IndPolicy:        *NewIndPolicy(),
		Policy:           *NewPolicy(),
		Corporate:        *NewCorporate(),
		Payer:            *NewPayer(),
	}
}
