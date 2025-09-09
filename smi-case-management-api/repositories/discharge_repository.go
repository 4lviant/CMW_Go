package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
)

type DischargeRepository interface {
	ReadDischargeFinalApproval(ctx context.Context, tx *sql.Tx, caseId int) (*responses.GetDischargeFinalApproval, error)
}

type DischargeRepositoryImpl struct {
}

func NewDischargeRepository() DischargeRepository {
	return &DischargeRepositoryImpl{}
}

func (repository *DischargeRepositoryImpl) ReadDischargeFinalApproval(ctx context.Context, tx *sql.Tx, caseId int) (*responses.GetDischargeFinalApproval, error) {
	log.Println("Discharge repository, ReadDischargeFinalApproval method")

	query := `
			SELECT 
				c.ID, 
				c.case_no AS claim_number,
				c.update_by AS staff_name,
				'' AS staff_email,
				CASE 
					WHEN cl.amount_covered IS NULL THEN 0 
					ELSE cl.amount_covered 
				END AS claim_paid,
				cl.provider_excess_paid, 
				cl.provider_invoice_no,
				s.id AS status,
				s.name AS status_name,
				CASE 
					WHEN s.id = 58 THEN 'Rejected'
					WHEN s.id = 59 THEN 'Approved'
					ELSE s.name
				END AS status_displayed,
				c.reason,
				c.discharge_date,
				c.remarks,
				'' AS state,
				cp.payer_id
			FROM 
				beneficiary b 
				INNER JOIN cases c ON c.beneficiary_id = b.id    
				LEFT JOIN claim cl ON cl.case_id = c.id  
				INNER JOIN status s ON s.id = c.case_status_id 
				INNER JOIN policy p ON p.id = b.policy_id 
				INNER JOIN corporate cp ON cp.id = p.corporate_id
			WHERE 
				c.id = ? --75244;
	`
	params := []interface{}{caseId}

	log.Printf("Query Final Diagnose: %s", helpers.BindParams(query, params))

	var response responses.GetDischargeFinalApproval
	err := tx.QueryRowContext(ctx, query, params...).Scan(
		&response.CaseId,
		&response.ClaimNumber,
		&response.StaffName,
		&response.StaffEmail,
		&response.ClaimPaid,
		&response.ProviderExcessPaid,
		&response.InvoiceNo,
		&response.Status.Id,
		&response.Status.Name,
		&response.Status.Displayed,
		&response.Reason,
		&response.DischargeDate,
		&response.Remarks,
		&response.State,
		&response.PayerId,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Println("No rows found")
			return nil, nil
		}
		log.Println("Error scanning row:", err)
		return nil, err
	}

	return &response, nil
}
