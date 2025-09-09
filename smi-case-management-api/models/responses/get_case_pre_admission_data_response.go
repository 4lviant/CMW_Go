package responses

import "time"

type GetCasePreAdmissionData struct {
	Activities            []GetCasePreAdmissionData_Activity             `json:"activities"`
	Beneficiaries         []GetCasePreAdmissionData_Beneficiary          `json:"memberInformation"`
	Cases                 []GetCasePreAdmissionData_Case                 `json:"casesAdmission"`
	ActivityDocChecklists []GetCasePreAdmissionData_ActivityDocChecklist `json:"documentChecklist"`
	CaseMonitorings       []GetCasePreAdmissionData_CaseMonitoring       `json:"monitoringAssessment"`
	CaseRelatedConditions []GetCasePreAdmissionData_CaseRelatedCondition `json:"caseRelatedCondition"`

	//
	// Case              GetCasePreAdmissionData_Case              `json:"cases"`
	// MedicalService    GetCasePreAdmissionData_MedicalService    `json:"medicalService"`
	// SubMedicalService GetCasePreAdmissionData_SubMedicalService `json:"subMedicalService"`
	// PlanMaster        GetCasePreAdmissionData_PlanMaster        `json:"planMaster"`
	// Beneficiary       GetCasePreAdmissionData_Beneficiary       `json:"beneficiary"`
	// ClaimType         GetCasePreAdmissionData_ClaimType         `json:"claimType"`
	// Status            GetCasePreAdmissionData_Status            `json:"status"`
	// Icd               GetCasePreAdmissionData_Icd               `json:"icd"`
}

func NewGetCasePreAdmissionData() *GetCasePreAdmissionData {
	return &GetCasePreAdmissionData{
		Activities:            make([]GetCasePreAdmissionData_Activity, 0),
		Beneficiaries:         make([]GetCasePreAdmissionData_Beneficiary, 0),
		Cases:                 make([]GetCasePreAdmissionData_Case, 0),
		ActivityDocChecklists: make([]GetCasePreAdmissionData_ActivityDocChecklist, 0),
		CaseMonitorings:       make([]GetCasePreAdmissionData_CaseMonitoring, 0),
		CaseRelatedConditions: make([]GetCasePreAdmissionData_CaseRelatedCondition, 0),

		// Case:              *NewGetCasePreAdmissionData_Case(),
		// MedicalService:    *NewGetCasePreAdmissionData_MedicalService(),
		// SubMedicalService: *NewGetCasePreAdmissionData_SubMedicalService(),
		// PlanMaster:        *NewGetCasePreAdmissionData_PlanMaster(),
		// Beneficiary:       *NewGetCasePreAdmissionData_Beneficiary(),
		// ClaimType:         *NewGetCasePreAdmissionData_ClaimType(),
		// Status:            *NewGetCasePreAdmissionData_Status(),
	}
}

/**
 * Activity
 */

type GetCasePreAdmissionData_Activity struct {
	Id               int                                                     `json:"id"`
	CaseId           int                                                     `json:"caseId"`
	ActivityProcess  string                                                  `json:"activityProcess"`
	ActivityCategory GetCasePreAdmissionData_Activity_ActivityCategoryMaster `json:"activityCategory"`
	ActivitySubject  GetCasePreAdmissionData_Activity_ActivitySubjectMaster  `json:"activitySubject"`
	Status           GetCasePreAdmissionData_Activity_Status                 `json:"activityStatus"`
	Notes            string                                                  `json:"notes"`
	OpenDate         *time.Time                                              `json:"openDate"`
	OpenUser         *string                                                 `json:"openUser"`
	InProgressDate   *time.Time                                              `json:"inProgressDate"`
	InProgressUser   *string                                                 `json:"inProgressUser"`
	DoneDate         *time.Time                                              `json:"doneDate"`
	DoneUser         *string                                                 `json:"doneUser"`
	CreatedDate      *time.Time                                              `json:"createdDate"`
	CreatedBy        *string                                                 `json:"createdBy"`
	RemarkCount      int                                                     `json:"remarkCount"`
}

func NewGetCasePreAdmissionData_Activity() *GetCasePreAdmissionData_Activity {
	return &GetCasePreAdmissionData_Activity{
		ActivityCategory: *NewGetCasePreAdmissionData_Activity_ActivityCategoryMaster(),
		ActivitySubject:  *NewGetCasePreAdmissionData_Activity_ActivitySubjectMaster(),
		Status:           *NewGetCasePreAdmissionData_Activity_Status(),
		OpenDate:         nil,
		OpenUser:         nil,
		InProgressDate:   nil,
		InProgressUser:   nil,
		DoneDate:         nil,
		DoneUser:         nil,
		CreatedDate:      nil,
		CreatedBy:        nil,
	}
}

type GetCasePreAdmissionData_Activity_ActivityCategoryMaster struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetCasePreAdmissionData_Activity_ActivityCategoryMaster() *GetCasePreAdmissionData_Activity_ActivityCategoryMaster {
	return &GetCasePreAdmissionData_Activity_ActivityCategoryMaster{
		Name: nil,
	}
}

type GetCasePreAdmissionData_Activity_ActivitySubjectMaster struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetCasePreAdmissionData_Activity_ActivitySubjectMaster() *GetCasePreAdmissionData_Activity_ActivitySubjectMaster {
	return &GetCasePreAdmissionData_Activity_ActivitySubjectMaster{
		Name: nil,
	}
}

type GetCasePreAdmissionData_Activity_Status struct {
	Id         int     `json:"id"`
	Name       string  `json:"name"`
	Code       *string `json:"code"`
	GroupName  *string `json:"groupName"`
	StatusDesc *string `json:"description"`
}

func NewGetCasePreAdmissionData_Activity_Status() *GetCasePreAdmissionData_Activity_Status {
	return &GetCasePreAdmissionData_Activity_Status{
		Code:       nil,
		GroupName:  nil,
		StatusDesc: nil,
	}
}

// type GetCasePreAdmissionData_ActivityCategoryMaster struct {
// 	Id   int     `json:"id"`
// 	Name *string `json:"name"`
// }

// func NewGetCasePreAdmissionData_ActivityCategoryMaster() *GetCasePreAdmissionData_ActivityCategoryMaster {
// 	return &GetCasePreAdmissionData_ActivityCategoryMaster{
// 		Name: nil,
// 	}
// }

// type GetCasePreAdmissionData_ActivitySubjectMaster struct {
// 	Id   int     `json:"id"`
// 	Name *string `json:"name"`
// }

// func NewGetCasePreAdmissionData_ActivitySubjectMaster() *GetCasePreAdmissionData_ActivitySubjectMaster {
// 	return &GetCasePreAdmissionData_ActivitySubjectMaster{
// 		Name: nil,
// 	}
// }

/**
 * Beneficiary
 */

type GetCasePreAdmissionData_Beneficiary struct {
	Id              int                                                 `json:"id"`
	MemberName      string                                              `json:"patientName"`
	Birthdate       time.Time                                           `json:"birthDate"`
	ClientCardNo    *string                                             `json:"cardNumber"`
	ClientMemberId  *string                                             `json:"memberId"` // should be not null
	BeneficiaryPlan GetCasePreAdmissionData_Beneficiary_BeneficiaryPlan `json:"beneficiaryPlan"`
	IndPolicy       GetCasePreAdmissionData_Beneficiary_IndPolicy       `json:"individualPolicy"`
	JoinDate        *time.Time                                          `json:"joinDate"`
	ExpiredDate     time.Time                                           `json:"expiredDate"`
	Policy          GetCasePreAdmissionData_Beneficiary_Policy          `json:"policyHolder"`
	Corporate       GetCasePreAdmissionData_Beneficiary_Corporate       `json:"corporate"`
	Payer           GetCasePreAdmissionData_Beneficiary_Payer           `json:"payer"`
}

func NewGetCasePreAdmissionData_Beneficiary() *GetCasePreAdmissionData_Beneficiary {
	return &GetCasePreAdmissionData_Beneficiary{
		ClientCardNo:    nil,
		ClientMemberId:  nil,
		BeneficiaryPlan: *NewGetCasePreAdmissionData_Beneficiary_BeneficiaryPlan(),
		IndPolicy:       *NewGetCasePreAdmissionData_Beneficiary_IndPolicy(),
		JoinDate:        nil,
		Policy:          *NewGetCasePreAdmissionData_Beneficiary_Policy(),
		Corporate:       *NewGetCasePreAdmissionData_Beneficiary_Corporate(),
		Payer:           *NewGetCasePreAdmissionData_Beneficiary_Payer(),
	}
}

type GetCasePreAdmissionData_Beneficiary_BeneficiaryPlan struct {
	Id     int  `json:"id"`
	PlanId *int `json:"planId"`
}

func NewGetCasePreAdmissionData_Beneficiary_BeneficiaryPlan() *GetCasePreAdmissionData_Beneficiary_BeneficiaryPlan {
	return &GetCasePreAdmissionData_Beneficiary_BeneficiaryPlan{
		PlanId: nil,
	}
}

type GetCasePreAdmissionData_Beneficiary_IndPolicy struct {
	Id       *int    `json:"id"`       // should be not null
	PolicyNo *string `json:"policyNo"` // should be not null
}

func NewGetCasePreAdmissionData_Beneficiary_IndPolicy() *GetCasePreAdmissionData_Beneficiary_IndPolicy {
	return &GetCasePreAdmissionData_Beneficiary_IndPolicy{
		Id:       nil,
		PolicyNo: nil,
	}
}

type GetCasePreAdmissionData_Beneficiary_Policy struct {
	Id       int    `json:"id"`
	PolicyNo string `json:"policyNo"`
}

func NewGetCasePreAdmissionData_Beneficiary_Policy() *GetCasePreAdmissionData_Beneficiary_Policy {
	return &GetCasePreAdmissionData_Beneficiary_Policy{}
}

type GetCasePreAdmissionData_Beneficiary_Corporate struct {
	Id            int     `json:"id"`
	CorporateName *string `json:"name"`
}

func NewGetCasePreAdmissionData_Beneficiary_Corporate() *GetCasePreAdmissionData_Beneficiary_Corporate {
	return &GetCasePreAdmissionData_Beneficiary_Corporate{
		CorporateName: nil,
	}
}

type GetCasePreAdmissionData_Beneficiary_Payer struct {
	Id        int     `json:"id"`
	PayerName *string `json:"name"`
}

func NewGetCasePreAdmissionData_Beneficiary_Payer() *GetCasePreAdmissionData_Beneficiary_Payer {
	return &GetCasePreAdmissionData_Beneficiary_Payer{
		PayerName: nil,
	}
}

/**
 * Case
 */

type GetCasePreAdmissionData_Case struct {
	Id                int                                            `json:"casesId"`
	MedicalService    GetCasePreAdmissionData_Case_MedicalService    `json:"medicalService"`
	SubMedicalService GetCasePreAdmissionData_Case_SubMedicalService `json:"subMedicalService"`
	PlanMaster        GetCasePreAdmissionData_Case_PlanMaster        `json:"plan"`
	Provider          GetCasePreAdmissionData_Case_Provider          `json:"provider"`
	Beneficiary       GetCasePreAdmissionData_Case_Beneficiary       `json:"beneficiary"`
	ClaimType         GetCasePreAdmissionData_Case_ClaimType         `json:"claimType"`
	Status            GetCasePreAdmissionData_Case_Status            `json:"status"`
	CaseNo            string                                         `json:"caseNo"`
	AdmissionDate     *string                                        `json:"admissionDate"`
	DischargeDate     *string                                        `json:"dischargeDate"`
	RegistrationDate  *string                                        `json:"registrationDate"`
	InitialDiagnose   GetCasePreAdmissionData_Case_InitialDiagnose   `json:"initialDiagnose"`
	FinalDiagnose     GetCasePreAdmissionData_Case_FinalDiagnose     `json:"finalDiagnose"`
	// InitialDiagnoseDate      *string                                        `json:"initialDiagnoseDate"`
	// InitialDiagnoseCause     *string                                        `json:"initialDiagnoseCause"`
	// FinalDiagnoseCause       *string                                        `json:"finalDiagnoseCause"`
	Remarks                  *string `json:"remarks"`
	RequestorTypeId          int     `json:"requestorTypeId"`
	PathBeneficiarySignature *string `json:"pathBeneficiarySignature"`
	PathBeneficiaryPhoto     *string `json:"pathBeneficiaryPhoto"`
	PathBeneficiaryIdCard    *string `json:"pathBeneficiaryIdCard"`
	CaseId                   *int    `json:"caseId"`
	BeneficiaryPlanId        *int    `json:"beneficiaryPlanId"`
	CreateBy                 *string `json:"createBy"`
	CreateDate               *string `json:"createDate"`
	UpdateBy                 *string `json:"updateBy"`
	UpdateDate               *string `json:"updateDate"`
	IsDeleted                bool    `json:"isDeleted"`
	DoctorName               *string `json:"doctorName"`
	Reason                   *string `json:"reason"`
	LinkCaseId               *int    `json:"linkCaseId"`
	IsHighPlan               *bool   `json:"isHighPlan"`
	ReasonClaimTypeId        *int    `json:"reasonClaimTypeId"`
	// InitialDiagnoseIcdId     *int    `json:"initialDiagnoseIcdId"`
	// InitialDiagnoseIcd2Id    *int    `json:"initialDiagnoseIcd2Id"`
	// InitialDiagnoseIcd3Id    *int    `json:"initialDiagnoseIcd3Id"`
	// InitialDiagnoseIcd4Id    *int    `json:"initialDiagnoseIcd4Id"`
	// InitialDiagnoseIcd5Id    *int    `json:"initialDiagnoseIcd5Id"`
	// FinalDiagnoseIcd1Id      *int    `json:"finalDiagnoseIcd1Id"`
	// FinalDiagnoseIcd2Id      *int    `json:"finalDiagnoseIcd2Id"`
	// FinalDiagnoseIcd3Id      *int    `json:"finalDiagnoseIcd3Id"`
	// FinalDiagnoseIcd4Id      *int    `json:"finalDiagnoseIcd4Id"`
	// FinalDiagnoseIcd5Id      *int    `json:"finalDiagnoseIcd5Id"`
}

func NewGetCasePreAdmissionData_Case() *GetCasePreAdmissionData_Case {
	return &GetCasePreAdmissionData_Case{
		MedicalService:    *NewGetCasePreAdmissionData_Case_MedicalService(),
		SubMedicalService: *NewGetCasePreAdmissionData_Case_SubMedicalService(),
		PlanMaster:        *NewGetCasePreAdmissionData_Case_PlanMaster(),
		Provider:          *NewGetCasePreAdmissionData_Case_Provider(),
		Beneficiary:       *NewGetCasePreAdmissionData_Case_Beneficiary(),
		ClaimType:         *NewGetCasePreAdmissionData_Case_ClaimType(),
		Status:            *NewGetCasePreAdmissionData_Case_Status(),
		InitialDiagnose:   *NewGetCasePreAdmissionData_Case_InitialDiagnose(),
		FinalDiagnose:     *NewGetCasePreAdmissionData_Case_FinalDiagnose(),
		// InitialDiagnoseDate: nil,
		// InitialDiagnoseCause: nil,
		// FinalDiagnoseCause:   nil,
		Remarks:                  nil,
		RequestorTypeId:          0,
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
	}
}

type GetCasePreAdmissionData_Case_MedicalService struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func NewGetCasePreAdmissionData_Case_MedicalService() *GetCasePreAdmissionData_Case_MedicalService {
	return &GetCasePreAdmissionData_Case_MedicalService{}
}

type GetCasePreAdmissionData_Case_SubMedicalService struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func NewGetCasePreAdmissionData_Case_SubMedicalService() *GetCasePreAdmissionData_Case_SubMedicalService {
	return &GetCasePreAdmissionData_Case_SubMedicalService{}
}

type GetCasePreAdmissionData_Case_PlanMaster struct {
	Id   *int    `json:"id"`
	Name *string `json:"name"`
	Code *string `json:"codePlan"`
}

func NewGetCasePreAdmissionData_Case_PlanMaster() *GetCasePreAdmissionData_Case_PlanMaster {
	return &GetCasePreAdmissionData_Case_PlanMaster{
		Id:   nil,
		Name: nil,
		Code: nil,
	}
}

type GetCasePreAdmissionData_Case_Provider struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetCasePreAdmissionData_Case_Provider() *GetCasePreAdmissionData_Case_Provider {
	return &GetCasePreAdmissionData_Case_Provider{
		Name: nil,
	}
}

type GetCasePreAdmissionData_Case_Beneficiary struct {
	Id         int    `json:"id"`
	MemberName string `json:"memberName"`
}

func NewGetCasePreAdmissionData_Case_Beneficiary() *GetCasePreAdmissionData_Case_Beneficiary {
	return &GetCasePreAdmissionData_Case_Beneficiary{}
}

type GetCasePreAdmissionData_Case_ClaimType struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetCasePreAdmissionData_Case_ClaimType() *GetCasePreAdmissionData_Case_ClaimType {
	return &GetCasePreAdmissionData_Case_ClaimType{
		Name: nil,
	}
}

type GetCasePreAdmissionData_Case_Status struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	// Code       *string `json:"code"`
	// GroupName  *string `json:"group_name"`
	// StatusDesc *string `json:"status_desc"`
}

func NewGetCasePreAdmissionData_Case_Status() *GetCasePreAdmissionData_Case_Status {
	return &GetCasePreAdmissionData_Case_Status{}
}

type GetCasePreAdmissionData_Case_InitialDiagnose struct {
	InitialDiagnoseDate  *time.Time                                         `json:"date"`
	InitialDiagnoseCause *string                                            `json:"cause"`
	Icds                 []GetCasePreAdmissionData_Case_InitialDiagnose_Icd `json:"icd"`
}

func NewGetCasePreAdmissionData_Case_InitialDiagnose() *GetCasePreAdmissionData_Case_InitialDiagnose {
	return &GetCasePreAdmissionData_Case_InitialDiagnose{
		InitialDiagnoseDate:  nil,
		InitialDiagnoseCause: nil,
		Icds:                 make([]GetCasePreAdmissionData_Case_InitialDiagnose_Icd, 0),
	}
}

type GetCasePreAdmissionData_Case_InitialDiagnose_Icd struct {
	InitialDiagnoseCode *string `json:"code"`
	InitialDiagnoseDesc *string `json:"description"`
}

func NewGetCasePreAdmissionData_Case_InitialDiagnose_Icd() *GetCasePreAdmissionData_Case_InitialDiagnose_Icd {
	return &GetCasePreAdmissionData_Case_InitialDiagnose_Icd{
		InitialDiagnoseCode: nil,
		InitialDiagnoseDesc: nil,
	}
}

type GetCasePreAdmissionData_Case_FinalDiagnose struct {
	FinalDiagnoseCause *string                                          `json:"cause"`
	Icds               []GetCasePreAdmissionData_Case_FinalDiagnose_Icd `json:"icd"`
}

func NewGetCasePreAdmissionData_Case_FinalDiagnose() *GetCasePreAdmissionData_Case_FinalDiagnose {
	return &GetCasePreAdmissionData_Case_FinalDiagnose{
		FinalDiagnoseCause: nil,
	}
}

type GetCasePreAdmissionData_Case_FinalDiagnose_Icd struct {
	FinalDiagnoseCode *string `json:"code"`
	FinalDiagnoseDesc *string `json:"description"`
}

func NewGetCasePreAdmissionData_Case_FinalDiagnose_Icd() *GetCasePreAdmissionData_Case_FinalDiagnose_Icd {
	return &GetCasePreAdmissionData_Case_FinalDiagnose_Icd{
		FinalDiagnoseCode: nil,
		FinalDiagnoseDesc: nil,
	}
}

// type GetCasePreAdmissionData_Icd struct {
// 	InitialDiagnose GetCasePreAdmissionData_Icd_InitialDiagnose `json:"initial"`
// 	FinalDiagnose   GetCasePreAdmissionData_Icd_FinalDiagnose   `json:"final"`
// }

// func NewGetCasePreAdmissionData_Icd() *GetCasePreAdmissionData_Icd {
// 	return &GetCasePreAdmissionData_Icd{
// 		InitialDiagnose: *NewGetCasePreAdmissionData_Icd_InitialDiagnose(),
// 		FinalDiagnose:   *NewGetCasePreAdmissionData_Icd_FinalDiagnose(),
// 	}
// }

// type GetCasePreAdmissionData_Icd_InitialDiagnose struct {
// 	InitialDiagnoseCode1 *string `json:"initialDiagnoseCode1"`
// 	InitialDiagnoseDesc1 *string `json:"initialDiagnoseDesc1"`
// 	InitialDiagnoseCode2 *string `json:"initialDiagnoseCode2"`
// 	InitialDiagnoseDesc2 *string `json:"initialDiagnoseDesc2"`
// 	InitialDiagnoseCode3 *string `json:"initialDiagnoseCode3"`
// 	InitialDiagnoseDesc3 *string `json:"initialDiagnoseDesc3"`
// 	InitialDiagnoseCode4 *string `json:"initialDiagnoseCode4"`
// 	InitialDiagnoseDesc4 *string `json:"initialDiagnoseDesc4"`
// 	InitialDiagnoseCode5 *string `json:"initialDiagnoseCode5"`
// 	InitialDiagnoseDesc5 *string `json:"initialDiagnoseDesc5"`
// }

// func NewGetCasePreAdmissionData_Icd_InitialDiagnose() *GetCasePreAdmissionData_Icd_InitialDiagnose {
// 	return &GetCasePreAdmissionData_Icd_InitialDiagnose{
// 		InitialDiagnoseCode1: nil,
// 		InitialDiagnoseDesc1: nil,
// 		InitialDiagnoseCode2: nil,
// 		InitialDiagnoseDesc2: nil,
// 		InitialDiagnoseCode3: nil,
// 		InitialDiagnoseDesc3: nil,
// 		InitialDiagnoseCode4: nil,
// 		InitialDiagnoseDesc4: nil,
// 		InitialDiagnoseCode5: nil,
// 		InitialDiagnoseDesc5: nil,
// 	}
// }

// type GetCasePreAdmissionData_Icd_FinalDiagnose struct {
// 	FinalDiagnoseCode1 *string `json:"finalDiagnoseCode1"`
// 	FinalDiagnoseDesc1 *string `json:"finalDiagnoseDesc1"`
// 	FinalDiagnoseCode2 *string `json:"finalDiagnoseCode2"`
// 	FinalDiagnoseDesc2 *string `json:"finalDiagnoseDesc2"`
// 	FinalDiagnoseCode3 *string `json:"finalDiagnoseCode3"`
// 	FinalDiagnoseDesc3 *string `json:"finalDiagnoseDesc3"`
// 	FinalDiagnoseCode4 *string `json:"finalDiagnoseCode4"`
// 	FinalDiagnoseDesc4 *string `json:"finalDiagnoseDesc4"`
// 	FinalDiagnoseCode5 *string `json:"finalDiagnoseCode5"`
// 	FinalDiagnoseDesc5 *string `json:"finalDiagnoseDesc5"`
// }

// func NewGetCasePreAdmissionData_Icd_FinalDiagnose() *GetCasePreAdmissionData_Icd_FinalDiagnose {
// 	return &GetCasePreAdmissionData_Icd_FinalDiagnose{
// 		FinalDiagnoseCode1: nil,
// 		FinalDiagnoseDesc1: nil,
// 		FinalDiagnoseCode2: nil,
// 		FinalDiagnoseDesc2: nil,
// 		FinalDiagnoseCode3: nil,
// 		FinalDiagnoseDesc3: nil,
// 		FinalDiagnoseCode4: nil,
// 		FinalDiagnoseDesc4: nil,
// 		FinalDiagnoseCode5: nil,
// 		FinalDiagnoseDesc5: nil,
// 	}
// }

/**
 * Document Checklist
 */

type GetCasePreAdmissionData_ActivityDocChecklist struct {
	Case        GetCasePreAdmissionData_ActivityDocChecklist_Case              `json:"cases"`
	Id          int                                                            `json:"idDocCheckList"`
	IsMarked    *bool                                                          `json:"isMarked"`
	DocSection  GetCasePreAdmissionData_ActivityDocChecklist_DocSectionMaster  `json:"section"`
	DocCategory GetCasePreAdmissionData_ActivityDocChecklist_DocCategoryMaster `json:"category"`
	DocType     GetCasePreAdmissionData_ActivityDocChecklist_DocTypeMaster     `json:"type"`
	Activity    GetCasePreAdmissionData_ActivityDocChecklist_Activity          `json:"activity"`
	CreatedBy   *string                                                        `json:"createdBy"`
	CreatedDate *time.Time                                                     `json:"createdDate"`
	MarkedBy    *string                                                        `json:"markedBy"`
	MarkedDate  *time.Time                                                     `json:"markedDate"`
}

func NewGetCasePreAdmissionData_ActivityDocChecklist() *GetCasePreAdmissionData_ActivityDocChecklist {
	return &GetCasePreAdmissionData_ActivityDocChecklist{
		Case:        *NewGetCasePreAdmissionData_ActivityDocChecklist_Case(),
		IsMarked:    nil,
		DocSection:  *NewGetCasePreAdmissionData_ActivityDocChecklist_DocSectionMaster(),
		DocCategory: *NewGetCasePreAdmissionData_ActivityDocChecklist_DocCategoryMaster(),
		DocType:     *NewGetCasePreAdmissionData_ActivityDocChecklist_DocTypeMaster(),
		Activity:    *NewGetCasePreAdmissionData_ActivityDocChecklist_Activity(),
		CreatedBy:   nil,
		CreatedDate: nil,
		MarkedBy:    nil,
		MarkedDate:  nil,
	}
}

type GetCasePreAdmissionData_ActivityDocChecklist_Case struct {
	Id int `json:"caseId"`
}

func NewGetCasePreAdmissionData_ActivityDocChecklist_Case() *GetCasePreAdmissionData_ActivityDocChecklist_Case {
	return &GetCasePreAdmissionData_ActivityDocChecklist_Case{}
}

type GetCasePreAdmissionData_ActivityDocChecklist_DocSectionMaster struct {
	Id   *int    `json:"id"`
	Name *string `json:"name"`
}

func NewGetCasePreAdmissionData_ActivityDocChecklist_DocSectionMaster() *GetCasePreAdmissionData_ActivityDocChecklist_DocSectionMaster {
	return &GetCasePreAdmissionData_ActivityDocChecklist_DocSectionMaster{
		Id:   nil,
		Name: nil,
	}
}

type GetCasePreAdmissionData_ActivityDocChecklist_DocCategoryMaster struct {
	Id   *int    `json:"id"`
	Name *string `json:"name"`
}

func NewGetCasePreAdmissionData_ActivityDocChecklist_DocCategoryMaster() *GetCasePreAdmissionData_ActivityDocChecklist_DocCategoryMaster {
	return &GetCasePreAdmissionData_ActivityDocChecklist_DocCategoryMaster{
		Id:   nil,
		Name: nil,
	}
}

type GetCasePreAdmissionData_ActivityDocChecklist_DocTypeMaster struct {
	Id   *int    `json:"id"`
	Name *string `json:"name"`
}

func NewGetCasePreAdmissionData_ActivityDocChecklist_DocTypeMaster() *GetCasePreAdmissionData_ActivityDocChecklist_DocTypeMaster {
	return &GetCasePreAdmissionData_ActivityDocChecklist_DocTypeMaster{
		Id:   nil,
		Name: nil,
	}
}

type GetCasePreAdmissionData_ActivityDocChecklist_Activity struct {
	Id               int                                                          `json:"id"`
	ActivityStatusId int                                                          `json:"statusActivityId"`
	Status           GetCasePreAdmissionData_ActivityDocChecklist_Activity_Status `json:"status"`
}

func NewGetCasePreAdmissionData_ActivityDocChecklist_Activity() *GetCasePreAdmissionData_ActivityDocChecklist_Activity {
	return &GetCasePreAdmissionData_ActivityDocChecklist_Activity{}
}

type GetCasePreAdmissionData_ActivityDocChecklist_Activity_Status struct {
	Name string `json:"name"`
}

func NewGetCasePreAdmissionData_ActivityDocChecklist_Activity_Status() *GetCasePreAdmissionData_ActivityDocChecklist_Activity_Status {
	return &GetCasePreAdmissionData_ActivityDocChecklist_Activity_Status{}
}

/**
 * Monitoring Assessment
 */

type GetCasePreAdmissionData_CaseMonitoring struct {
	Id                    int                                                       `json:"caseMonitoringId"`
	CaseId                int                                                       `json:"caseId"`
	Symptom               *string                                                   `json:"symptom"`
	SymptomDate           *time.Time                                                `json:"symptomDate"`
	SymptomTime           *string                                                   `json:"symptomTime"`
	Temperature           *float32                                                  `json:"temperature"`
	Pulse                 *int                                                      `json:"pulse"`
	Respiratory           *int                                                      `json:"respiratory"`
	PressureSis           *int                                                      `json:"pressureSis"`
	PressureDis           *int                                                      `json:"pressureDis"`
	TherapyPlan           *string                                                   `json:"therapyPlan"`
	MonitoringCategoryId  *int                                                      `json:"monitoringCategoryId"`
	MonitoringCategory    GetCasePreAdmissionData_CaseMonitoring_MonitoringCategory `json:"monitoringCategory"`
	MonitoringDate        *time.Time                                                `json:"monitoringDate"`
	MonitoringTime        *string                                                   `json:"monitoringTime"`
	MonitoringNote        *string                                                   `json:"monitoringNote"`
	GeneralCondition      *string                                                   `json:"generalCondition"`
	HospitalizeIndication *string                                                   `json:"hospitalizeIndication"`
	Cause                 *string                                                   `json:"cause"`
	CreateBy              *string                                                   `json:"createdBy"`
	CreateDate            *time.Time                                                `json:"createdDate"`
	UpdateBy              *string                                                   `json:"updatedBy"`
	UpdateDate            *time.Time                                                `json:"updatedDate"`
	IsDeleted             *bool                                                     `json:"isDeleted"`
	CaseAssessment        GetCasePreAdmissionData_CaseMonitoring_CaseAssessment     `json:"assessment"`
}

func NewGetCasePreAdmissionData_CaseMonitoring() *GetCasePreAdmissionData_CaseMonitoring {
	return &GetCasePreAdmissionData_CaseMonitoring{
		Symptom:               nil,
		SymptomDate:           nil,
		SymptomTime:           nil,
		Temperature:           nil,
		Pulse:                 nil,
		Respiratory:           nil,
		PressureSis:           nil,
		PressureDis:           nil,
		TherapyPlan:           nil,
		MonitoringCategoryId:  nil,
		MonitoringCategory:    *NewGetCasePreAdmissionData_CaseMonitoring_MonitoringCategory(),
		MonitoringDate:        nil,
		MonitoringTime:        nil,
		MonitoringNote:        nil,
		CreateBy:              nil,
		CreateDate:            nil,
		UpdateBy:              nil,
		UpdateDate:            nil,
		IsDeleted:             nil,
		GeneralCondition:      nil,
		HospitalizeIndication: nil,
		Cause:                 nil,
	}
}

type GetCasePreAdmissionData_CaseMonitoring_MonitoringCategory struct {
	Name string `json:"name"`
}

func NewGetCasePreAdmissionData_CaseMonitoring_MonitoringCategory() *GetCasePreAdmissionData_CaseMonitoring_MonitoringCategory {
	return &GetCasePreAdmissionData_CaseMonitoring_MonitoringCategory{}
}

type GetCasePreAdmissionData_CaseMonitoring_CaseAssessment struct {
	Id               int                                                             `json:"id"`
	RoomType         GetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomType  `json:"roomType"`
	RoomClass        GetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomClass `json:"roomClass"`
	MedicNo          *string                                                         `json:"medicNo"`
	RoomNo           *string                                                         `json:"roomNo"`
	Procedures       *string                                                         `json:"procedures"`
	PractitionerName *string                                                         `json:"practitionerName"`
	RoomPrice        *float64                                                        `json:"roomPrice"`
	CreateBy         *string                                                         `json:"createdBy"`
	CreateDate       *time.Time                                                      `json:"createdDate"`
	UpdateBy         *string                                                         `json:"updatedBy"`
	UpdateDate       *time.Time                                                      `json:"updatedDate"`
	IsDeleted        bool                                                            `json:"isDeleted"`
}

func NewGetCasePreAdmissionData_CaseMonitoring_CaseAssessment() *GetCasePreAdmissionData_CaseMonitoring_CaseAssessment {
	return &GetCasePreAdmissionData_CaseMonitoring_CaseAssessment{
		RoomType:   *NewGetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomType(),
		RoomClass:  *NewGetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomClass(),
		MedicNo:    nil,
		RoomNo:     nil,
		Procedures: nil,
		CreateBy:   nil,
		CreateDate: nil,
		UpdateBy:   nil,
		UpdateDate: nil,
	}
}

type GetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomType struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomType() *GetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomType {
	return &GetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomType{
		Name: nil,
	}
}

type GetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomClass struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

func NewGetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomClass() *GetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomClass {
	return &GetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomClass{
		Name: nil,
	}
}

/**
 * Case Related Condition
 */
type GetCasePreAdmissionData_CaseRelatedCondition struct {
	Id                 int                                                           `json:"id"`
	CaseId             int                                                           `json:"caseId"`
	RelatedConditionId int                                                           `json:"relatedConditionId"`
	RelatedCondition   GetCasePreAdmissionData_CaseRelatedCondition_RelatedCondition `json:"relatedCondition"`
	CreateBy           *string                                                       `json:"createdBy"`
	CreateDate         *time.Time                                                    `json:"createdDate"`
	UpdateBy           *string                                                       `json:"updatedBy"`
	UpdateDate         *time.Time                                                    `json:"updatedDate"`
	IsDeleted          *bool                                                         `json:"isDeleted"`
}

func NewGetCasePreAdmissionData_CaseRelatedCondition() *GetCasePreAdmissionData_CaseRelatedCondition {
	return &GetCasePreAdmissionData_CaseRelatedCondition{
		RelatedCondition: *NewGetCasePreAdmissionData_CaseRelatedCondition_RelatedCondition(),
		CreateBy:         nil,
		CreateDate:       nil,
		UpdateBy:         nil,
		UpdateDate:       nil,
		IsDeleted:        nil,
	}
}

type GetCasePreAdmissionData_CaseRelatedCondition_RelatedCondition struct {
	Name *string `json:"name"`
}

func NewGetCasePreAdmissionData_CaseRelatedCondition_RelatedCondition() *GetCasePreAdmissionData_CaseRelatedCondition_RelatedCondition {
	return &GetCasePreAdmissionData_CaseRelatedCondition_RelatedCondition{
		Name: nil,
	}
}
