package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models"
	"smi-case-management-api/models/entities"
)

type ClaimRepository interface {
	ReadClaimTypeList(ctx context.Context, db *sql.DB) (*[]entities.ClaimType, error)
	ReadBillingClaimDetailByCaseId(ctx context.Context, db *sql.DB, requestDTO models.DTO) ([]*models.DTO, error)
}

type ClaimRepositoryImpl struct {
}

func NewClaimRepository() ClaimRepository {
	return &ClaimRepositoryImpl{}
}

func (repository *ClaimRepositoryImpl) ReadClaimTypeList(ctx context.Context, db *sql.DB) (*[]entities.ClaimType, error) {
	log.Println("Claim repository, ReadClaimTypeList method")

	query :=
		`
		SELECT 
			id, 
			name 
		FROM 
			claim_type
	`

	log.Printf("Query: %s\n", query)

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}
	defer rows.Close()

	result := make([]entities.ClaimType, 0)

	for rows.Next() {
		claimType := entities.NewClaimType()

		err := rows.Scan(
			&claimType.Id,
			&claimType.Name,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		result = append(result, *claimType)
	}

	if err := rows.Err(); err != nil {
		log.Println("Error during rows iteration:", err)
		return nil, err
	}

	return &result, nil
}

func (repository *ClaimRepositoryImpl) ReadBillingClaimDetailByCaseId(ctx context.Context, db *sql.DB, requestDTO models.DTO) ([]*models.DTO, error) {
	log.Println("Claim repository, read billing claim detail by case id: ", requestDTO.Case.Id)

	var responsesDTO []*models.DTO

	query := `
	SELECT 
			ca.ID as ID 
			,ca.Case_Id as CaseID
			,ca.case_no CaseNo
			,c.ID as ID
			,c.claim_no as ClaimNo 
			,c.Case_Id as CaseID
			,c.provider_invoice_no ProviderInvoiceNo
			,c.provider_excess_paid ProviderExcessPaid  
			,cd.ID   as ID	
			,cd.amount_incurred AmountIncurred
			,cd.amount_covered AmountCovered
			,cd.amount_excess AmountExcess
			,cd.Remarks 
			,(select count(qty) Qty from  claim_detail_item where claim_detail_id = cd.id) Qty
			,bi.ID   as ID                                                                                                                                                                                                                                                                                                     
			,bi.name Name  
			,p.ID  as ID
			,p.name  Name   											    
		FROM cases ca inner join 
		claim c on ca.id=c.case_id inner join 
		claim_detail cd on cd.claim_id = c.id  inner join                                          
		benefit  bi on bi.id= cd.benefit_id  and  bi.plan_id=ca.plan_id  inner join 
		provider p on p.id = ca.provider_id --order by ca.id desc 
		where ca.id=  ? -- 70657
	`
	log.Printf("Query: %s\n", query)

	rows, err := db.Query(query, requestDTO.Case.Id)
	if err != nil {
		log.Println("Error executing query: ", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		responseDTO := models.NewDTO()
		err := rows.Scan(
			&responseDTO.Case.Id,
			&responseDTO.Case.CaseId,
			&responseDTO.Case.CaseNo,

			&responseDTO.Claim.Id,
			&responseDTO.Claim.ClaimNo,
			&responseDTO.Claim.CaseId,
			&responseDTO.Claim.ProviderInvoiceNo,
			&responseDTO.Claim.ProviderExcessPaid,

			&responseDTO.ClaimDetail.Id,
			&responseDTO.ClaimDetail.AmountIncurred,
			&responseDTO.ClaimDetail.AmountCovered,
			&responseDTO.ClaimDetail.AmountExcess,
			&responseDTO.ClaimDetail.Remarks,
			&responseDTO.ClaimDetail.Qty,

			&responseDTO.Benefit.Id,
			&responseDTO.Benefit.Name,

			&responseDTO.Provider.Id,
			&responseDTO.Provider.Name,
		)
		if err != nil {
			log.Println("Error scanning row: ", err)
			return nil, err
		}
		responsesDTO = append(responsesDTO, responseDTO)
	}

	if err = rows.Err(); err != nil {
		log.Println("Error iterating rows: ", err)
		return nil, err
	}

	log.Printf("Read billing claim detail by case id: %+v\n", responsesDTO)

	return responsesDTO, nil
}
