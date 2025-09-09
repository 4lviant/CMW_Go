package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/entities"
)

type StatusRepository interface {
	GetStatusApproval(ctx context.Context, tx *sql.Tx, caseId int) ([]entities.Status, error)
	GetStatusApprovalPreAdmission(ctx context.Context, tx *sql.Tx) ([]entities.Status, error)
	GetStatusMonitoring(ctx context.Context, tx *sql.Tx, Id int) ([]entities.Status, error)
}

type StatusRepositoryImpl struct {
}

func NewStatusRepository() StatusRepository {
	return &StatusRepositoryImpl{}
}

func (repository *StatusRepositoryImpl) GetStatusApproval(ctx context.Context, tx *sql.Tx, caseId int) ([]entities.Status, error) {
	log.Println("Status repository, GetStatusApproval method")

	query :=
		`
		WITH latest_status AS (
			SELECT 
				TOP 1 case_status_id 
			FROM 
				case_history 
			WHERE 
				case_id = ? 
			ORDER BY 
				create_date DESC
		) 
		SELECT 
			Id, 
			name, 
			code, 
			group_name 
		FROM 
			status 
		WHERE 
			(
				(
					SELECT 
						case_status_id 
					FROM 
						latest_status
				) = 157 
				AND Id IN (157, 5, 6)
			) 
			OR (
				(
					SELECT 
						case_status_id 
					FROM 
						latest_status
				) = 5 
				AND Id IN (5, 26)
			) 
		`

	log.Printf("Query: %s\n", query)

	params := []interface{}{
		caseId,
	}

	log.Println(helpers.BindParams(query, params))

	rows, err := tx.QueryContext(ctx, query, params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]entities.Status, 0)

	for rows.Next() {
		status := entities.NewStatus()

		err := rows.Scan(
			&status.Id,
			&status.Name,
			&status.Code,
			&status.GroupName,
		)

		if err != nil {
			return nil, err
		}

		result = append(result, *status)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (repository *StatusRepositoryImpl) GetStatusApprovalPreAdmission(ctx context.Context, tx *sql.Tx) ([]entities.Status, error) {
	log.Println("Status repository, GetStatusApprovalPreAdmission method")

	query :=
		`
		SELECT [Id], 
				[name], 
				[code], 
				[group_name] 
		FROM status 
		WHERE name LIKE '%Pre Admission%'
			OR [Id] IN (146)
			ORDER BY
			CASE [Id]
				WHEN 19 THEN 1  -- Pre Admission / Pre Auth
				WHEN 20 THEN 2  -- Pre Admission Approved
				WHEN 158 THEN 3 -- Pre Admission Reject
				WHEN 146 THEN 4 -- Cancel
				ELSE 5
			END;
	     `

	log.Printf("Query: %s\n", query)

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]entities.Status, 0)

	for rows.Next() {
		status := entities.NewStatus()

		err := rows.Scan(
			&status.Id,
			&status.Name,
			&status.Code,
			&status.GroupName,
		)

		if err != nil {
			return nil, err
		}

		result = append(result, *status)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (repository *StatusRepositoryImpl) GetStatusMonitoring(ctx context.Context, tx *sql.Tx, Id int) ([]entities.Status, error) {
	log.Println("Status repository, GetStatusMonitoring method")

	query :=
		`
		SELECT sm.status_id_mapping AS 'Id' 
			,(SELECT TOP 1 code FROM status WHERE id= sm.status_id_mapping)    AS 'Code'
			,(SELECT TOP 1  name FROM status WHERE id= sm.status_id_mapping)   AS 'Name'

		FROM  [status] s   
		     LEFT JOIN [status_mapping] sm ON s.id=sm.status_id
		     WHERE s.isDeleted=0 
			 AND  sm.status_id= ?
		`

	log.Printf("Query: %s\n", query)

	params := []interface{}{
		Id,
	}
	log.Printf("ID PARAM: %v\n", Id)

	log.Println(helpers.BindParams(query, params))

	rows, err := tx.QueryContext(ctx, query, params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]entities.Status, 0)

	for rows.Next() {
		status := entities.NewStatus()

		err := rows.Scan(
			&status.Id,
			&status.Code,
			&status.Name,
		)

		if err != nil {
			return nil, err
		}

		result = append(result, *status)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
