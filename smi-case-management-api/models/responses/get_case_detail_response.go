package responses

type GetCaseDetail struct {
	Case              GetCaseDetail_Case              `json:"case"`
	MedicalService    GetCaseDetail_MedicalService    `json:"medicalService"`
	SubMedicalService GetCaseDetail_SubMedicalService `json:"subMedicalService"`
	PlanMaster        GetCaseDetail_PlanMaster        `json:"planMaster"`
	Provider          GetCaseDetail_Provider          `json:"provider"`
	Beneficiary       GetCaseDetail_Beneficiary       `json:"beneficiary"`
	IndPolicy         GetCaseDetail_IndPolicy         `json:"individualPolicy"`
	Policy            GetCaseDetail_Policy            `json:"policy"`
	Corporate         GetCaseDetail_Corporate         `json:"corporate"`
	Payer             GetCaseDetail_Payer             `json:"payer"`
}

func NewGetCaseDetail() *GetCaseDetail {
	return &GetCaseDetail{
		Case:              *NewGetCaseDetail_Case(),
		MedicalService:    *NewGetCaseDetail_MedicalService(),
		SubMedicalService: *NewGetCaseDetail_SubMedicalService(),
		PlanMaster:        *NewGetCaseDetail_PlanMaster(),
		Provider:          *NewGetCaseDetail_Provider(),
		Beneficiary:       *NewGetCaseDetail_Beneficiary(),
		IndPolicy:         *NewGetCaseDetail_IndPolicy(),
		Policy:            *NewGetCaseDetail_Policy(),
		Corporate:         *NewGetCaseDetail_Corporate(),
		Payer:             *NewGetCaseDetail_Payer(),
	}
}

type GetCaseDetail_Case struct {
	Id            int    `json:"casesId"`
	CaseNo        string `json:"caseNo"`
	AdmissionDate string `json:"admissionDate"`
}

func NewGetCaseDetail_Case() *GetCaseDetail_Case {
	return &GetCaseDetail_Case{}
}

type GetCaseDetail_MedicalService struct {
	Id   int    `json:"medicalServiceId"`
	Name string `json:"medicalServiceName"`
}

func NewGetCaseDetail_MedicalService() *GetCaseDetail_MedicalService {
	return &GetCaseDetail_MedicalService{}
}

type GetCaseDetail_SubMedicalService struct {
	Id   int    `json:"subMedicalId"`
	Name string `json:"subMedicalService"`
}

func NewGetCaseDetail_SubMedicalService() *GetCaseDetail_SubMedicalService {
	return &GetCaseDetail_SubMedicalService{}
}

type GetCaseDetail_PlanMaster struct {
	Id   *int    `json:"planId"`
	Name *string `json:"plan"`
	Code *string `json:"codePlan"`
}

func NewGetCaseDetail_PlanMaster() *GetCaseDetail_PlanMaster {
	return &GetCaseDetail_PlanMaster{
		Id:   nil,
		Name: nil,
		Code: nil,
	}
}

type GetCaseDetail_Provider struct {
	Id   int     `json:"providerId"`
	Name *string `json:"providerName"`
}

func NewGetCaseDetail_Provider() *GetCaseDetail_Provider {
	return &GetCaseDetail_Provider{
		Name: nil,
	}
}

type GetCaseDetail_Beneficiary struct {
	Id               int     `json:"beneficiaryId"`
	MemberName       string  `json:"memberName"`
	ClientCardNo     *string `json:"cardNo"`
	EmployeeMemberId *string `json:"memberId"`
}

func NewGetCaseDetail_Beneficiary() *GetCaseDetail_Beneficiary {
	return &GetCaseDetail_Beneficiary{
		ClientCardNo:     nil,
		EmployeeMemberId: nil,
	}
}

type GetCaseDetail_IndPolicy struct {
	Id       *int    `json:"indpolId"`
	PolicyNo *string `json:"indPolicyNo"`
}

func NewGetCaseDetail_IndPolicy() *GetCaseDetail_IndPolicy {
	return &GetCaseDetail_IndPolicy{
		Id:       nil,
		PolicyNo: nil,
	}
}

type GetCaseDetail_Policy struct {
	Id           int     `json:"idPolicy"`
	PolicyNo     string  `json:"policyNo"`
	PolicyHolder *string `json:"policyHolder"`
}

func NewGetCaseDetail_Policy() *GetCaseDetail_Policy {
	return &GetCaseDetail_Policy{
		PolicyHolder: nil,
	}
}

type GetCaseDetail_Corporate struct {
	Id            int     `json:"corporateId"`
	CorporateName *string `json:"corporateName"`
}

func NewGetCaseDetail_Corporate() *GetCaseDetail_Corporate {
	return &GetCaseDetail_Corporate{
		CorporateName: nil,
	}
}

type GetCaseDetail_Payer struct {
	Id        int     `json:"payerId"`
	PayerName *string `json:"payerName"`
}

func NewGetCaseDetail_Payer() *GetCaseDetail_Payer {
	return &GetCaseDetail_Payer{
		PayerName: nil,
	}
}
