package responses

import "time"

type GetCaseSummary struct {
	MemberInformation []CaseSummary_MemberInformation `json:"memberInformation"`
	CasesAdmission    CaseSummary_CasesAdmission      `json:"casesAdmission"`
	BillingSummary    CaseSummary_BillingSummary      `json:"billingSummary"`
}

func NewGetCaseSummary() *GetCaseSummary {
	return &GetCaseSummary{}
}

type CaseSummary_MemberInformation struct {
	Id               int                                `json:"id"`
	PatientName      string                             `json:"patientName"`
	BirthDate        time.Time                          `json:"birthDate"`
	CardNumber       *string                            `json:"cardNumber"`
	MemberId         *string                            `json:"memberId"`
	BeneficiaryPlan  MemberInformation_BeneficiaryPlan  `json:"beneficiaryPlan"`
	IndividualPolicy MemberInformation_IndividualPolicy `json:"individualPolicy"`
	JoinDate         *time.Time                         `json:"joinDate"`
	ExpiredDate      time.Time                          `json:"expiredDate"`
	PolicyHolder     MemberInformation_PolicyHolder     `json:"policyHolder"`
	Corporate        MemberInformation_Corporate        `json:"corporate"`
	Payer            Payer                              `json:"payer"`
}

func NewCaseSummary_MemberInformation() *CaseSummary_MemberInformation {
	return &CaseSummary_MemberInformation{
		CardNumber: nil,
		MemberId:   nil,
		JoinDate:   nil,
	}
}

type MemberInformation_BeneficiaryPlan struct {
	Id     int  `json:"id"`
	PlanId *int `json:"planId"`
}

func NewMemberInformation_BeneficiaryPlan() *MemberInformation_BeneficiaryPlan {
	return &MemberInformation_BeneficiaryPlan{
		PlanId: nil,
	}
}

type MemberInformation_IndividualPolicy struct {
	Id       *int    `json:"id"`
	PolicyNo *string `json:"policyNo"`
}

func NewMemberInformation_IndividualPolicy() *MemberInformation_IndividualPolicy {
	return &MemberInformation_IndividualPolicy{
		Id:       nil,
		PolicyNo: nil,
	}
}

type MemberInformation_PolicyHolder struct {
	Id       int    `json:"id"`
	PolicyNo string `json:"policyNo"`
}

type MemberInformation_Corporate struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewMemberInformation_Corporate() *MemberInformation_Corporate {
	return &MemberInformation_Corporate{
		Name: nil,
	}
}

type Payer struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewPayer() *Payer {
	return &Payer{
		Name: nil,
	}
}

type CaseSummary_CasesAdmission struct {
	CasesID                  int                              `json:"casesId"`
	MedicalService           CasesAdmission_MedicalService    `json:"medicalService"`
	SubMedicalService        CasesAdmission_SubMedicalService `json:"subMedicalService"`
	Plan                     CasesAdmission_Plan              `json:"plan"`
	Provider                 CasesAdmission_Provider          `json:"provider"`
	Beneficiary              CasesAdmission_Beneficiary       `json:"beneficiary"`
	BeneficiaryPlan          CasesAdmission_BeneficiaryPlan   `json:"beneficiaryPlan"`
	IndividualPolicy         CasesAdmission_IndividualPolicy  `json:"individualPolicy"`
	Policy                   CasesAdmission_Policy            `json:"policy"`
	Corporate                CasesAdmission_Corporate         `json:"corporate"`
	Payer                    CasesAdmission_Payer             `json:"payer"`
	ClaimType                CasesAdmission_ClaimType         `json:"claimType"`
	Status                   CasesAdmission_Status            `json:"status"`
	CaseNo                   string                           `json:"caseNo"`
	AdmissionDate            *time.Time                       `json:"admissionDate"`
	DischargeDate            *time.Time                       `json:"dischargeDate"`
	RegistrationDate         *time.Time                       `json:"registrationDate"`
	InitialDiagnose          CasesAdmission_InitialDiagnose   `json:"initialDiagnose"`
	FinalDiagnose            CasesAdmission_FinalDiagnose     `json:"finalDiagnose"`
	Remarks                  *string                          `json:"remarks"`
	RequestorTypeID          int                              `json:"requestorTypeId"`
	PathBeneficiarySignature *string                          `json:"pathBeneficiarySignature"`
	PathBeneficiaryPhoto     *string                          `json:"pathBeneficiaryPhoto"`
	PathBeneficiaryIdCard    *string                          `json:"pathBeneficiaryIdCard"`
	CaseId                   *int                             `json:"caseId"`
	BeneficiaryPlanId        *int                             `json:"beneficiaryPlanId"`
	CreateBy                 *string                          `json:"createBy"`
	CreateDate               *time.Time                       `json:"createDate"`
	UpdateBy                 *string                          `json:"updateBy"`
	UpdateDate               *time.Time                       `json:"updateDate"`
	IsDeleted                bool                             `json:"isDeleted"`
	DoctorName               *string                          `json:"doctorName"`
	Reason                   *string                          `json:"reason"`
	LinkCaseId               *int                             `json:"linkCaseId"`
	IsHighPlan               *bool                            `json:"isHighPlan"`
	ReasonClaimTypeId        *int                             `json:"reasonClaimTypeId"`
}

func NewCaseSummary_CasesAdmission() *CaseSummary_CasesAdmission {
	return &CaseSummary_CasesAdmission{
		AdmissionDate:            nil,
		DischargeDate:            nil,
		RegistrationDate:         nil,
		Remarks:                  nil,
		PathBeneficiarySignature: nil,
		PathBeneficiaryPhoto:     nil,
		PathBeneficiaryIdCard:    nil,
		CaseId:                   nil,
		BeneficiaryPlanId:        nil,
		CreateBy:                 nil,
		CreateDate:               nil,
		UpdateBy:                 nil,
		UpdateDate:               nil,
		DoctorName:               nil,
		Reason:                   nil,
		LinkCaseId:               nil,
		ReasonClaimTypeId:        nil,
	}
}

type CasesAdmission_MedicalService struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type CasesAdmission_SubMedicalService struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type CasesAdmission_Plan struct {
	Id       *int    `json:"id"`
	Name     *string `json:"name"`
	CodePlan *string `json:"codePlan"`
}

func NewCasesAdmission_Plan() *CasesAdmission_Plan {
	return &CasesAdmission_Plan{
		Id:       nil,
		Name:     nil,
		CodePlan: nil,
	}
}

type CasesAdmission_Provider struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewCasesAdmission_Provider() *CasesAdmission_Provider {
	return &CasesAdmission_Provider{
		Name: nil,
	}
}

type CasesAdmission_Beneficiary struct {
	Id          int        `json:"id"`
	MemberName  string     `json:"memberName"`
	BirthDate   time.Time  `json:"birthDate"`
	CardNo      *string    `json:"cardNo"`
	MemberId    *string    `json:"memberId"`
	JoinDate    *time.Time `json:"joinDate"`
	ExpiredDate time.Time  `json:"expiredDate"`
}

func NewCasesAdmission_Beneficiary() *CasesAdmission_Beneficiary {
	return &CasesAdmission_Beneficiary{
		CardNo:   nil,
		MemberId: nil,
		JoinDate: nil,
	}
}

type CasesAdmission_BeneficiaryPlan struct {
	Id     int  `json:"id"`
	PlanId *int `json:"planId"`
}

func NewCasesAdmission_BeneficiaryPlan() *CasesAdmission_BeneficiaryPlan {
	return &CasesAdmission_BeneficiaryPlan{
		PlanId: nil,
	}
}

type CasesAdmission_IndividualPolicy struct {
	Id       *int    `json:"id"`
	PolicyNo *string `json:"policyNo"`
}

func NewCasesAdmission_IndividualPolicy() *CasesAdmission_IndividualPolicy {
	return &CasesAdmission_IndividualPolicy{
		Id:       nil,
		PolicyNo: nil,
	}
}

type CasesAdmission_Policy struct {
	Id           int    `json:"id"`
	PolicyHolder string `json:"policyHolder"`
}

type CasesAdmission_Corporate struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewCasesAdmission_Corporate() *CasesAdmission_Corporate {
	return &CasesAdmission_Corporate{
		Name: nil,
	}
}

type CasesAdmission_Payer struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewCasesAdmission_Payer() *CasesAdmission_Payer {
	return &CasesAdmission_Payer{
		Name: nil,
	}
}

type CasesAdmission_ClaimType struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewCasesAdmission_ClaimType() *CasesAdmission_ClaimType {
	return &CasesAdmission_ClaimType{
		Name: nil,
	}
}

type CasesAdmission_Status struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type CasesAdmission_InitialDiagnose struct {
	Date  *time.Time                          `json:"date"`
	Cause *string                             `json:"cause"`
	ICD   []CaseAdmission_InitialDiagnose_ICD `json:"icd"`
}

type CaseAdmission_InitialDiagnose_ICD struct {
	Code        *string `json:"code"`
	Description *string `json:"description"`
}

func NewCasesAdmission_InitialDiagnose() *CasesAdmission_InitialDiagnose {
	return &CasesAdmission_InitialDiagnose{
		Date:  nil,
		Cause: nil,
	}
}

type CasesAdmission_FinalDiagnose struct {
	Cause *string                           `json:"cause"`
	ICD   []CaseAdmission_FinalDiagnose_ICD `json:"icd"`
}

type CaseAdmission_FinalDiagnose_ICD struct {
	Code        *string `json:"code"`
	Description *string `json:"description"`
}

type CaseSummary_BillingSummary struct {
	Id           int                          `json:"id"`
	CaseId       *int                         `json:"caseId"`
	ClaimDetails []BillingSummary_ClaimDetail `json:"claimDetails"`
	Corporate    BillingSummary_Corporate     `json:"corporate"`
	Payer        BillingSummary_Payer         `json:"payer"`
	TotalAmounts BillingSummary_TotalAmount   `json:"totalAmounts"`
}

func NewCaseSummary_BillingSummary() *CaseSummary_BillingSummary {
	return &CaseSummary_BillingSummary{
		CaseId: nil,
	}
}

type BillingSummary_ClaimDetail struct {
	BenefitId     int     `json:"benefitId"`
	BenefitCode   string  `json:"benefitCode"`
	BenefitName   string  `json:"benefitName"`
	ClaimDetailId int     `json:"claimDetailId"`
	Incurred      float64 `json:"incurred"`
	Approved      float64 `json:"approved"`
	Excess        float64 `json:"excess"`
	Remarks       *string `json:"remarks"`
}

func NewBillingSummary_ClaimDetail() *BillingSummary_ClaimDetail {
	return &BillingSummary_ClaimDetail{
		Remarks: nil,
	}
}

type BillingSummary_Corporate struct {
	CorporateId   int     `json:"corporateId"`
	CorporateName *string `json:"corporateName"`
}

func NewBillingSummary_Corporate() *BillingSummary_Corporate {
	return &BillingSummary_Corporate{
		CorporateName: nil,
	}
}

type BillingSummary_Payer struct {
	PayerId   int     `json:"payerId"`
	PayerName *string `json:"payerName"`
}

func NewBillingSummary_Payer() *BillingSummary_Payer {
	return &BillingSummary_Payer{
		PayerName: nil,
	}
}

type BillingSummary_TotalAmount struct {
	TotalIncurred float64 `json:"totalIncurred"`
	TotalApproved float64 `json:"totalApproved"`
	TotalExcess   float64 `json:"totalExcess"`
}
