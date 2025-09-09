package responses

import "time"

type GetBillingCaseInformation struct {
	Cases       GetBillingCaseInformation_Cases          `json:"case"`
	Monitoring  GetBillingCaseInformation_CaseMonitoring `json:"monitoring"`
	Claim       GetBillingCaseInformation_Claim          `json:"claim"`
	Invoice     GetBillingCaseInformation_ClaimBatch     `json:"invoice"`
	Beneficiary GetBillingCaseInformation_Beneficiary    `json:"beneficiary"`
	Policy      GetBillingCaseInformation_Policy         `json:"policy"`
	Corporate   GetBillingCaseInformation_Corporate      `json:"corporate"`
	Payer       GetBillingCaseInformation_Payer          `json:"payer"`
	Provider    GetBillingCaseInformation_Provider       `json:"provider"`
}

func NewGetBillingCaseInformation() *GetBillingCaseInformation {
	return &GetBillingCaseInformation{
		Cases:       *NewGetBillingCaseInformation_Cases(),
		Monitoring:  *NewGetBillingCaseInformation_CaseMonitoring(),
		Claim:       *NewGetBillingCaseInformation_Claim(),
		Invoice:     *NewGetBillingCaseInformation_ClaimBatch(),
		Beneficiary: *NewGetBillingCaseInformation_Beneficiary(),
		Policy:      *NewGetBillingCaseInformation_Policy(),
		Corporate:   *NewGetBillingCaseInformation_Corporate(),
		Payer:       *NewGetBillingCaseInformation_Payer(),
		Provider:    *NewGetBillingCaseInformation_Provider(),
	}
}

type GetBillingCaseInformation_Cases struct {
	Id                    int                                 `json:"id"`
	CaseId                *int                                `json:"caseId"`
	CaseNo                string                              `json:"caseNo"`
	AdmissionDate         *time.Time                          `json:"admissionDate"`
	DischargeDate         *time.Time                          `json:"dischargeDate"`
	CaseStatusId          int                                 `json:"caseStatusId"`
	DoctorName            *string                             `json:"doctorName"`
	SubMedicalServiceId   int                                 `json:"subMedicalServiceId"`
	SubMedicalServiceName string                              `json:"subMedicalServiceName"`
	MedicalServiceId      int                                 `json:"medicalServiceId"`
	MedicalServiceName    string                              `json:"medicalServiceName"`
	PlanId                int                                 `json:"planId"`
	PlanCode              *string                             `json:"planCode"`
	ClaimType             GetBillingCaseInformation_ClaimType `json:"claimType"`
	RegistrationDate      *time.Time                          `json:"registrationDate"`
	InitialDiagnoseIcdId  *int                                `json:"initialDiagnoseIcdId"`
	InitialDiagnoseIcd2Id *int                                `json:"initialDiagnoseIcd2Id"`
	InitialDiagnoseIcd3Id *int                                `json:"initialDiagnoseIcd3Id"`
	InitialDiagnoseIcd4Id *int                                `json:"initialDiagnoseIcd4Id"`
	InitialDiagnoseIcd5Id *int                                `json:"initialDiagnoseIcd5Id"`
	FinalDiagnoseIcd1Id   *int                                `json:"finalDiagnoseIcd1Id"`
	FinalDiagnoseIcd2Id   *int                                `json:"finalDiagnoseIcd2Id"`
	FinalDiagnoseIcd3Id   *int                                `json:"finalDiagnoseIcd3Id"`
	FinalDiagnoseIcd4Id   *int                                `json:"finalDiagnoseIcd4Id"`
	FinalDiagnoseIcd5Id   *int                                `json:"finalDiagnoseIcd5Id"`
	Reason                *string                             `json:"reason"`
	CreateBy              *string                             `json:"createBy"`
	CreateDate            *time.Time                          `json:"createDate"`
	Remarks               *string                             `json:"remarks"`
	IsHighPlan            *bool                               `json:"isHighPlan"`
}

func NewGetBillingCaseInformation_Cases() *GetBillingCaseInformation_Cases {
	return &GetBillingCaseInformation_Cases{
		CaseId:                nil,
		AdmissionDate:         nil,
		DischargeDate:         nil,
		DoctorName:            nil,
		ClaimType:             *NewGetBillingCaseInformation_ClaimType(),
		PlanCode:              nil,
		RegistrationDate:      nil,
		InitialDiagnoseIcdId:  nil,
		InitialDiagnoseIcd2Id: nil,
		InitialDiagnoseIcd3Id: nil,
		InitialDiagnoseIcd4Id: nil,
		InitialDiagnoseIcd5Id: nil,
		FinalDiagnoseIcd1Id:   nil,
		FinalDiagnoseIcd2Id:   nil,
		FinalDiagnoseIcd3Id:   nil,
		FinalDiagnoseIcd4Id:   nil,
		FinalDiagnoseIcd5Id:   nil,
		Reason:                nil,
		CreateBy:              nil,
		CreateDate:            nil,
		Remarks:               nil,
		IsHighPlan:            nil,
	}
}

type GetBillingCaseInformation_ClaimType struct {
	Id          int     `json:"id"`
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

func NewGetBillingCaseInformation_ClaimType() *GetBillingCaseInformation_ClaimType {
	return &GetBillingCaseInformation_ClaimType{
		Name:        nil,
		Description: nil,
	}
}

type GetBillingCaseInformation_CaseMonitoring struct {
	Id         int                                      `json:"caseMonitoringId"`
	Assessment GetBillingCaseInformation_CaseAssessment `json:"assessment"`
}

func NewGetBillingCaseInformation_CaseMonitoring() *GetBillingCaseInformation_CaseMonitoring {
	return &GetBillingCaseInformation_CaseMonitoring{
		Assessment: *NewGetBillingCaseInformation_CaseAssessment(),
	}
}

type GetBillingCaseInformation_CaseAssessment struct {
	MedicNo   *string  `json:"medicalNumber"`
	RoomClass *string  `json:"roomClass"`
	RoomPrice *float64 `json:"roomPrice"`
}

func NewGetBillingCaseInformation_CaseAssessment() *GetBillingCaseInformation_CaseAssessment {
	return &GetBillingCaseInformation_CaseAssessment{
		MedicNo:   nil,
		RoomClass: nil,
		RoomPrice: nil,
	}
}

type GetBillingCaseInformation_Claim struct {
	ClaimNo           *string `json:"claimNo"`
	ProviderInvoiceNo *string `json:"providerInvoiceNo"`
}

func NewGetBillingCaseInformation_Claim() *GetBillingCaseInformation_Claim {
	return &GetBillingCaseInformation_Claim{
		ClaimNo:           nil,
		ProviderInvoiceNo: nil,
	}
}

type GetBillingCaseInformation_ClaimBatch struct {
	InvoiceNumber *string `json:"batchInvoiceNumber"`
}

func NewGetBillingCaseInformation_ClaimBatch() *GetBillingCaseInformation_ClaimBatch {
	return &GetBillingCaseInformation_ClaimBatch{
		InvoiceNumber: nil,
	}
}

type GetBillingCaseInformation_Beneficiary struct {
	Id             int        `json:"id"`
	ClientCardNo   *string    `json:"clientCardNo"`
	ClientMemberId *string    `json:"clientMemberId"`
	MemberName     string     `json:"memberName"`
	JoinDate       *time.Time `json:"joinDate"`
	Birthdate      time.Time  `json:"birthDate"`
}

func NewGetBillingCaseInformation_Beneficiary() *GetBillingCaseInformation_Beneficiary {
	return &GetBillingCaseInformation_Beneficiary{
		ClientCardNo:   nil,
		ClientMemberId: nil,
		JoinDate:       nil,
	}
}

type GetBillingCaseInformation_Policy struct {
	Id                 int        `json:"id"`
	PolicyNo           string     `json:"policyNo"`
	PolicyHolder       *string    `json:"policyHolder"`
	StartDate          *time.Time `json:"startDate"`
	EndDate            *time.Time `json:"endDate"`
	PolicyInformation  *string    `json:"policyInformation"`
	IndividualPolicyNo *string    `json:"individualPolicyNo"`
}

func NewGetBillingCaseInformation_Policy() *GetBillingCaseInformation_Policy {
	return &GetBillingCaseInformation_Policy{
		PolicyHolder:       nil,
		StartDate:          nil,
		EndDate:            nil,
		PolicyInformation:  nil,
		IndividualPolicyNo: nil,
	}
}

type GetBillingCaseInformation_Corporate struct {
	Id            int     `json:"id"`
	CorporateCode string  `json:"corporateCode"`
	CorporateName *string `json:"corporateName"`
}

func NewGetBillingCaseInformation_Corporate() *GetBillingCaseInformation_Corporate {
	return &GetBillingCaseInformation_Corporate{
		CorporateName: nil,
	}
}

type GetBillingCaseInformation_Payer struct {
	Id        int     `json:"id"`
	PayerCode string  `json:"payerCode"`
	PayerName *string `json:"payerName"`
}

func NewGetBillingCaseInformation_Payer() *GetBillingCaseInformation_Payer {
	return &GetBillingCaseInformation_Payer{
		PayerName: nil,
	}
}

type GetBillingCaseInformation_Provider struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
	Code *string `json:"code"`
}

func NewGetBillingCaseInformation_Provider() *GetBillingCaseInformation_Provider {
	return &GetBillingCaseInformation_Provider{
		Name: nil,
		Code: nil,
	}
}
