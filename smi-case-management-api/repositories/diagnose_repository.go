package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/models/requests"
)

type DiagnoseRepository interface {
	UpdateFinalDiagnose(ctx context.Context, tx *sql.Tx, caseId int, request requests.PatchFinalDiagnose) error
	ReadFinalDiagnoseByCaseId(ctx context.Context, tx *sql.Tx, caseId int) (*entities.Case, error)
	ReadInitialAndFinalDiagnoseByCaseId(ctx context.Context, tx *sql.Tx, caseId int) (*entities.Case, error)
}

type DiagnoseRepositoryImpl struct {
}

func NewDiagnoseRepository() DiagnoseRepository {
	return &DiagnoseRepositoryImpl{}
}

func (repository *DiagnoseRepositoryImpl) UpdateFinalDiagnose(ctx context.Context, tx *sql.Tx, caseId int, request requests.PatchFinalDiagnose) error {
	log.Println("Diagnose repository, UpdateFinalDiagnose method")

	query := `
		UPDATE cases
		SET final_diagnose_icd_1_id = ?,
			final_diagnose_icd_2_id = ?,
			final_diagnose_icd_3_id = ?,
			final_diagnose_icd_4_id = ?,
			final_diagnose_icd_5_id = ?,
			final_diagnose_cause = ?,
			update_by = ?,
			update_date = ?
		WHERE id = ?
	`

	params := []interface{}{
		request.FinalDiagnose1,
		request.FinalDiagnose2,
		request.FinalDiagnose3,
		request.FinalDiagnose4,
		request.FinalDiagnose5,
		request.FinalDiagnoseCause,
		request.UpdateBy,
		request.UpdateDate,
		caseId,
	}

	log.Printf("Query Final Diagnose: %s", helpers.BindParams(query, params))

	_, err := tx.ExecContext(ctx, query, params...)
	if err != nil {
		log.Println("Error executing update query:", err)
		return err
	}

	return nil
}

func (repository *DiagnoseRepositoryImpl) ReadFinalDiagnoseByCaseId(ctx context.Context, tx *sql.Tx, caseId int) (*entities.Case, error) {
	log.Println("Diagnose repository, ReadFinalDiagnoseByCaseId method")

	query := `
		SELECT id,
			   final_diagnose_icd_1_id,
			   final_diagnose_icd_2_id,
			   final_diagnose_icd_3_id,
			   final_diagnose_icd_4_id,
			   final_diagnose_icd_5_id,
			   final_diagnose_cause,
			   update_by,
			   update_date
		FROM cases
		WHERE id = ?
	`

	params := []interface{}{caseId}
	log.Printf("Query with params filled: %s\n", helpers.BindParams(query, params))

	// Gunakan QueryRowContext karena hanya ambil 1 baris
	row := tx.QueryRowContext(ctx, query, params...)

	var caseEntity entities.Case
	err := row.Scan(
		&caseEntity.Id,
		&caseEntity.FinalDiagnoseIcd1Id,
		&caseEntity.FinalDiagnoseIcd2Id,
		&caseEntity.FinalDiagnoseIcd3Id,
		&caseEntity.FinalDiagnoseIcd4Id,
		&caseEntity.FinalDiagnoseIcd5Id,
		&caseEntity.FinalDiagnoseCause,
		&caseEntity.UpdateBy,
		&caseEntity.UpdateDate,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Println("No rows found")
			return nil, nil
		}
		log.Println("Error scanning row:", err)
		return nil, err
	}

	return &caseEntity, nil
}

func (repository *DiagnoseRepositoryImpl) ReadInitialAndFinalDiagnoseByCaseId(ctx context.Context, tx *sql.Tx, caseId int) (*entities.Case, error) {
	log.Println("Diagnose repository, ReadInitialFinalDiagnoseByCaseId method")

	query := `
		SELECT 
			c.id AS caseID, 
			c.initial_diagnose_icd_id AS preDiagnose1, 
			icd1.icd_code AS preDiagnose1Code, 
			icd1.icd_description AS preDiagnose1Description, 
			c.initial_diagnose_icd_2_id AS preDiagnose2, 
			icd2.icd_code AS preDiagnose2Code, 
			icd2.icd_description AS preDiagnose2Description, 
			c.initial_diagnose_icd_3_id AS preDiagnose3, 
			icd3.icd_code AS preDiagnose3Code, 
			icd3.icd_description AS preDiagnose3Description, 
			c.initial_diagnose_icd_4_id AS preDiagnose4, 
			icd4.icd_code AS preDiagnose4Code, 
			icd4.icd_description AS preDiagnose4Description, 
			c.initial_diagnose_icd_5_id AS preDiagnose5, 
			icd5.icd_code AS preDiagnose5Code, 
			icd5.icd_description AS preDiagnose5Description, 
			c.initial_diagnose_cause AS preDiagnoseCause, 
			c.initial_diagnose_date AS preDiagnoseDate, 
			c.final_diagnose_icd_1_id AS finalDiagnose1, 
			icd6.icd_code AS finalDiagnose1Code, 
			icd6.icd_description AS finalDiagnose1Description, 
			c.final_diagnose_icd_2_id AS finalDiagnose2, 
			icd7.icd_code AS finalDiagnose2Code, 
			icd7.icd_description AS finalDiagnose2Description, 
			c.final_diagnose_icd_3_id AS finalDiagnose3, 
			icd8.icd_code AS finalDiagnose3Code, 
			icd8.icd_description AS finalDiagnose3Description, 
			c.final_diagnose_icd_4_id AS finalDiagnose4, 
			icd9.icd_code AS finalDiagnose4Code, 
			icd9.icd_description AS finalDiagnose4Description, 
			c.final_diagnose_icd_5_id AS finalDiagnose5, 
			icd10.icd_code AS finalDiagnose5Code, 
			icd10.icd_description AS finalDiagnose5Description, 
			c.final_diagnose_cause AS finalDiagnoseCause 
		FROM 
			cases c 
			LEFT JOIN icd icd1 ON icd1.id = c.initial_diagnose_icd_id 
			LEFT JOIN icd icd2 ON icd2.id = c.initial_diagnose_icd_2_id 
			LEFT JOIN icd icd3 ON icd3.id = c.initial_diagnose_icd_3_id 
			LEFT JOIN icd icd4 ON icd4.id = c.initial_diagnose_icd_4_id 
			LEFT JOIN icd icd5 ON icd5.id = c.initial_diagnose_icd_5_id 
			LEFT JOIN icd icd6 ON icd6.id = c.final_diagnose_icd_1_id 
			LEFT JOIN icd icd7 ON icd7.id = c.final_diagnose_icd_2_id 
			LEFT JOIN icd icd8 ON icd8.id = c.final_diagnose_icd_3_id 
			LEFT JOIN icd icd9 ON icd9.id = c.final_diagnose_icd_4_id 
			LEFT JOIN icd icd10 ON icd10.id = c.final_diagnose_icd_5_id 
		WHERE 
			c.id = ?
	`

	params := []interface{}{
		caseId,
	}

	log.Printf("Query with params filled: %s\n", helpers.BindParams(query, params))

	row := tx.QueryRowContext(ctx, query, params...)

	var caseEntity entities.Case
	err := row.Scan(
		&caseEntity.Id,
		&caseEntity.InitialDiagnoseIcdId,
		&caseEntity.InitialDiagnoseIcdCode,
		&caseEntity.InitialDiagnoseIcdDesc,
		&caseEntity.InitialDiagnoseIcd2Id,
		&caseEntity.InitialDiagnoseIcd2Code,
		&caseEntity.InitialDiagnoseIcd2Desc,
		&caseEntity.InitialDiagnoseIcd3Id,
		&caseEntity.InitialDiagnoseIcd3Code,
		&caseEntity.InitialDiagnoseIcd3Desc,
		&caseEntity.InitialDiagnoseIcd4Id,
		&caseEntity.InitialDiagnoseIcd4Code,
		&caseEntity.InitialDiagnoseIcd4Desc,
		&caseEntity.InitialDiagnoseIcd5Id,
		&caseEntity.InitialDiagnoseIcd5Code,
		&caseEntity.InitialDiagnoseIcd5Desc,
		&caseEntity.InitialDiagnoseCause,
		&caseEntity.InitialDiagnoseDate,
		&caseEntity.FinalDiagnoseIcd1Id,
		&caseEntity.FinalDiagnoseIcd1Code,
		&caseEntity.FinalDiagnoseIcd1Desc,
		&caseEntity.FinalDiagnoseIcd2Id,
		&caseEntity.FinalDiagnoseIcd2Code,
		&caseEntity.FinalDiagnoseIcd2Desc,
		&caseEntity.FinalDiagnoseIcd3Id,
		&caseEntity.FinalDiagnoseIcd3Code,
		&caseEntity.FinalDiagnoseIcd3Desc,
		&caseEntity.FinalDiagnoseIcd4Id,
		&caseEntity.FinalDiagnoseIcd4Code,
		&caseEntity.FinalDiagnoseIcd4Desc,
		&caseEntity.FinalDiagnoseIcd5Id,
		&caseEntity.FinalDiagnoseIcd5Code,
		&caseEntity.FinalDiagnoseIcd5Desc,
		&caseEntity.FinalDiagnoseCause,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			log.Println("No rows found")
			return nil, nil
		}
		log.Println("Error scanning row:", err)
		return nil, err
	}

	return &caseEntity, nil
}
