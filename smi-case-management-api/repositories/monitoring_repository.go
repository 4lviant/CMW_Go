package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/models/requests"
	"strings"
)

type MonitoringRepository interface {
	PostMonitoringRecord(ctx context.Context, tx *sql.Tx, monitoringRequest requests.PostMonitoringRecord) (int, error)
	ReadMonitoringRecordById(ctx context.Context, tx *sql.Tx, id int) (*entities.CaseMonitoringRecords, error)
	ReadMonitoringByCaseId(ctx context.Context, tx *sql.Tx, caseId int) (*entities.CaseMonitoringCurrent, []*entities.CaseMonitoringRecords, error)
	UpdateMonitoringRecord(ctx context.Context, tx *sql.Tx, id int, caseId int, monitoringRequest requests.PatchMonitoringRecord) error
}

type MonitoringRepositoryImpl struct {
}

func NewMonitoringRepository() MonitoringRepository {
	return &MonitoringRepositoryImpl{}
}

func (repository *MonitoringRepositoryImpl) PostMonitoringRecord(ctx context.Context, tx *sql.Tx, monitoringRequest requests.PostMonitoringRecord) (int, error) {
	log.Println("Monitoring repository, post monitoring record")

	// add select scope_identity to get the last inserted ID
	query := `
		INSERT INTO case_monitoring_records (
			case_id, date_monitoring, received_by, room_board, documents,
			special_instruction, estimated_cost, doctor_name, provider_officer,
			subjective, objective, primary_diagnose, secondary_diagnose,
			hospitalize_indication, current_theraphy, next_theraphy_plan,
			cost_check, action_plan, odc_nu_type, medical_advice,
			created_by, created_date, updated_by, updated_date
		)
		VALUES (
			?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?
		);

		SELECT CAST(SCOPE_IDENTITY() AS INT);
		`

	params := []interface{}{
		monitoringRequest.CaseId, monitoringRequest.DateMonitoring, monitoringRequest.ReceivedBy, monitoringRequest.RoomBoard, monitoringRequest.Documents,
		monitoringRequest.SpecialInstruction, monitoringRequest.EstimatedCost, monitoringRequest.DoctorName, monitoringRequest.ProviderOfficer,
		monitoringRequest.Subjective, monitoringRequest.Objective, monitoringRequest.PrimaryDiagnose, monitoringRequest.SecondaryDiagnose,
		monitoringRequest.HospitalizeIndication, monitoringRequest.CurrentTheraphy, monitoringRequest.NextTheraphyPlan,
		monitoringRequest.CostCheck, monitoringRequest.ActionPlan, monitoringRequest.ODCNuType, monitoringRequest.MedicalAdvice,
		monitoringRequest.CreatedBy, monitoringRequest.CreatedDate, monitoringRequest.UpdatedBy, monitoringRequest.UpdatedDate,
	}

	log.Println("Query with params filled:", helpers.BindParams(query, params))

	var insertedId float64
	err := tx.QueryRowContext(ctx, query, params...).Scan(&insertedId)
	if err != nil {
		log.Println("Error executing insert query with SCOPE_IDENTITY:", err)
		return 0, err
	}

	return int(insertedId), nil
}

func (repository *MonitoringRepositoryImpl) ReadMonitoringRecordById(ctx context.Context, tx *sql.Tx, id int) (*entities.CaseMonitoringRecords, error) {
	log.Println("Monitoring repository, ReadMonitoringRecordByCaseId method")

	query := `
		SELECT 
			id,
			case_id,
			date_monitoring,
			received_by,
			room_board,
			documents,
			special_instruction,
			estimated_cost,
			doctor_name,
			provider_officer,
			subjective,
			objective,
			primary_diagnose,
			secondary_diagnose,
			hospitalize_indication,
			current_theraphy,
			next_theraphy_plan,
			cost_check,
			action_plan,
			odc_nu_type,
			medical_advice,
			created_by,
			created_date,
			updated_by,
			updated_date
		FROM case_monitoring_records
		WHERE id = ?;
	`

	params := []interface{}{id}
	log.Println("Query with params filled:", helpers.BindParams(query, params))

	row := tx.QueryRowContext(ctx, query, params...)

	monitoringRecord := &entities.CaseMonitoringRecords{}

	err := row.Scan(
		&monitoringRecord.Id,
		&monitoringRecord.CaseId,
		&monitoringRecord.DateMonitoring,
		&monitoringRecord.ReceivedBy,
		&monitoringRecord.RoomBoard,
		&monitoringRecord.Documents,
		&monitoringRecord.SpecialInstruction,
		&monitoringRecord.EstimatedCost,
		&monitoringRecord.DoctorName,
		&monitoringRecord.ProviderOfficer,
		&monitoringRecord.Subjective,
		&monitoringRecord.Objective,
		&monitoringRecord.PrimaryDiagnose,
		&monitoringRecord.SecondaryDiagnose,
		&monitoringRecord.HospitalizeIndication,
		&monitoringRecord.CurrentTheraphy,
		&monitoringRecord.NextTheraphyPlan,
		&monitoringRecord.CostCheck,
		&monitoringRecord.ActionPlan,
		&monitoringRecord.ODCNuType,
		&monitoringRecord.MedicalAdvice,
		&monitoringRecord.CreatedBy,
		&monitoringRecord.CreatedDate,
		&monitoringRecord.UpdatedBy,
		&monitoringRecord.UpdatedDate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			log.Println("No monitoring record found for ID:", id)
			return nil, nil
		}
		log.Println("Error scanning row:", err)
		return nil, err
	}

	return monitoringRecord, nil
}

func (repository *MonitoringRepositoryImpl) ReadMonitoringByCaseId(ctx context.Context, tx *sql.Tx, caseId int) (*entities.CaseMonitoringCurrent, []*entities.CaseMonitoringRecords, error) {
	log.Println("Monitoring repository, ReadMonitoringByCaseId method")

	// Query monitoring_current
	queryCurrentMonitoring := `
		SELECT id, case_id, date_monitoring, received_by, room_board, documents,
			special_instruction, estimated_cost, doctor_name, provider_officer,
			subjective, objective, primary_diagnose, secondary_diagnose,
			hospitalize_indication, current_theraphy, next_theraphy_plan,
			cost_check, action_plan, odc_nu_type, medical_advice,
			created_by, created_date, updated_by, updated_date
		FROM case_monitoring_current 
		WHERE case_id = ?
	`
	paramsCurrentMonitoring := []interface{}{caseId}
	log.Println("Query with params filled for monitoring current:", helpers.BindParams(queryCurrentMonitoring, paramsCurrentMonitoring))

	rowMonitoringCurrent := tx.QueryRowContext(ctx, queryCurrentMonitoring, paramsCurrentMonitoring...)
	if err := rowMonitoringCurrent.Err(); err != nil {
		log.Println("Error executing monitoring current query:", err)
		return nil, nil, err
	}

	currentMonitoring := &entities.CaseMonitoringCurrent{}
	err := rowMonitoringCurrent.Scan(
		&currentMonitoring.Id,
		&currentMonitoring.CaseId,
		&currentMonitoring.DateMonitoring,
		&currentMonitoring.ReceivedBy,
		&currentMonitoring.RoomBoard,
		&currentMonitoring.Documents,
		&currentMonitoring.SpecialInstruction,
		&currentMonitoring.EstimatedCost,
		&currentMonitoring.DoctorName,
		&currentMonitoring.ProviderOfficer,
		&currentMonitoring.Subjective,
		&currentMonitoring.Objective,
		&currentMonitoring.PrimaryDiagnose,
		&currentMonitoring.SecondaryDiagnose,
		&currentMonitoring.HospitalizeIndication,
		&currentMonitoring.CurrentTheraphy,
		&currentMonitoring.NextTheraphyPlan,
		&currentMonitoring.CostCheck,
		&currentMonitoring.ActionPlan,
		&currentMonitoring.ODCNuType,
		&currentMonitoring.MedicalAdvice,
		&currentMonitoring.CreatedBy,
		&currentMonitoring.CreatedDate,
		&currentMonitoring.UpdatedBy,
		&currentMonitoring.UpdatedDate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			log.Println("No monitoring current found for case ID:", caseId)
			return nil, nil, nil
		}
		log.Println("Error scanning monitoring current row:", err)
		return nil, nil, err
	}

	// Query monitoring_records
	queryRecordMonitoring := ` 	
		SELECT id, case_id, date_monitoring, received_by, room_board, documents,
			special_instruction, estimated_cost, doctor_name, provider_officer,
			subjective, objective, primary_diagnose, secondary_diagnose,
			hospitalize_indication, current_theraphy, next_theraphy_plan,
			cost_check, action_plan, odc_nu_type, medical_advice,
			created_by, created_date, updated_by, updated_date
		FROM case_monitoring_records 
		WHERE case_id = ?
		ORDER BY date_monitoring DESC;
	`
	paramRecordMonitoring := []interface{}{caseId}
	log.Println("Query with params filled for monitoring records:", helpers.BindParams(queryCurrentMonitoring, paramRecordMonitoring))

	rowsRecordMonitorings, err := tx.QueryContext(ctx, queryRecordMonitoring, paramRecordMonitoring...)
	if err != nil {
		log.Println("Error executing monitoring records query:", err)
		return nil, nil, err
	}

	defer rowsRecordMonitorings.Close()

	var recordMonitorings []*entities.CaseMonitoringRecords
	for rowsRecordMonitorings.Next() {
		recordMonitoring := &entities.CaseMonitoringRecords{}
		err := rowsRecordMonitorings.Scan(
			&recordMonitoring.Id,
			&recordMonitoring.CaseId,
			&recordMonitoring.DateMonitoring,
			&recordMonitoring.ReceivedBy,
			&recordMonitoring.RoomBoard,
			&recordMonitoring.Documents,
			&recordMonitoring.SpecialInstruction,
			&recordMonitoring.EstimatedCost,
			&recordMonitoring.DoctorName,
			&recordMonitoring.ProviderOfficer,
			&recordMonitoring.Subjective,
			&recordMonitoring.Objective,
			&recordMonitoring.PrimaryDiagnose,
			&recordMonitoring.SecondaryDiagnose,
			&recordMonitoring.HospitalizeIndication,
			&recordMonitoring.CurrentTheraphy,
			&recordMonitoring.NextTheraphyPlan,
			&recordMonitoring.CostCheck,
			&recordMonitoring.ActionPlan,
			&recordMonitoring.ODCNuType,
			&recordMonitoring.MedicalAdvice,
			&recordMonitoring.CreatedBy,
			&recordMonitoring.CreatedDate,
			&recordMonitoring.UpdatedBy,
			&recordMonitoring.UpdatedDate,
		)

		if err != nil {
			log.Println("Error scanning monitoring record row:", err)
			return nil, nil, err
		}

		recordMonitorings = append(recordMonitorings, recordMonitoring)
	}

	if err := rowsRecordMonitorings.Err(); err != nil {
		log.Println("Error iterating over monitoring records rows:", err)
		return nil, nil, err
	}

	return currentMonitoring, recordMonitorings, nil
}

func (repository *MonitoringRepositoryImpl) UpdateMonitoringRecord(ctx context.Context, tx *sql.Tx, id int, caseId int, request requests.PatchMonitoringRecord) error {
	log.Println("Monitoring repository, UpdateMonitoringRecord method")

	query := `UPDATE case_monitoring_records SET `
	params := []interface{}{}
	setClause := []string{}

	if request.DateMonitoring != nil {
		setClause = append(setClause, "date_monitoring = ?")
		params = append(params, request.DateMonitoring)
	}
	if request.ReceivedBy != nil {
		setClause = append(setClause, "received_by = ?")
		params = append(params, request.ReceivedBy)
	}
	if request.RoomBoard != nil {
		setClause = append(setClause, "room_board = ?")
		params = append(params, request.RoomBoard)
	}
	if request.Documents != nil {
		setClause = append(setClause, "documents = ?")
		params = append(params, request.Documents)
	}
	if request.SpecialInstruction != nil {
		setClause = append(setClause, "special_instruction = ?")
		params = append(params, request.SpecialInstruction)
	}
	if request.EstimatedCost != nil {
		setClause = append(setClause, "estimated_cost = ?")
		params = append(params, request.EstimatedCost)
	}
	if request.DoctorName != nil {
		setClause = append(setClause, "doctor_name = ?")
		params = append(params, request.DoctorName)
	}
	if request.ProviderOfficer != nil {
		setClause = append(setClause, "provider_officer = ?")
		params = append(params, request.ProviderOfficer)
	}
	if request.Subjective != nil {
		setClause = append(setClause, "subjective = ?")
		params = append(params, request.Subjective)
	}
	if request.Objective != nil {
		setClause = append(setClause, "objective = ?")
		params = append(params, request.Objective)
	}
	if request.PrimaryDiagnose != nil {
		setClause = append(setClause, "primary_diagnose = ?")
		params = append(params, request.PrimaryDiagnose)
	}
	if request.SecondaryDiagnose != nil {
		setClause = append(setClause, "secondary_diagnose = ?")
		params = append(params, request.SecondaryDiagnose)
	}
	if request.HospitalizeIndication != nil {
		setClause = append(setClause, "hospitalize_indication = ?")
		params = append(params, request.HospitalizeIndication)
	}
	if request.CurrentTheraphy != nil {
		setClause = append(setClause, "current_theraphy = ?")
		params = append(params, request.CurrentTheraphy)
	}
	if request.NextTheraphyPlan != nil {
		setClause = append(setClause, "next_theraphy_plan = ?")
		params = append(params, request.NextTheraphyPlan)
	}
	if request.CostCheck != nil {
		setClause = append(setClause, "cost_check = ?")
		params = append(params, request.CostCheck)
	}
	if request.ActionPlan != nil {
		setClause = append(setClause, "action_plan = ?")
		params = append(params, request.ActionPlan)
	}
	if request.ODCNuType != nil {
		setClause = append(setClause, "odc_nu_type = ?")
		params = append(params, request.ODCNuType)
	}
	if request.MedicalAdvice != nil {
		setClause = append(setClause, "medical_advice = ?")
		params = append(params, request.MedicalAdvice)
	}
	if request.UpdatedBy != nil {
		setClause = append(setClause, "updated_by = ?")
		params = append(params, request.UpdatedBy)
	}

	setClause = append(setClause, "updated_date = ?")
	params = append(params, request.UpdatedDate)

	if len(setClause) == 0 {
		log.Println("No fields to update")
		return nil
	}

	query += strings.Join(setClause, ", ") + " WHERE id = ? AND case_id = ?"
	params = append(params, id, caseId)

	log.Println("Generated Query:", query)
	log.Println("With Params:", params)

	result, err := tx.ExecContext(ctx, query, params...)
	if err != nil {
		log.Println("Error executing dynamic update:", err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
