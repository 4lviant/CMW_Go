package models

import (
	"smi-case-management-api/models/entities"
)

type DTO struct {
	ActivityCategory                           entities.ActivityCategoryMaster `json:"activityCategoryMaster"`
	ActivityDocChecklist                       entities.ActivityDocChecklist   `json:"activityDocChecklist"`
	Activity                                   entities.Activity               `json:"activity"`
	ActivityRemark                             entities.ActivityRemark         `json:"activityRemark"`
	ActivityStatus                             entities.ActivityStatusMaster   `json:"activityStatusMaster"`
	ActivitySubject                            entities.ActivitySubjectMaster  `json:"activitySubjectMaster"`
	Case                                       entities.Case                   `json:"case"`
	CaseAssessment                             entities.CaseAssessment         `json:"caseAssessment"`
	CaseMonitoring                             entities.CaseMonitoring         `json:"caseMonitoring"`
	CaseRelatedCondition                       entities.CaseRelatedCondition   `json:"caseRelatedCondition"`
	PreAdmissionAssesment_CaseRelatedCondition []entities.CaseRelatedCondition `json:"caseRelatedCondition"`
	DocCategory                                entities.DocCategoryMaster      `json:"docCategoryMaster"`
	DocSection                                 entities.DocSectionMaster       `json:"docSectionMaster"`
	DocType                                    entities.DocTypeMaster          `json:"docTypeMaster"`
	Beneficiary                                entities.Beneficiary            `json:"beneficiary"`
	Payer                                      entities.Payer                  `json:"payer"`
	Corporate                                  entities.Corporate              `json:"corporate"`
	Provider                                   entities.Provider               `json:"provider"`
	MedicalService                             entities.MedicalService         `json:"medicalService"`
	SubMedicalService                          entities.SubMedicalService      `json:"subMedicalService"`
	ClaimType                                  entities.ClaimType              `json:"claimType"`
	ClaimBatch                                 entities.ClaimBatch             `json:"claimBatch"`
	Status                                     entities.Status                 `json:"status"`
	PlanMaster                                 entities.PlanMaster             `json:"planMaster"`
	IndPolicy                                  entities.IndPolicy              `json:"indPolicy"`
	Policy                                     entities.Policy                 `json:"policy"`
	BeneficiaryPlan                            entities.BeneficiaryPlan        `json:"beneficiaryPlan"`
	RoomType                                   entities.RoomType               `json:"roomType"`
	RoomClass                                  entities.RoomClass              `json:"roomClass"`
	RelatedCondition                           entities.RelatedCondition       `json:"relatedCondition"`
	MonitoringCategory                         entities.MonitoringCategory     `json:"monitoringCategory"`
	Benefit                                    entities.Benefit                `json:"benefit"`
	ClaimDetail                                entities.ClaimDetail            `json:"claimDetail"`
	Claim                                      entities.Claim                  `json:"claim"`

	PreAdmissionData      DTO_PreAdmissionData            `json:"preAdmissionData"`
	Activities            []entities.Activity             `json:"activities"`
	Beneficiaries         []entities.Beneficiary          `json:"beneficiaries"`
	Cases                 []entities.Case                 `json:"cases"`
	ActivityDocChecklists []entities.ActivityDocChecklist `json:"activityDocChecklists"`
	CaseMonitorings       []entities.CaseMonitoring       `json:"caseMonitorings"`
	CaseRelatedConditions []entities.CaseRelatedCondition `json:"caseRelatedConditions"`
}

func NewDTO() *DTO {
	return &DTO{
		ActivityCategory:     *entities.NewActivityCategoryMaster(),
		ActivityDocChecklist: *entities.NewActivityDocChecklist(),
		Activity:             *entities.NewActivity(),
		ActivityRemark:       *entities.NewActivityRemark(),
		ActivityStatus:       *entities.NewActivityStatusMaster(),
		ActivitySubject:      *entities.NewActivitySubjectMaster(),
		Case:                 *entities.NewCase(),
		CaseAssessment:       *entities.NewCaseAssessment(),
		CaseMonitoring:       *entities.NewCaseMonitoring(),
		CaseRelatedCondition: *entities.NewCaseRelatedCondition(),
		DocCategory:          *entities.NewDocCategoryMaster(),
		DocSection:           *entities.NewDocSectionMaster(),
		DocType:              *entities.NewDocTypeMaster(),
		Beneficiary:          *entities.NewBeneficiary(),
		Payer:                *entities.NewPayer(),
		Corporate:            *entities.NewCorporate(),
		Provider:             *entities.NewProvider(),
		MedicalService:       *entities.NewMedicalService(),
		SubMedicalService:    *entities.NewSubMedicalService(),
		ClaimType:            *entities.NewClaimType(),
		ClaimBatch:           *entities.NewClaimBatch(),
		Status:               *entities.NewStatus(),
		PlanMaster:           *entities.NewPlanMaster(),
		IndPolicy:            *entities.NewIndPolicy(),
		Policy:               *entities.NewPolicy(),
		BeneficiaryPlan:      *entities.NewBeneficiaryPlan(),
		RoomType:             *entities.NewRoomType(),
		RoomClass:            *entities.NewRoomClass(),
		RelatedCondition:     *entities.NewRelatedCondition(),
		MonitoringCategory:   *entities.NewMonitoringCategory(),
		Benefit:              *entities.NewBenefit(),
		ClaimDetail:          *entities.NewClaimDetail(),
		Claim:                *entities.NewClaim(),
	}
}

type DTO_PreAdmissionData struct {
	Case entities.Case `json:"case"`
}

func NewDTO_PreAdmissionData() *DTO_PreAdmissionData {
	return &DTO_PreAdmissionData{
		Case: *entities.NewCase(),
	}
}
