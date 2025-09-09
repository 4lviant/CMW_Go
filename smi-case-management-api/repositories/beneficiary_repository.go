package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models"
)

type BeneficiaryRepository interface {
	ReadMemberInformation(ctx context.Context, db *sql.DB, dto models.DTO, beneficiaryId int) (*[]models.DTO, error)
}

type BeneficiaryRepositoryImpl struct {
}

func NewBeneficiaryRepository() BeneficiaryRepository {
	return &BeneficiaryRepositoryImpl{}
}

func (repository *BeneficiaryRepositoryImpl) ReadMemberInformation(ctx context.Context, db *sql.DB, dto models.DTO, beneficiaryId int) (*[]models.DTO, error) {
	log.Println("Beneficiary repository, ReadMemberInformation method")

	query := `
			SELECT DISTINCT
				b.id,
				b.member_name 'patientName',
				b.birthdate 'birthDate',
				b.client_card_no 'cardNumber',
				b.client_member_id 'memberId',
				b.join_date 'joinDate',
				b.experied_date 'expiredDate',
				bp.id 'beneficiaryPlanId', -- Update Query 06 02 2025
				ipol.id,
				ipol.policy_no 'indPolicyNo',
				pol.Id, 
				pol.policy_no,
				corp.Id 'corporateId',
				corp.corporate_name 'corporateName',
				pay.Id 'payerId',
				pay.payer_name 'payerName'
			FROM 
				beneficiary b
				inner join beneficiary_plan bp on bp.beneficiary_id=b.id
				LEFT JOIN ind_policy ipol ON ipol.beneficiary_plan_id=bp.id
				INNER JOIN policy pol ON b.policy_id = pol.Id  
				INNER JOIN corporate corp ON pol.corporate_id = corp.Id
				INNER JOIN payer pay ON corp.payer_id = pay.Id
			WHERE 
				b.id = ? --ini ambil dari param id ketika redirect dari register
			`

	log.Printf("Query: %s\n", query)
	log.Printf("Params: %+v\n", beneficiaryId)

	rows, err := db.QueryContext(ctx, query, beneficiaryId)
	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}
	defer rows.Close()

	var result []models.DTO

	for rows.Next() {
		memberInformation := models.NewDTO()

		err := rows.Scan(
			&memberInformation.Beneficiary.Id,
			&memberInformation.Beneficiary.MemberName,
			&memberInformation.Beneficiary.Birthdate,
			&memberInformation.Beneficiary.ClientCardNo,
			&memberInformation.Beneficiary.ClientMemberId,
			&memberInformation.Beneficiary.JoinDate,
			&memberInformation.Beneficiary.ExpiredDate,
			&memberInformation.BeneficiaryPlan.Id,
			&memberInformation.IndPolicy.Id,
			&memberInformation.IndPolicy.PolicyNo,
			&memberInformation.Policy.Id,
			&memberInformation.Policy.PolicyNo,
			&memberInformation.Corporate.Id,
			&memberInformation.Corporate.CorporateName,
			&memberInformation.Payer.Id,
			&memberInformation.Payer.PayerName,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		result = append(result, *memberInformation)
	}

	if err := rows.Err(); err != nil {
		log.Println("Error during rows iteration:", err)
		return nil, err
	}

	return &result, nil
}
