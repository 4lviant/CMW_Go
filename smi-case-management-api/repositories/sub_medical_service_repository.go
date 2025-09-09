package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models"
	"smi-case-management-api/models/entities"
)

type SubMedicalServiceRepository interface {
	ReadSubMedicalServicesByMedicalServiceId(ctx context.Context, tx *sql.Tx, requestDto models.DTO) ([]entities.SubMedicalService, error)
}

type SubMedicalServiceRepositoryImpl struct {
}

func NewSubMedicalServiceRepository() SubMedicalServiceRepository {
	return &SubMedicalServiceRepositoryImpl{}
}

func (repository *SubMedicalServiceRepositoryImpl) ReadSubMedicalServicesByMedicalServiceId(ctx context.Context, tx *sql.Tx, requestDto models.DTO) ([]entities.SubMedicalService, error) {

	query := `
						SELECT 
							DISTINCT sub.id AS ID, 
							sub.name AS Name 
						FROM 
							plan_master pm 
							INNER JOIN medical_service ms ON ms.id = pm.medical_service_id 
							INNER JOIN benefit ben ON pm.Id = ben.plan_id 
							INNER JOIN mapping_sub_medical_service_to_benefit mapp ON ben.id = mapp.benefit_id 
							INNER JOIN sub_medical_service sub ON mapp.sub_medical_service_id = sub.id 
						WHERE 
							ms.id = ?
	`

	params := []interface{}{
		requestDto.MedicalService.Id,
	}

	rows, err := tx.QueryContext(ctx, query, params...)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	response := make([]entities.SubMedicalService, 0)

	for rows.Next() {
		subMedicalService := *entities.NewSubMedicalService()

		err := rows.Scan(
			&subMedicalService.Id,
			&subMedicalService.Name,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		response = append(response, subMedicalService)
	}

	return response, nil
}
