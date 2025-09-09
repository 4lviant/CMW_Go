package responses

import "time"

type GetMemberInformation struct {
	Beneficiary     GetMemberInformation_Beneficiary     `json:"beneficiary"`
	BeneficiaryPlan GetMemberInformation_BeneficiaryPlan `json:"beneficiaryPlan"`
	IndPolicy       GetMemberInformation_IndPolicy       `json:"indPolicy"`
	Policy          GetMemberInformation_Policy          `json:"policy"`
	Corporate       GetMemberInformation_Corporate       `json:"corporate"`
	Payer           GetMemberInformation_Payer           `json:"payer"`
}

func NewGetMemberInformationResponse() GetMemberInformation {
	return GetMemberInformation{
		Beneficiary:     *NewGetMemberInformation_Beneficiary(),
		BeneficiaryPlan: *NewGetMemberInformation_BeneficiaryPlan(),
		IndPolicy:       *NewGetMemberInformation_IndPolicy(),
		Policy:          *NewGetMemberInformation_Policy(),
		Corporate:       *NewGetMemberInformation_Corporate(),
		Payer:           *NewGetMemberInformation_Payer(),
	}
}

type GetMemberInformation_Beneficiary struct {
	Id          int        `json:"id"`
	PatientName string     `json:"patientName"`
	BirthDate   time.Time  `json:"birthDate"`
	CardNumber  *string    `json:"cardNumber"`
	MemberId    *string    `json:"memberId"`
	JoinDate    *time.Time `json:"joinDate"`
	ExpiredDate time.Time  `json:"expiredDate"`
}

func NewGetMemberInformation_Beneficiary() *GetMemberInformation_Beneficiary {
	return &GetMemberInformation_Beneficiary{
		CardNumber: nil,
		JoinDate:   nil,
		MemberId:   nil,
	}
}

type GetMemberInformation_BeneficiaryPlan struct {
	Id int `json:"id"`
}

func NewGetMemberInformation_BeneficiaryPlan() *GetMemberInformation_BeneficiaryPlan {
	return &GetMemberInformation_BeneficiaryPlan{}
}

type GetMemberInformation_IndPolicy struct {
	Id          *int    `json:"id"`
	IndPolicyNo *string `json:"indPolicyNo"`
}

func NewGetMemberInformation_IndPolicy() *GetMemberInformation_IndPolicy {
	return &GetMemberInformation_IndPolicy{
		Id:          nil,
		IndPolicyNo: nil,
	}
}

type GetMemberInformation_Policy struct {
	Id           int    `json:"id"`
	PolicyHolder string `json:"policyHolder"`
}

func NewGetMemberInformation_Policy() *GetMemberInformation_Policy {
	return &GetMemberInformation_Policy{}
}

type GetMemberInformation_Corporate struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetMemberInformation_Corporate() *GetMemberInformation_Corporate {
	return &GetMemberInformation_Corporate{
		Name: nil,
	}
}

type GetMemberInformation_Payer struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetMemberInformation_Payer() *GetMemberInformation_Payer {
	return &GetMemberInformation_Payer{
		Name: nil,
	}
}
