package responses

type PostSearchCase struct {
	Id                int                              `json:"id"`
	CaseNo            *string                          `json:"caseNo"`
	DoctorName        *string                          `json:"doctorName"`
	RegistrationDate  *string                          `json:"registrationDate"`
	AdmissionDate     *string                          `json:"admissionDate"`
	DischargeDate     *string                          `json:"dischargeDate"`
	CreateBy          *string                          `json:"createBy"`
	CreateDate        *string                          `json:"createDate"`
	UpdateBy          *string                          `json:"updateBy"`
	UpdateDate        *string                          `json:"updateDate"`
	IsDeleted         *bool                            `json:"isDeleted"`
	Beneficiary       PostSearchCase_Beneficiary       `json:"beneficiary"`
	Payer             PostSearchCase_Payer             `json:"payer"`
	Corporate         PostSearchCase_Corporate         `json:"corporate"`
	Provider          PostSearchCase_Provider          `json:"provider"`
	MedicalService    PostSearchCase_MedicalService    `json:"medicalService"`
	SubMedicalService PostSearchCase_SubMedicalService `json:"subMedicalService"`
	ClaimType         PostSearchCase_ClaimType         `json:"claimType"`
	Status            PostSearchCase_Status            `json:"status"`
}

type PostSearchCase_Beneficiary struct {
	Id                  int     `json:"id"`
	PolicyId            int     `json:"policyID"`
	MemberId            int     `json:"memberID"`
	MemberName          string  `json:"memberName"`
	ClientMemberId      string  `json:"clientMemberID"`
	ClientCardNo        string  `json:"cardNumber"`
	JoinDate            *string `json:"joinDate"`
	EffectiveDate       *string `json:"effectiveDate"`
	ExpiredDate         *string `json:"expiredDate"`
	BeneficiaryStatusId int     `json:"beneficiaryStatusId"`
}

type PostSearchCase_Payer struct {
	Id        int     `json:"id"`
	PayerCode string  `json:"payerCode"`
	PayerName *string `json:"payerName"`
}

type PostSearchCase_Corporate struct {
	Id            int     `json:"id"`
	CorporateCode string  `json:"corporateCode"`
	CorporateName *string `json:"corporateName"`
}

type PostSearchCase_Provider struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
	Code *string `json:"code"`
}

type PostSearchCase_MedicalService struct {
	Id   int     `json:"id"`
	Name string  `json:"name"`
	Code *string `json:"code"`
}

type PostSearchCase_SubMedicalService struct {
	Id   int     `json:"id"`
	Name string  `json:"name"`
	Code *string `json:"code"`
}

type PostSearchCase_ClaimType struct {
	Id   int     `json:"id"`
	Name *string `json:"name"`
}

type PostSearchCase_Status struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func NewPostSearchCase() *PostSearchCase {
	return &PostSearchCase{
		CaseNo:           nil,
		DoctorName:       nil,
		RegistrationDate: nil,
		AdmissionDate:    nil,
		DischargeDate:    nil,
		CreateBy:         nil,
		CreateDate:       nil,
		UpdateBy:         nil,
		UpdateDate:       nil,
		IsDeleted:        nil,
		Beneficiary: PostSearchCase_Beneficiary{
			JoinDate:      nil,
			EffectiveDate: nil,
			ExpiredDate:   nil,
		},
		Payer: PostSearchCase_Payer{
			PayerName: nil,
		},
		Corporate: PostSearchCase_Corporate{
			CorporateName: nil,
		},
		Provider: PostSearchCase_Provider{
			Name: nil,
			Code: nil,
		},
		MedicalService: PostSearchCase_MedicalService{
			Code: nil,
		},
		SubMedicalService: PostSearchCase_SubMedicalService{
			Code: nil,
		},
		ClaimType: PostSearchCase_ClaimType{
			Name: nil,
		},
	}
}
