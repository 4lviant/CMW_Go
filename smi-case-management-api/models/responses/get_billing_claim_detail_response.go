package responses

type GetBillingClaimDetail struct {
	Cases    GetBillingClaimDetail_Cases    `json:"case"`
	Claims   []GetBillingClaimDetail_Claim  `json:"claims"`
	Provider GetBillingClaimDetail_Provider `json:"provider"`
}

func NewGetBillingClaimDetail() *GetBillingClaimDetail {
	return &GetBillingClaimDetail{
		Cases:    *NewGetBillingClaimDetail_Cases(),
		Claims:   []GetBillingClaimDetail_Claim{},
		Provider: *NewGetBillingClaimDetail_Provider(),
	}
}

type GetBillingClaimDetail_Cases struct {
	Id     int    `json:"id"`
	CaseId *int   `json:"caseId"`
	CaseNo string `json:"caseNo"`
}

func NewGetBillingClaimDetail_Cases() *GetBillingClaimDetail_Cases {
	return &GetBillingClaimDetail_Cases{
		CaseId: nil,
	}
}

type GetBillingClaimDetail_Claim struct {
	Id                 *int                           `json:"id"`
	ClaimNo            *string                        `json:"claimNo"`
	CaseId             int                            `json:"caseId"`
	ProviderInvoiceNo  *string                        `json:"providerInvoiceNo"`
	ProviderExcessPaid *int                           `json:"providerExcessPaid"`
	Details            []GetBillingClaimDetail_Detail `json:"details"`
}

func NewGetBillingClaimDetail_Claim() *GetBillingClaimDetail_Claim {
	return &GetBillingClaimDetail_Claim{
		Id:                 nil,
		ClaimNo:            nil,
		ProviderInvoiceNo:  nil,
		ProviderExcessPaid: nil,
		Details:            []GetBillingClaimDetail_Detail{},
	}
}

type GetBillingClaimDetail_Detail struct {
	ClaimDetail GetBillingClaimDetail_ClaimDetail `json:"claimDetail"`
	Benefit     GetBillingClaimDetail_Benefit     `json:"benefit"`
}

func NewGetBillingClaimDetail_Detail() *GetBillingClaimDetail_Detail {
	return &GetBillingClaimDetail_Detail{}
}

type GetBillingClaimDetail_ClaimDetail struct {
	Id             int     `json:"id"`
	AmountIncurred float64 `json:"amountIncurred"`
	AmountCovered  float64 `json:"amountCovered"`
	AmountExcess   float64 `json:"amountExcess"`
	Remarks        *string `json:"remarks"`
	Qty            int     `json:"qty"`
}

func NewGetBillingClaimDetail_ClaimDetail() *GetBillingClaimDetail_ClaimDetail {
	return &GetBillingClaimDetail_ClaimDetail{}
}

type GetBillingClaimDetail_Benefit struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func NewGetBillingClaimDetail_Benefit() *GetBillingClaimDetail_Benefit {
	return &GetBillingClaimDetail_Benefit{}
}

type GetBillingClaimDetail_Provider struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func NewGetBillingClaimDetail_Provider() *GetBillingClaimDetail_Provider {
	return &GetBillingClaimDetail_Provider{}
}
