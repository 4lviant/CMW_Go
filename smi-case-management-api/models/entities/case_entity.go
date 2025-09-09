package entities

import "time"

type Case struct {
	Id                       int        `json:"id"`
	MedicalServiceId         int        `json:"medicalServiceID"`
	SubMedicalServiceId      int        `json:"subMedicalServiceID"`
	PlanId                   int        `json:"planID"`
	ProviderId               int        `json:"providerID"`
	BeneficiaryId            int        `json:"beneficiaryID"`
	ClaimTypeId              int        `json:"claimTypeID"`
	CaseStatusId             int        `json:"caseStatusID"`
	CaseNo                   string     `json:"caseNo"`
	AdmissionDate            *time.Time `json:"admissionDate"` // should be not null
	DischargeDate            *time.Time `json:"dischargeDate"`
	RegistrationDate         *time.Time `json:"registrationDate"`
	InitialDiagnoseIcdId     *int       `json:"initialDiagnoseIcdID"`
	InitialDiagnoseIcdCode   *string    `json:"initialDiagnoseIcdCode"`
	InitialDiagnoseIcdDesc   *string    `json:"initialDiagnoseIcdDesc"`
	InitialDiagnoseIcd2Id    *int       `json:"initialDiagnoseIcd2ID"`
	InitialDiagnoseIcd2Code  *string    `json:"initialDiagnoseIcd2Code"`
	InitialDiagnoseIcd2Desc  *string    `json:"initialDiagnoseIcd2Desc"`
	InitialDiagnoseIcd3Id    *int       `json:"initialDiagnoseIcd3ID"`
	InitialDiagnoseIcd3Code  *string    `json:"initialDiagnoseIcd3Code"`
	InitialDiagnoseIcd3Desc  *string    `json:"initialDiagnoseIcd3Desc"`
	InitialDiagnoseIcd4Id    *int       `json:"initialDiagnoseIcd4ID"`
	InitialDiagnoseIcd4Code  *string    `json:"initialDiagnoseIcd4Code"`
	InitialDiagnoseIcd4Desc  *string    `json:"initialDiagnoseIcd4Desc"`
	InitialDiagnoseIcd5Id    *int       `json:"initialDiagnoseIcd5ID"`
	InitialDiagnoseIcd5Code  *string    `json:"initialDiagnoseIcd5Code"`
	InitialDiagnoseIcd5Desc  *string    `json:"initialDiagnoseIcd5Desc"`
	InitialDiagnoseDate      *time.Time `json:"initialDiagnoseDate"`
	InitialDiagnoseCause     *string    `json:"initialDiagnoseCause"`
	FinalDiagnoseIcd1Id      *int       `json:"finalDiagnoseIcd1ID"`
	FinalDiagnoseIcd1Code    *string    `json:"finalDiagnoseIcd1Code"`
	FinalDiagnoseIcd1Desc    *string    `json:"finalDiagnoseIcd1Desc"`
	FinalDiagnoseIcd2Id      *int       `json:"finalDiagnoseIcd2ID"`
	FinalDiagnoseIcd2Code    *string    `json:"finalDiagnoseIcd2Code"`
	FinalDiagnoseIcd2Desc    *string    `json:"finalDiagnoseIcd2Desc"`
	FinalDiagnoseIcd3Id      *int       `json:"finalDiagnoseIcd3ID"`
	FinalDiagnoseIcd3Code    *string    `json:"finalDiagnoseIcd3Code"`
	FinalDiagnoseIcd3Desc    *string    `json:"finalDiagnoseIcd3Desc"`
	FinalDiagnoseIcd4Id      *int       `json:"finalDiagnoseIcd4ID"`
	FinalDiagnoseIcd4Code    *string    `json:"finalDiagnoseIcd4Code"`
	FinalDiagnoseIcd4Desc    *string    `json:"finalDiagnoseIcd4Desc"`
	FinalDiagnoseIcd5Id      *int       `json:"finalDiagnoseIcd5ID"`
	FinalDiagnoseIcd5Code    *string    `json:"finalDiagnoseIcd5Code"`
	FinalDiagnoseIcd5Desc    *string    `json:"finalDiagnoseIcd5Desc"`
	FinalDiagnoseCause       *string    `json:"finalDiagnoseCause"`
	HospitalizeIndication    *string    `json:"hospitalizeIndication"`
	Remarks                  *string    `json:"remarks"`
	RequestorTypeId          int        `json:"requestorTypeID"`
	PathBeneficiarySignature *string    `json:"pathBeneficiarySignature"`
	PathBeneficiaryPhoto     *string    `json:"pathBeneficiaryPhoto"`
	PathBeneficiaryIdCard    *string    `json:"pathBeneficiaryIdCard"`
	CaseId                   *int       `json:"caseID"`
	BeneficiaryPlanId        *int       `json:"beneficiaryPlanID"`
	CreateBy                 *string    `json:"createBy"`
	CreateDate               *time.Time `json:"createDate"`
	UpdateBy                 *string    `json:"updateBy"`
	UpdateDate               *time.Time `json:"updateDate"`
	IsDeleted                bool       `json:"isDeleted"`
	DoctorName               *string    `json:"doctorName"`
	Reason                   *string    `json:"reason"`
	LinkCaseId               *int       `json:"linkCaseID"`
	IsHighPlan               *bool      `json:"isHighPlan"`
	ReasonClaimTypeId        *int       `json:"reasonClaimTypeID"`

	Beneficiary         Beneficiary       `json:"beneficiary"`
	Payer               Payer             `json:"payer"`
	Corporate           Corporate         `json:"corporate"`
	Provider            Provider          `json:"provider"`
	MedicalService      MedicalService    `json:"medicalService"`
	SubMedicalService   SubMedicalService `json:"subMedicalService"`
	ClaimType           ClaimType         `json:"claimType"`
	Status              Status            `json:"status"`
	PlanMaster          PlanMaster        `json:"planMaster"`
	InitialDiagnoseIcd1 Icd               `json:"initialDiagnoseIcd1"`
	InitialDiagnoseIcd2 Icd               `json:"initialDiagnoseIcd2"`
	InitialDiagnoseIcd3 Icd               `json:"initialDiagnoseIcd3"`
	InitialDiagnoseIcd4 Icd               `json:"initialDiagnoseIcd4"`
	InitialDiagnoseIcd5 Icd               `json:"initialDiagnoseIcd5"`
	FinalDiagnoseIcd1   Icd               `json:"finalDiagnoseIcd1"`
	FinalDiagnoseIcd2   Icd               `json:"finalDiagnoseIcd2"`
	FinalDiagnoseIcd3   Icd               `json:"finalDiagnoseIcd3"`
	FinalDiagnoseIcd4   Icd               `json:"finalDiagnoseIcd4"`
	FinalDiagnoseIcd5   Icd               `json:"finalDiagnoseIcd5"`

	TotalIncurred float64 `json:"totalIncurred"`
	TotalExcess   float64 `json:"totalExcess"`
	TotalApproved float64 `json:"totalApproved"`
}

func NewCase() *Case {
	return &Case{
		AdmissionDate:            nil,
		DischargeDate:            nil,
		RegistrationDate:         nil,
		InitialDiagnoseIcdId:     nil,
		InitialDiagnoseIcd2Id:    nil,
		InitialDiagnoseIcd3Id:    nil,
		InitialDiagnoseIcd4Id:    nil,
		InitialDiagnoseIcd5Id:    nil,
		InitialDiagnoseDate:      nil,
		InitialDiagnoseCause:     nil,
		FinalDiagnoseIcd1Id:      nil,
		FinalDiagnoseIcd2Id:      nil,
		FinalDiagnoseIcd3Id:      nil,
		FinalDiagnoseIcd4Id:      nil,
		FinalDiagnoseIcd5Id:      nil,
		FinalDiagnoseCause:       nil,
		HospitalizeIndication:    nil,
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
		IsHighPlan:               nil,
		ReasonClaimTypeId:        nil,

		Beneficiary:       *NewBeneficiary(),
		Payer:             *NewPayer(),
		Corporate:         *NewCorporate(),
		Provider:          *NewProvider(),
		MedicalService:    *NewMedicalService(),
		SubMedicalService: *NewSubMedicalService(),
		ClaimType:         *NewClaimType(),
		Status:            *NewStatus(),
		PlanMaster:        *NewPlanMaster(),
	}
}
