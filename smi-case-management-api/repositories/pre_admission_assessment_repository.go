package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/models/requests"
)

type PreAdmissionAssessmentRepository interface {
	PutPreAdmissionAssessment(ctx context.Context, tx *sql.Tx, monitoringId int, caseId int, request requests.PutPreAdmissionAssessment) error
	ReadPreAdmissionAssessment(ctx context.Context, tx *sql.Tx, monitoringId int, caseId int, request requests.PutPreAdmissionAssessment) (models.DTO, error)
	PostPreAdmissionAssessment(ctx context.Context, tx *sql.Tx, request requests.PostPreAdmissionAssessment) (models.DTO, error)
	ReadPostPreAdmissionAssessment(ctx context.Context, tx *sql.Tx, CaseMonitoringId int, caseId int, request requests.PostPreAdmissionAssessment) (models.DTO, error)
}

type PreAdmissionAssessmentRepositoryImpl struct {
}

func NewPreAdmissionAssessmentRepository() PreAdmissionAssessmentRepository {
	return &PreAdmissionAssessmentRepositoryImpl{}
}

func (repository *PreAdmissionAssessmentRepositoryImpl) PutPreAdmissionAssessment(ctx context.Context, tx *sql.Tx, monitoringId int, caseId int, request requests.PutPreAdmissionAssessment) error {
	log.Println("Pre Admission Assessment Rrepository, PutPreAdmissionAssessment")

	// Update case_monitoring
	caseMonitoringQuery := `
		UPDATE case_monitoring
		SET 
			symptom = ?,
			symptom_date = ?,
			temperature = ?,
			pulse = ?,
			respiratory = ?,
			pressure_sis = ?,
			pressure_dis = ?,
			therapy_plan = ?,
			monitoring_category_id = ?,
			monitoring_date = ?,
			monitoring_note = ?,
			monitoring_time = ?,
			generalCondition = ?,
			hospitalizeIndication = ?,
			cause = ?,
			update_by = ?,
			update_date = ?,
			IsDeleted = ?
		WHERE id = ?
	`

	caseMonitoringParams := []interface{}{
		request.Symptom,
		request.SymptomDate,
		request.Temperature,
		request.Pulse,
		request.Respiratory,
		request.PressureSis,
		request.PressureDis,
		request.TherapyPlan,
		request.MonitoringCategoryId,
		request.MonitoringDate,
		request.MonitoringNote,
		request.MonitoringTime,
		request.GeneralCondition,
		request.HospitalizeIndication,
		request.Cause,
		request.UpdateBy,
		request.UpdateDate,
		request.IsDeleted,
		monitoringId,
		//request.CaseMonitoring.Id,
	}

	log.Println("Query Update Case Monitoring:", helpers.BindParams(caseMonitoringQuery, caseMonitoringParams))

	_, err := tx.ExecContext(ctx, caseMonitoringQuery, caseMonitoringParams...)
	if err != nil {
		log.Println("Error updating case_monitoring:", err)
		return err
	}

	// Update case_assessment
	caseAssessmentQuery := `
		UPDATE case_assessment
		SET 
			room_type_id = ?,
			room_class_id = ?,
			medic_no = ?,
			room_no = ?,
			procedures = ?,
			practitioner_name = ?,
			room_price = ?,
			update_by = ?,
			update_date = ?
		WHERE case_monitoring_id = ?
	`

	caseAssessmentParams := []interface{}{
		request.CaseAssessment.RoomTypeId,
		request.CaseAssessment.RoomClassId,
		request.CaseAssessment.MedicNo,
		request.CaseAssessment.RoomNo,
		request.CaseAssessment.Procedures,
		request.CaseAssessment.PractitionerName,
		request.CaseAssessment.RoomPrice,
		request.CaseAssessment.UpdateBy,
		request.CaseAssessment.UpdateDate,
		monitoringId,
	}

	log.Println("Query Update Case Assessment:", helpers.BindParams(caseAssessmentQuery, caseAssessmentParams))

	_, err = tx.ExecContext(ctx, caseAssessmentQuery, caseAssessmentParams...)
	if err != nil {
		log.Println("Error updating case_assessment:", err)
		return err
	}

	// Update case_related_condition
	caseRelatedConditionQuery := `
		UPDATE case_related_condition
		SET 
			isDeleted = ?,
			update_by = ?,
			update_date = ?
		WHERE case_id = ? AND related_condition_id = ?
	`

	log.Println("Processing case_related_condition updates...")
	if len(request.CaseRelatedCondition) == 0 {
		log.Println("No case_related_condition records to update.")
	}

	for _, condition := range request.CaseRelatedCondition {
		caseRelatedConditionParams := []interface{}{
			condition.IsDeleted,
			condition.UpdateBy,
			condition.UpdateDate,
			caseId,
			condition.RelatedConditionId,
		}

		log.Println("Query Update Case Related Condition:", helpers.BindParams(caseRelatedConditionQuery, caseRelatedConditionParams))

		_, err = tx.ExecContext(ctx, caseRelatedConditionQuery, caseRelatedConditionParams...)
		if err != nil {
			log.Printf("Error updating case_related_condition for case_id=%d, related_condition_id=%d: %v",
				caseId, condition.RelatedConditionId, err)
			return err
		} else {
			log.Printf("Successfully updated case_related_condition for case_id=%d, related_condition_id=%d",
				caseId, condition.RelatedConditionId)
		}
	}

	return nil
}

func (repository *PreAdmissionAssessmentRepositoryImpl) ReadPreAdmissionAssessment(ctx context.Context, tx *sql.Tx, monitoringId int, caseId int, request requests.PutPreAdmissionAssessment) (models.DTO, error) {
	log.Println("Pre Admission Assessment Rrepository, ReadPreAdmissionAssessment")

	// Read case_monitoring
	caseMonitoringQuery := `
		SELECT 
			id,
			case_id,
			symptom,
			symptom_date,
			temperature,
			pulse,
			respiratory,
			pressure_sis,
			pressure_dis,
			therapy_plan,
			monitoring_category_id,
			monitoring_date,
			monitoring_note,
			monitoring_time,
			generalCondition,
			hospitalizeIndication,
			cause,
			update_by,
			update_date,
			IsDeleted
		FROM case_monitoring
		WHERE id = ?
	`

	caseMonitoringParams := []interface{}{
		monitoringId,
	}

	log.Println("Query Read Case Monitoring:", helpers.BindParams(caseMonitoringQuery, caseMonitoringParams))

	caseMonitoringRow := tx.QueryRowContext(ctx, caseMonitoringQuery, caseMonitoringParams...)

	var caseMonitoring entities.CaseMonitoring
	err := caseMonitoringRow.Scan(
		&caseMonitoring.Id,
		&caseMonitoring.CaseId,
		&caseMonitoring.Symptom,
		&caseMonitoring.SymptomDate,
		&caseMonitoring.Temperature,
		&caseMonitoring.Pulse,
		&caseMonitoring.Respiratory,
		&caseMonitoring.PressureSis,
		&caseMonitoring.PressureDis,
		&caseMonitoring.TherapyPlan,
		&caseMonitoring.MonitoringCategoryId,
		&caseMonitoring.MonitoringDate,
		&caseMonitoring.MonitoringNote,
		&caseMonitoring.MonitoringTime,
		&caseMonitoring.GeneralCondition,
		&caseMonitoring.HospitalizeIndication,
		&caseMonitoring.Cause,
		&caseMonitoring.UpdateBy,
		&caseMonitoring.UpdateDate,
		&caseMonitoring.IsDeleted,
	)

	if err != nil {
		log.Println("Error reading case_monitoring:", err)
		return models.DTO{}, err
	}

	// Read case_assessment
	caseAssessmentQuery := `
		SELECT
			room_type_id,
			room_class_id,
			medic_no,
			room_no,
			procedures,
			practitioner_name,
			room_price,
			update_by,
			update_date
		FROM case_assessment
		WHERE case_monitoring_id = ?
	`

	caseAssessmentParams := []interface{}{
		monitoringId,
	}

	log.Println("Query Read Case Assessment:", helpers.BindParams(caseAssessmentQuery, caseAssessmentParams))

	caseAssessmentRow := tx.QueryRowContext(ctx, caseAssessmentQuery, caseAssessmentParams...)

	var caseAssessment entities.CaseAssessment
	err = caseAssessmentRow.Scan(
		&caseAssessment.RoomTypeId,
		&caseAssessment.RoomClassId,
		&caseAssessment.MedicNo,
		&caseAssessment.RoomNo,
		&caseAssessment.Procedures,
		&caseAssessment.PractitionerName,
		&caseAssessment.RoomPrice,
		&caseAssessment.UpdateBy,
		&caseAssessment.UpdateDate,
	)

	if err != nil {
		log.Println("Error reading case_assessment:", err)
		return models.DTO{}, err
	}

	// Read case_related_condition
	if len(request.CaseRelatedCondition) == 0 {
		return models.DTO{CaseMonitoring: caseMonitoring, CaseAssessment: caseAssessment}, nil
	}

	caseRelatedConditionQuery := `
		SELECT 
			related_condition_id, 
			isDeleted 
		FROM case_related_condition 
		WHERE case_id = ?`

	paramCaseRelatedCondition := caseId

	//log.Println("Query Read Case Related Condition:", helpers.BindParams(caseRelatedConditionQuery, paramCaseRelatedCondition))
	log.Println("Query Read Case Related Condition: ", caseRelatedConditionQuery)
	log.Println("Params: ", paramCaseRelatedCondition)
	caseRelatedConditionRows, err := tx.QueryContext(ctx, caseRelatedConditionQuery, paramCaseRelatedCondition)

	if err != nil {
		log.Println("Error reading case related condition:", err)
		return models.DTO{}, err
	}
	defer caseRelatedConditionRows.Close()

	var caseRelatedConditions []entities.CaseRelatedCondition
	for caseRelatedConditionRows.Next() {
		var condition entities.CaseRelatedCondition
		if err := caseRelatedConditionRows.Scan(&condition.RelatedConditionId, &condition.IsDeleted); err != nil {
			return models.DTO{}, err
		}
		caseRelatedConditions = append(caseRelatedConditions, condition)
	}

	return models.DTO{
		CaseMonitoring: caseMonitoring,
		CaseAssessment: caseAssessment,
		PreAdmissionAssesment_CaseRelatedCondition: caseRelatedConditions,
	}, nil

}


func (repository *PreAdmissionAssessmentRepositoryImpl) PostPreAdmissionAssessment(ctx context.Context, tx *sql.Tx, request requests.PostPreAdmissionAssessment) (models.DTO, error) {
    log.Println("Pre Admission Assessment Repository, PostPreAdmissionAssessment")

    caseMonitoringQuery := `
        INSERT INTO case_monitoring (
            case_id, symptom, symptom_date, temperature, pulse, respiratory,
            pressure_sis, pressure_dis, therapy_plan, monitoring_category_id,
            monitoring_date, monitoring_note, monitoring_time, generalCondition,
            hospitalizeIndication, cause, create_by, create_date, IsDeleted
        )
        OUTPUT Inserted.id
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
    `
    caseMonitoringParams := []interface{}{
        request.CaseMonitoring.CaseId,
        request.CaseMonitoring.Symptom,
        request.CaseMonitoring.SymptomDate,
        request.CaseMonitoring.Temperature,
        request.CaseMonitoring.Pulse,
        request.CaseMonitoring.Respiratory,
        request.CaseMonitoring.PressureSis,
        request.CaseMonitoring.PressureDis,
        request.CaseMonitoring.TherapyPlan,
        request.CaseMonitoring.MonitoringCategoryId,
        request.CaseMonitoring.MonitoringDate,
        request.CaseMonitoring.MonitoringNote,
        request.CaseMonitoring.MonitoringTime,
        request.CaseMonitoring.GeneralCondition,
        request.CaseMonitoring.HospitalizeIndication,
        request.CaseMonitoring.Cause,
        request.CaseMonitoring.CreateBy,
        request.CaseMonitoring.CreateDate,
        request.CaseMonitoring.IsDeleted,
    }

    var caseMonitoringId int
    err := tx.QueryRowContext(ctx, caseMonitoringQuery, caseMonitoringParams...).Scan(&caseMonitoringId)
    if err != nil {
        log.Println("Error inserting into case_monitoring:", err)
        return models.DTO{}, err
    }

    // Insert into case_assessment
    caseAssessmentQuery := `
        INSERT INTO case_assessment (
            case_monitoring_id, room_type_id, room_class_id, medic_no, 
            room_no, procedures, practitioner_name, room_price, create_by, create_date
        )
        OUTPUT Inserted.id
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
    `
    caseAssessmentParams := []interface{}{
        caseMonitoringId, // Using the ID from the previous insert
        request.CaseAssessment.RoomTypeId,
        request.CaseAssessment.RoomClassId,
        request.CaseAssessment.MedicNo,
        request.CaseAssessment.RoomNo,
        request.CaseAssessment.Procedures,
        request.CaseAssessment.PractitionerName,
        request.CaseAssessment.RoomPrice,
        request.CaseAssessment.CreateBy,
        request.CaseAssessment.CreateDate,
    }

    var caseAssessmentId int
    err = tx.QueryRowContext(ctx, caseAssessmentQuery, caseAssessmentParams...).Scan(&caseAssessmentId)
    if err != nil {
        log.Println("Error inserting into case_assessment:", err)
        return models.DTO{}, err
    }

    // Insert multiple into case_related_condition
    caseRelatedConditionQuery := `
        INSERT INTO case_related_condition (
            case_id, related_condition_id, create_by, create_date, isDeleted
        )
        VALUES (?, ?, ?, ?, ?);
    `
    // Multiple related conditions
    for _, relatedCondition := range request.CaseRelatedCondition {
        caseRelatedConditionParams := []interface{}{
            relatedCondition.CaseId,
            relatedCondition.RelatedConditionId,
            relatedCondition.CreateBy,
            relatedCondition.CreateDate,
            relatedCondition.IsDeleted,
        }

        _, err := tx.ExecContext(ctx, caseRelatedConditionQuery, caseRelatedConditionParams...)
        if err != nil {
            log.Println("Error inserting into case_related_condition:", err)
            return models.DTO{}, err
        }
    }

    // return models.DTO{}, err
	return models.DTO{
		CaseMonitoring: entities.CaseMonitoring{
			Id:     caseMonitoringId, 
			CaseId: request.CaseMonitoring.CaseId, 
		},
	}, nil
	
}


func (repository *PreAdmissionAssessmentRepositoryImpl) ReadPostPreAdmissionAssessment(ctx context.Context, tx *sql.Tx, CaseMonitoringId int, caseId int, request requests.PostPreAdmissionAssessment) (models.DTO, error) {
	log.Println("Pre Admission Assessment Rrepository, ReadPostPreAdmissionAssessment")

	// Read case_monitoring
	caseMonitoringQuery := `
		SELECT 
			id,
			case_id,
			symptom,
			symptom_date,
			temperature,
			pulse,
			respiratory,
			pressure_sis,
			pressure_dis,
			therapy_plan,
			monitoring_category_id,
			monitoring_date,
			monitoring_note,
			monitoring_time,
			generalCondition,
			hospitalizeIndication,
			cause,
			create_by,
			create_date,
			IsDeleted
		FROM case_monitoring
		WHERE id = ?
	`

	caseMonitoringParams := []interface{}{
		CaseMonitoringId,
	}

	log.Println("Query Read Case Monitoring:", helpers.BindParams(caseMonitoringQuery, caseMonitoringParams))

	caseMonitoringRow := tx.QueryRowContext(ctx, caseMonitoringQuery, caseMonitoringParams...)

	var caseMonitoring entities.CaseMonitoring
	err := caseMonitoringRow.Scan(
		&caseMonitoring.Id,
		&caseMonitoring.CaseId,
		&caseMonitoring.Symptom,
		&caseMonitoring.SymptomDate,
		&caseMonitoring.Temperature,
		&caseMonitoring.Pulse,
		&caseMonitoring.Respiratory,
		&caseMonitoring.PressureSis,
		&caseMonitoring.PressureDis,
		&caseMonitoring.TherapyPlan,
		&caseMonitoring.MonitoringCategoryId,
		&caseMonitoring.MonitoringDate,
		&caseMonitoring.MonitoringNote,
		&caseMonitoring.MonitoringTime,
		&caseMonitoring.GeneralCondition,
		&caseMonitoring.HospitalizeIndication,
		&caseMonitoring.Cause,
		&caseMonitoring.CreateBy,
		&caseMonitoring.CreateDate,
		&caseMonitoring.IsDeleted,
	)

	if err != nil {
		log.Println("Error reading case_monitoring:", err)
		return models.DTO{}, err
	}

	// Read case_assessment
	caseAssessmentQuery := `
		SELECT
			room_type_id,
			room_class_id,
			medic_no,
			room_no,
			procedures,
			practitioner_name,
			room_price,
			create_by,
			create_date
		FROM case_assessment
		WHERE case_monitoring_id = ?
	`

	caseAssessmentParams := []interface{}{
		CaseMonitoringId,
	}

	log.Println("Query Read Case Assessment:", helpers.BindParams(caseAssessmentQuery, caseAssessmentParams))

	caseAssessmentRow := tx.QueryRowContext(ctx, caseAssessmentQuery, caseAssessmentParams...)

	var caseAssessment entities.CaseAssessment
	err = caseAssessmentRow.Scan(
		&caseAssessment.RoomTypeId,
		&caseAssessment.RoomClassId,
		&caseAssessment.MedicNo,
		&caseAssessment.RoomNo,
		&caseAssessment.Procedures,
		&caseAssessment.PractitionerName,
		&caseAssessment.RoomPrice,
		&caseAssessment.CreateBy,
		&caseAssessment.CreateDate,
	)

	if err != nil {
		log.Println("Error reading case_assessment:", err)
		return models.DTO{}, err
	}

	// Read case_related_condition
	if len(request.CaseRelatedCondition) == 0 {
		return models.DTO{CaseMonitoring: caseMonitoring, CaseAssessment: caseAssessment}, nil
	}

	caseRelatedConditionQuery := `
		SELECT 
			related_condition_id, 
			isDeleted 
		FROM case_related_condition 
		WHERE case_id = ?`

	paramCaseRelatedCondition := caseId

	//log.Println("Query Read Case Related Condition:", helpers.BindParams(caseRelatedConditionQuery, paramCaseRelatedCondition))
	log.Println("Query Read Case Related Condition: ", caseRelatedConditionQuery)
	log.Println("Params: ", paramCaseRelatedCondition)
	caseRelatedConditionRows, err := tx.QueryContext(ctx, caseRelatedConditionQuery, paramCaseRelatedCondition)

	if err != nil {
		log.Println("Error reading case related condition:", err)
		return models.DTO{}, err
	}
	defer caseRelatedConditionRows.Close()

	var caseRelatedConditions []entities.CaseRelatedCondition
	for caseRelatedConditionRows.Next() {
		var condition entities.CaseRelatedCondition
		if err := caseRelatedConditionRows.Scan(&condition.RelatedConditionId, &condition.IsDeleted); err != nil {
			return models.DTO{}, err
		}
		caseRelatedConditions = append(caseRelatedConditions, condition)
	}

	return models.DTO{
		CaseMonitoring: caseMonitoring,
		CaseAssessment: caseAssessment,
		PreAdmissionAssesment_CaseRelatedCondition: caseRelatedConditions,
	}, nil
}

