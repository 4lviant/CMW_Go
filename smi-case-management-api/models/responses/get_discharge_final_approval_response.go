package responses

type GetDischargeFinalApproval struct {
	CaseId             int                              `json:"caseId"`
	ClaimNumber        string                           `json:"claimNumber"`
	StaffName          *string                          `json:"staffName"`
	StaffEmail         *string                          `json:"staffEmail"`
	InvoiceNo          *string                          `json:"invoiceNo"`
	ClaimPaid          *float64                         `json:"claimPaid"`
	ProviderExcessPaid *float64                         `json:"providerExcessPaid"`
	Status             GetDischargeFinalApproval_Status `json:"status"`
	Reason             *string                          `json:"reason"`
	DischargeDate      *string                          `json:"dischargeDate"`
	Remarks            *string                          `json:"remarks"`
	State              *string                          `json:"state"`
	PayerId            *int                             `json:"payerId"`
}

func NewGetDischargeFinalApproval() *GetDischargeFinalApproval {
	return &GetDischargeFinalApproval{
		StaffName:          nil,
		StaffEmail:         nil,
		ClaimPaid:          nil,
		ProviderExcessPaid: nil,
		InvoiceNo:          nil,
		Reason:             nil,
		Remarks:            nil,
		DischargeDate:      nil,
		State:              nil,
		PayerId:            nil,
	}
}

type GetDischargeFinalApproval_Status struct {
	Id        int    `json:"id"`
	Name      string `json:"name"`
	Displayed string `json:"displayed"`
}
