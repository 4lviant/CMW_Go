package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models"
)

type MedicalServiceRepository interface {
	ReadMedicalServicesWithPlanByBeneficiaryId(ctx context.Context, tx *sql.Tx, requestDto models.DTO) ([]models.DTO, error)
}

type MedicalServiceRepositoryImpl struct {
}

func NewMedicalServiceRepository() MedicalServiceRepository {
	return &MedicalServiceRepositoryImpl{}
}

func (repository *MedicalServiceRepositoryImpl) ReadMedicalServicesWithPlanByBeneficiaryId(ctx context.Context, tx *sql.Tx, requestDto models.DTO) ([]models.DTO, error) {

	query := `
						SELECT 
							DISTINCT ms.id AS ID, 
							ms.name AS Name, 
							ms.code AS Code, 
							pm.id AS PlanID, 
							pm.code AS PlanCode 
						FROM 
							beneficiary b 
							JOIN beneficiary_plan bp on b.id = bp.beneficiary_id 
							JOIN plan_master pm on bp.plan_id = pm.Id 
							and b.policy_id = pm.policy_id 
							JOIN medical_service ms on pm.medical_service_id = ms.Id 
						where 
							b.id = ?
	`

	params := []interface{}{
		requestDto.Beneficiary.Id,
	}

	rows, err := tx.QueryContext(ctx, query, params...)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	response := make([]models.DTO, 0)

	for rows.Next() {
		dto := *models.NewDTO()

		err := rows.Scan(
			&dto.MedicalService.Id,
			&dto.MedicalService.Name,
			&dto.MedicalService.Code,
			&dto.PlanMaster.Id,
			&dto.PlanMaster.Code,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		response = append(response, dto)
	}

	return response, nil
}
