package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/entities"
)

type ProviderRepository interface {
	ReadProviderList(ctx context.Context, db *sql.DB, beneficiaryId *int) (*[]entities.Provider, error)
}

type ProviderRepositoryImpl struct {
}

func NewProviderRepository() ProviderRepository {
	return &ProviderRepositoryImpl{}
}

func (repository *ProviderRepositoryImpl) ReadProviderList(ctx context.Context, db *sql.DB, beneficiaryId *int) (*[]entities.Provider, error) {
	log.Println("Provider repository, ReadProviderList method")

	query := `
	SELECT 
		pvd.id AS ID, 
		pvd.name AS Name
	FROM provider pvd 
		JOIN provider_type pt ON pt.id = pvd.provider_type_id 
		JOIN province pvc ON pvc.id = pvd.province_id 
		JOIN regency r ON r.id = pvd.regency_id 
		JOIN status s ON s.id = pvd.provider_status_id
		LEFT JOIN mapping_provider_profile_to_provider mpp ON mpp.provider_id=pvd.id
		LEFT JOIN provider_profile_master ppm on ppm.id=mpp.provider_profile_id and ppm.is_deleted=0
		LEFT JOIN mapping_provider_profile_to_corporate mpc ON mpc.provider_profile_id=ppm.id
		LEFT JOIN corporate c on c.Id=mpc.corporate_id
		LEFT JOIN payer py on py.Id=c.payer_id
		LEFT JOIN policy p on p.corporate_id=c.Id
		LEFT Join beneficiary bf on bf.policy_id=p.Id
	WHERE 
		(pvd.isDeleted = 0)
	`
	//menyesuaikan query dengan parameter yang diberikan. Karena error jika query sama ketika parameter ada nilainya
	var params []interface{}

	if beneficiaryId != nil {
		query += "AND (bf.id = ?)"
		params = append(params, *beneficiaryId)
	}

	query += `
	GROUP BY 
		pvd.id, 
		pvd.name,
		pvd.telephone,
		pvd.code, 
		pvd.address,
		pvd.bank_acc_name,
		pvc.id, 
		pvc.province_name,
		r.id,
		r.regency_name,
		pt.id,
		pt.name,
		s.id,
		s.name,
		pvd.create_by,
		pvd.create_date,
		pvd.update_by,
		pvd.update_date
		`

	log.Println("Query with params filled:", helpers.BindParams(query, params))

	rows, err := db.QueryContext(ctx, query, params...)
	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}
	defer rows.Close()

	providers := make([]entities.Provider, 0)
	for rows.Next() {
		provider := entities.Provider{}
		err := rows.Scan(
			&provider.Id,
			&provider.Name,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		providers = append(providers, provider)
	}

	if err := rows.Err(); err != nil {
		log.Println("Error during rows iteration:", err)
		return nil, err
	}

	return &providers, nil
}
