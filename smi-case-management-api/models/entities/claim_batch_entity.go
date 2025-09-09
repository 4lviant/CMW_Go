package entities

import (
	"time"
)

type ClaimBatch struct {
	Id                 int        `json:"id"`
	DocumentReceiveId  int        `json:"document_receive_id"`
	ProviderId         *int       `json:"provider_id"`
	BatchNo            string     `json:"batch_no"`
	BatchDate          *time.Time `json:"batch_date"`
	InvoiceNumber      *string    `json:"invoice_number"`
	InvoiceDate        *time.Time `json:"invoice_date"`
	TotalInvoiceAmount *float64   `json:"total_invoice_amount"`
	TotalInvoicePaid   *float64   `json:"total_invoice_paid"`
	StampCost          *float64   `json:"stamp_cost"`
	CallerNo           *string    `json:"caller_no"`
	Version            *int       `json:"version"`
	CreateBy           *string    `json:"create_by"`
	CreateDate         *time.Time `json:"create_date"`
	UpdateBy           *string    `json:"update_by"`
	UpdateDate         *time.Time `json:"update_date"`
	IsDeleted          bool       `json:"is_deleted"`
}

func NewClaimBatch() *ClaimBatch {
	return &ClaimBatch{
		ProviderId:         nil,
		BatchDate:          nil,
		InvoiceNumber:      nil,
		InvoiceDate:        nil,
		TotalInvoiceAmount: nil,
		TotalInvoicePaid:   nil,
		StampCost:          nil,
		CallerNo:           nil,
		Version:            nil,
		CreateBy:           nil,
		CreateDate:         nil,
		UpdateBy:           nil,
		UpdateDate:         nil,
	}
}
