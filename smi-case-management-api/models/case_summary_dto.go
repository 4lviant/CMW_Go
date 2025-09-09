package models

import "smi-case-management-api/models/entities"

type DTO_CaseSummary struct {
	MememberInformation []CaseSummary_MemberInformation `json:"memberInformation"`
	CaseAdmission       CaseSummary_CaseAdmission       `json:"caseAdmission"`
	BillingSummary      CaseSummary_BillingSummary      `json:"billingSummary"`
}

func NewDTO_CaseSummary() *DTO_CaseSummary {
	return &DTO_CaseSummary{
		MememberInformation: []CaseSummary_MemberInformation{},
		CaseAdmission:       CaseSummary_CaseAdmission{},
		BillingSummary:      CaseSummary_BillingSummary{},
	}
}

type CaseSummary_MemberInformation struct {
	Beneficiary entities.Beneficiary `json:"beneficiary"`
	IndPolicy   entities.IndPolicy   `json:"indPolicy"`
	Policy      entities.Policy      `json:"policy"`
	Corporate   entities.Corporate   `json:"corporate"`
	Payer       entities.Payer       `json:"payer"`
}

func NewCaseSummary_MemberInformation() *CaseSummary_MemberInformation {
	return &CaseSummary_MemberInformation{
		Beneficiary: entities.Beneficiary{},
		IndPolicy:   entities.IndPolicy{},
		Policy:      entities.Policy{},
		Corporate:   entities.Corporate{},
		Payer:       entities.Payer{},
	}
}

type CaseSummary_CaseAdmission struct {
	Case              entities.Case              `json:"case"`
	MedicalService    entities.MedicalService    `json:"medicalService"`
	SubMedicalService entities.SubMedicalService `json:"subMedicalService"`
	PlanMaster        entities.PlanMaster        `json:"planMaster"`
	Provider          entities.Provider          `json:"provider"`
	Beneficiary       entities.Beneficiary       `json:"beneficiary"`
	BeneficiaryPlan   entities.BeneficiaryPlan   `json:"beneficiaryPlan"`
	IndPolicy         entities.IndPolicy         `json:"indPolicy"`
	Policy            entities.Policy            `json:"policy"`
	Corporate         entities.Corporate         `json:"corporate"`
	Payer             entities.Payer             `json:"payer"`
	ClaimType         entities.ClaimType         `json:"claimType"`
	Status            entities.Status            `json:"status"`
}

func NewCaseSummary_CaseAdmission() *CaseSummary_CaseAdmission {
	return &CaseSummary_CaseAdmission{
		Case:              entities.Case{},
		MedicalService:    entities.MedicalService{},
		SubMedicalService: entities.SubMedicalService{},
		PlanMaster:        entities.PlanMaster{},
		Provider:          entities.Provider{},
		Beneficiary:       entities.Beneficiary{},
		BeneficiaryPlan:   entities.BeneficiaryPlan{},
		IndPolicy:         entities.IndPolicy{},
		Policy:            entities.Policy{},
		Corporate:         entities.Corporate{},
		Payer:             entities.Payer{},
		ClaimType:         entities.ClaimType{},
		Status:            entities.Status{},
	}
}

type CaseSummary_BillingSummary struct {
	Case        entities.Case          `json:"case"`
	ClaimDetail []entities.ClaimDetail `json:"claimDetail"`
	Benefit     []entities.Benefit     `json:"benefit"`
	Corporate   entities.Corporate     `json:"corporate"`
	Payer       entities.Payer         `json:"payer"`
}

func NewCaseSummary_BillingSummary() *CaseSummary_BillingSummary {
	return &CaseSummary_BillingSummary{
		Case:        entities.Case{},
		ClaimDetail: []entities.ClaimDetail{},
		Benefit:     []entities.Benefit{},
		Corporate:   entities.Corporate{},
		Payer:       entities.Payer{},
	}
}
