package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/entities"
)

type ActivityRepository interface {
	// Activity
	CreateActivity(ctx context.Context, db *sql.DB, activity entities.Activity) (entities.Activity, error)
	ReadActivities(ctx context.Context, db *sql.DB, statusId int, caseId int) (entities.Activities, error)
	ReadActivityById(ctx context.Context, db *sql.DB, activityId int) (entities.Activity, error)
	PatchActivity(ctx context.Context, db *sql.DB, activity entities.Activity) (entities.Activity, error)

	// Activity Category
	ReadActivityCategories(ctx context.Context, tx *sql.Tx) ([]entities.ActivityCategoryMaster, error)
	ReadActivityCategoryById(ctx context.Context, db *sql.DB, id int) (entities.ActivityCategoryMaster, error)

	// Activity Subject
	ReadActivitySubjects(ctx context.Context, tx *sql.Tx) ([]entities.ActivitySubjectMaster, error)
	ReadActivitySubjectById(ctx context.Context, db *sql.DB, id int) (entities.ActivitySubjectMaster, error)

	// Activity Status
	ReadActivityStatuses(ctx context.Context, db *sql.DB) ([]entities.ActivityStatusMaster, error)
	ReadActivityStatusById(ctx context.Context, db *sql.DB, id int) (entities.ActivityStatusMaster, error)

	// Activity Remark
	ReadActivityRemarks(ctx context.Context, tx *sql.Tx, id int) ([]entities.ActivityRemark, error)
	ReadActivityRemarkById(ctx context.Context, db *sql.DB, id int) (entities.ActivityRemark, error)
	CreateActivityRemark(ctx context.Context, db *sql.DB, activityRemark entities.ActivityRemark) (entities.ActivityRemark, error)

	// Document
	ReadActivityDocumentChecklistsByActivityId(ctx context.Context, tx *sql.Tx, activityId int) ([]entities.ActivityDocChecklist, error)
	ReadDocumentChecklistById(ctx context.Context, db *sql.DB, id int) (entities.ActivityDocChecklist, error)
	ReadDocumentChecklistByActivityId(ctx context.Context, db *sql.DB, activityId int) (entities.ActivityDocChecklist, error)
	CreateActivityDocumentChecklist(ctx context.Context, db *sql.DB, documentChecklist entities.ActivityDocChecklist) (entities.ActivityDocChecklist, error)
	PatchActivityDocumentChecklist(ctx context.Context, db *sql.DB, documentChecklist entities.ActivityDocChecklist) (entities.ActivityDocChecklist, error)
	ReadActivityDocChecklistSec(ctx context.Context, db *sql.DB, dto models.DTO, activityId int) (*[]models.DTO, error)
}

type ActivityRepositoryImpl struct {
}

func NewActivityRepository() ActivityRepository {
	return &ActivityRepositoryImpl{}
}

/**
 * Activity
 */

func (repository *ActivityRepositoryImpl) CreateActivity(ctx context.Context, db *sql.DB, activity entities.Activity) (entities.Activity, error) {

	query := `
		INSERT INTO [activity] (
			[case_id], [activity_process], [activity_category_id], 
			[activity_subject_id], [notes], 
			[activity_status_id], [open_user], 
			[open_date], [inprogress_user], 
			[inprogress_date], [done_user], 
			[done_date], [created_by], [created_date]
		) 
		OUTPUT INSERTED.ID
		VALUES 
			(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	params := []interface{}{
		activity.Case.Id,
		activity.ActivityProcess,
		activity.ActivityCategory.Id,
		activity.ActivitySubject.Id,
		activity.Notes,
		activity.ActivityStatus.Id,
		activity.OpenUser,
		activity.OpenDate,
		activity.InProgressUser,
		activity.InProgressDate,
		activity.DoneUser,
		activity.DoneDate,
		activity.CreatedBy,
		activity.CreatedDate,
	}

	var insertedID int
	err := db.QueryRowContext(ctx, query, params...).Scan(&insertedID)
	if err != nil {
		return entities.Activity{}, err
	}

	activity.Id = insertedID

	return activity, nil
}

func (repository *ActivityRepositoryImpl) ReadActivities(ctx context.Context, db *sql.DB, statusId int, caseId int) (entities.Activities, error) {

	query := `
		SELECT 
			a.id AS 'Id', 
			a.case_id AS 'CaseId', 
			a.activity_process AS 'ActivityProcess',
			acm.id AS 'ActivityCategoryId',
			acm.name AS 'ActivityCategoryName',
			asm.id AS 'ActivitySubjectId',
			asm.name AS 'ActivitySubjectName',
			s.id AS 'ActivityStatusId',
			s.name AS 'ActivityStatusName',
			s.code AS 'ActivityStatusCode',
			s.group_name AS 'ActivityStatusGroupName',
			s.status_desc AS 'ActivityStatusDesc',
			a.notes AS 'Notes',
			a.open_date AS 'OpenDate',
			a.open_user AS 'OpenUser',
			a.inprogress_date AS 'InProgressDate',
			a.inprogress_user AS 'InProgressUser',
			a.done_date AS 'DoneDate',
			a.done_user AS 'DoneUser',
			a.created_date AS 'CreatedDate',
			a.created_by AS 'CreatedBy',
			(SELECT COUNT(*) FROM activity_remark WHERE activity_id = a.id) AS 'RemarkCount'
		FROM 
			activity a 
			JOIN activity_category_master acm ON a.activity_category_id = acm.id 
			JOIN activity_subject_master asm ON a.activity_subject_id = asm.id 
			JOIN status s ON a.activity_status_id = s.id
		WHERE
			s.id = ? AND a.case_id = ?
	`

	params := []interface{}{
		statusId,
		caseId,
	}

	rows, err := db.QueryContext(ctx, query, params...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	activities := make(entities.Activities, 0)

	for rows.Next() {

		activity := entities.NewActivity()

		err = rows.Scan(
			&activity.Id,
			&activity.Case.Id,
			&activity.ActivityProcess,
			&activity.ActivityCategory.Id,
			&activity.ActivityCategory.Name,
			&activity.ActivitySubject.Id,
			&activity.ActivitySubject.Name,
			&activity.ActivityStatus.Id,
			&activity.ActivityStatus.Name,
			&activity.ActivityStatus.Code,
			&activity.ActivityStatus.GroupName,
			&activity.ActivityStatus.StatusDesc,
			&activity.Notes,
			&activity.OpenDate,
			&activity.OpenUser,
			&activity.InProgressDate,
			&activity.InProgressUser,
			&activity.DoneDate,
			&activity.DoneUser,
			&activity.CreatedDate,
			&activity.CreatedBy,
			&activity.RemarkCount,
		)

		if err != nil {
			return nil, err
		}

		if err := rows.Err(); err != nil {
			return nil, err
		}

		activities = append(activities, *activity)
	}

	return activities, nil
}

func (repository *ActivityRepositoryImpl) ReadActivityById(ctx context.Context, db *sql.DB, activityId int) (entities.Activity, error) {

	query := `
						SELECT 
							a.id AS 'Id', 
							a.case_id AS 'CaseId', 
							a.activity_process AS 'ActivityProcess', 
							acm.id AS 'ActivityCategoryId', 
							acm.name AS 'ActivityCategoryName', 
							asm.id AS 'ActivitySubjectId', 
							asm.name AS 'ActivitySubjectName', 
							s.id AS 'ActivityStatusId', 
							s.name AS 'ActivityStatusName', 
							s.code AS 'ActivityStatusCode', 
							s.group_name AS 'ActivityStatusGroupName', 
							s.status_desc AS 'ActivityStatusDesc', 
							a.notes AS 'Notes', 
							a.open_date AS 'OpenDate', 
							a.open_user AS 'OpenUser', 
							a.inprogress_date AS 'InProgressDate', 
							a.inprogress_user AS 'InProgressUser', 
							a.done_date AS 'DoneDate', 
							a.done_user AS 'DoneUser', 
							a.created_date AS 'CreatedDate', 
							a.created_by AS 'CreatedBy' 
						FROM 
							activity a 
							JOIN activity_category_master acm ON a.activity_category_id = acm.id 
							JOIN activity_subject_master asm ON a.activity_subject_id = asm.id 
							JOIN status s ON a.activity_status_id = s.id 
						WHERE 
							a.id = ?
	`

	activity := *entities.NewActivity()

	err := db.QueryRowContext(ctx, query, activityId).Scan(
		// &activity.Id,
		// &activity.CaseId,
		// &activity.ActivityProcess,
		// &activity.ActivityCategoryId,
		// &activity.ActivitySubjectId,
		// &activity.Notes,
		// &activity.ActivityStatusId,
		// &activity.OpenDate,
		// &activity.OpenUser,
		// &activity.InProgressDate,
		// &activity.InProgressUser,
		// &activity.DoneDate,
		// &activity.DoneUser,
		// &activity.CreatedDate,
		// &activity.CreatedBy,
		// &activity.UpdateDate,
		// &activity.UpdateBy,
		&activity.Id,
		&activity.Case.Id,
		&activity.ActivityProcess,
		&activity.ActivityCategory.Id,
		&activity.ActivityCategory.Name,
		&activity.ActivitySubject.Id,
		&activity.ActivitySubject.Name,
		&activity.ActivityStatus.Id,
		&activity.ActivityStatus.Name,
		&activity.ActivityStatus.Code,
		&activity.ActivityStatus.GroupName,
		&activity.ActivityStatus.StatusDesc,
		&activity.Notes,
		&activity.OpenDate,
		&activity.OpenUser,
		&activity.InProgressDate,
		&activity.InProgressUser,
		&activity.DoneDate,
		&activity.DoneUser,
		&activity.CreatedDate,
		&activity.CreatedBy,
		// &activity.RemarkCount,
	)

	if err != nil {
		return entities.Activity{}, err
	}

	return activity, nil
}

func (repository *ActivityRepositoryImpl) PatchActivity(ctx context.Context, db *sql.DB, activity entities.Activity) (entities.Activity, error) {

	query := `
						UPDATE activity
						SET
							case_id = CASE WHEN ? != 0 THEN ? ELSE case_id END,
							activity_process = CASE WHEN ? != '' THEN ? ELSE activity_process END,
							activity_category_id = CASE WHEN ? != 0 THEN ? ELSE activity_category_id END,
							activity_subject_id = CASE WHEN ? != 0 THEN ? ELSE activity_subject_id END,
							notes = CASE WHEN ? != '' THEN ? ELSE notes END,
							activity_status_id = CASE WHEN ? != 0 THEN ? ELSE activity_status_id END,
							open_user = CASE WHEN ? != '' THEN ? ELSE open_user END,
							open_date = CASE WHEN ? IS NOT NULL THEN ? ELSE open_date END,
							inprogress_user = CASE WHEN ? != '' THEN ? ELSE inprogress_user END,
							inprogress_date = CASE WHEN ? IS NOT NULL THEN ? ELSE inprogress_date END,
							done_user = CASE WHEN ? != '' THEN ? ELSE done_user END,
							done_date = CASE WHEN ? IS NOT NULL THEN ? ELSE done_date END,
							created_by = CASE WHEN ? != '' THEN ? ELSE created_by END,
							created_date = CASE WHEN ? IS NOT NULL THEN ? ELSE created_date END
						WHERE
							id = ?
	`

	// openDate := helpers.ToSQLDateTimeString(activity.OpenDate)
	// inProgressDate := helpers.ToSQLDateTimeString(activity.InProgressDate)
	// doneDate := helpers.ToSQLDateTimeString(activity.DoneDate)
	// createdDate := helpers.ToSQLDateTimeString(activity.CreatedDate)

	var openDate, inProgressDate, doneDate *string

	switch activity.ActivityStatus.Id {
	case 156:
		openDate = helpers.ToSQLDateTimeString(activity.OpenDate)
		activity.InProgressUser = nil
		activity.DoneUser = nil
	case 157:
		inProgressDate = helpers.ToSQLDateTimeString(activity.InProgressDate)
		activity.OpenUser = nil
		activity.DoneUser = nil
	case 158:
		doneDate = helpers.ToSQLDateTimeString(activity.DoneDate)
		activity.OpenUser = nil
		activity.InProgressUser = nil
	}

	params := []interface{}{
		activity.Case.Id,
		activity.Case.Id,
		activity.ActivityProcess,
		activity.ActivityProcess,
		activity.ActivityCategory.Id,
		activity.ActivityCategory.Id,
		activity.ActivitySubject.Id,
		activity.ActivitySubject.Id,
		activity.Notes,
		activity.Notes,
		activity.ActivityStatus.Id,
		activity.ActivityStatus.Id,
		activity.OpenUser,
		activity.OpenUser,
		openDate,
		openDate,
		activity.InProgressUser,
		activity.InProgressUser,
		inProgressDate,
		inProgressDate,
		activity.DoneUser,
		activity.DoneUser,
		doneDate,
		doneDate,
		nil, // created by must be nil for patch
		nil, // created by must be nil for patch
		nil, // created date must be nil for patch
		nil, // created date must be nil for patch
		activity.Id,
	}

	_, err := db.ExecContext(ctx, query, params...)

	if err != nil {
		return entities.Activity{}, err
	}

	return activity, nil
}

/**
 * Activity Category
 */
func (repository *ActivityRepositoryImpl) ReadActivityCategories(ctx context.Context, tx *sql.Tx) ([]entities.ActivityCategoryMaster, error) {
	SQL := `
					SELECT 
						id, 
						name, 
						remark 
					FROM 
						activity_category_master 
					WHERE 
						is_deleted = 0
					`

	rows, err := tx.QueryContext(ctx, SQL)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	activityCategories := make([]entities.ActivityCategoryMaster, 0)

	for rows.Next() {
		activityCategory := entities.NewActivityCategoryMaster()

		err := rows.Scan(
			&activityCategory.Id,
			&activityCategory.Name,
			&activityCategory.Remark,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		activityCategories = append(activityCategories, *activityCategory)
	}

	return activityCategories, nil
}

func (repository *ActivityRepositoryImpl) ReadActivityCategoryById(ctx context.Context, db *sql.DB, activityCategoryId int) (entities.ActivityCategoryMaster, error) {
	query := `
					SELECT 
						id, 
						name, 
						remark 
					FROM 
						activity_category_master 
					WHERE 
						id = ?
					`

	params := []interface{}{
		activityCategoryId,
	}

	activityCategory := *entities.NewActivityCategoryMaster()

	err := db.QueryRowContext(ctx, query, params...).Scan(
		&activityCategory.Id,
		&activityCategory.Name,
		&activityCategory.Remark,
	)

	if err != nil {
		log.Println("Error executing query:", err)
		return *entities.NewActivityCategoryMaster(), err
	}

	return activityCategory, nil
}

/**
 * Activity Subject
 */
func (repository *ActivityRepositoryImpl) ReadActivitySubjects(ctx context.Context, tx *sql.Tx) ([]entities.ActivitySubjectMaster, error) {
	SQL := `
					SELECT 
						id, 
						name, 
						remark 
					FROM 
						activity_subject_master 
					WHERE 
						is_deleted = 0
					`

	rows, err := tx.QueryContext(ctx, SQL)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	activitySubjects := make([]entities.ActivitySubjectMaster, 0)

	for rows.Next() {
		activitySubject := entities.NewActivitySubjectMaster()

		err := rows.Scan(
			&activitySubject.Id,
			&activitySubject.Name,
			&activitySubject.Remark,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		activitySubjects = append(activitySubjects, *activitySubject)
	}

	return activitySubjects, nil
}

func (repository *ActivityRepositoryImpl) ReadActivitySubjectById(ctx context.Context, db *sql.DB, activitySubjectId int) (entities.ActivitySubjectMaster, error) {
	query := `
					SELECT 
						id, 
						name, 
						remark 
					FROM 
						activity_subject_master 
					WHERE 
						id = ?
					`

	params := []interface{}{
		activitySubjectId,
	}

	activitySubject := *entities.NewActivitySubjectMaster()

	err := db.QueryRowContext(ctx, query, params...).Scan(
		&activitySubject.Id,
		&activitySubject.Name,
		&activitySubject.Remark,
	)

	if err != nil {
		log.Println("Error executing query:", err)
		return *entities.NewActivitySubjectMaster(), err
	}

	return activitySubject, nil
}

/**
 * Activity Status
 */

func (repository *ActivityRepositoryImpl) ReadActivityStatuses(ctx context.Context, db *sql.DB) ([]entities.ActivityStatusMaster, error) {

	query := `
		SELECT 
			id AS 'Id', 
			name AS 'Name', 
			code AS 'Code', 
			group_name AS 'GroupName', 
			status_desc AS 'StatusDesc' 
		FROM 
			status
		WHERE
			group_name = 'activity_status'
	`

	rows, err := db.QueryContext(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var activityStatuses []entities.ActivityStatusMaster

	for rows.Next() {
		var activityStatus entities.ActivityStatusMaster

		err := rows.Scan(
			&activityStatus.Id,
			&activityStatus.Name,
			&activityStatus.Code,
			&activityStatus.GroupName,
			&activityStatus.StatusDesc,
		)

		if err != nil {
			return nil, err
		}

		activityStatuses = append(activityStatuses, activityStatus)
	}

	return activityStatuses, nil
}

func (repository *ActivityRepositoryImpl) ReadActivityStatusById(ctx context.Context, db *sql.DB, activityStatusId int) (entities.ActivityStatusMaster, error) {

	query := `
		SELECT 
			id AS 'Id', 
			name AS 'Name', 
			code AS 'Code', 
			group_name AS 'GroupName', 
			status_desc AS 'StatusDesc' 
		FROM 
			status
		WHERE
			id = ?
	`

	params := []interface{}{
		activityStatusId,
	}

	activityStatus := *entities.NewActivityStatusMaster()

	err := db.QueryRowContext(ctx, query, params...).Scan(
		&activityStatus.Id,
		&activityStatus.Name,
		&activityStatus.Code,
		&activityStatus.GroupName,
		&activityStatus.StatusDesc,
	)

	if err != nil {
		return *entities.NewActivityStatusMaster(), err
	}

	return activityStatus, nil
}

/**
 * Activity Remark
 */
func (repository *ActivityRepositoryImpl) ReadActivityRemarks(ctx context.Context, tx *sql.Tx, id int) ([]entities.ActivityRemark, error) {

	SQL := `
					SELECT 
						id, 
						activity_id, 
						caller, 
						caller_contact, 
						remark, 
						created_date, 
						created_by 
					FROM 
						activity_remark 
					WHERE 
						activity_id = ?
					`

	params := []interface{}{
		id, // activity id
	}

	rows, err := tx.QueryContext(ctx, SQL, params...)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	activityRemarks := make([]entities.ActivityRemark, 0)

	for rows.Next() {
		activityRemark := entities.NewActivityRemark()

		err := rows.Scan(
			&activityRemark.Id,
			&activityRemark.Activity.Id,
			&activityRemark.Caller,
			&activityRemark.CallerContact,
			&activityRemark.Remark,
			&activityRemark.CreatedDate,
			&activityRemark.CreatedBy,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		activityRemarks = append(activityRemarks, *activityRemark)
	}

	return activityRemarks, nil
}

func (repository *ActivityRepositoryImpl) ReadActivityRemarkById(ctx context.Context, db *sql.DB, id int) (entities.ActivityRemark, error) {
	SQL := `
					SELECT 
						id, 
						activity_id, 
						caller, 
						caller_contact, 
						remark, 
						created_date, 
						created_by 
					FROM 
						activity_remark 
					WHERE 
						id = ?
					`

	params := []interface{}{
		id, // activity id
	}

	activityRemark := *entities.NewActivityRemark()

	err := db.QueryRowContext(ctx, SQL, params...).Scan(
		&activityRemark.Id,
		&activityRemark.Activity.Id,
		&activityRemark.Caller,
		&activityRemark.CallerContact,
		&activityRemark.Remark,
		&activityRemark.CreatedDate,
		&activityRemark.CreatedBy,
	)

	if err != nil {
		log.Println("Error executing query:", err)
		return *entities.NewActivityRemark(), err
	}

	return activityRemark, nil
}

func (repository *ActivityRepositoryImpl) CreateActivityRemark(ctx context.Context, db *sql.DB, activityRemark entities.ActivityRemark) (entities.ActivityRemark, error) {

	SQL := `
					INSERT INTO [activity_remark] (
						[activity_id], [caller], [caller_contact], [remark], [created_date], [created_by]
					) 
					OUTPUT INSERTED.ID
					VALUES 
						(?, ?, ?, ?, ?, ?)
					`

	params := []interface{}{
		activityRemark.Activity.Id,
		activityRemark.Caller,
		activityRemark.CallerContact,
		activityRemark.Remark,
		helpers.ToSQLDateTimeString(activityRemark.CreatedDate),
		activityRemark.CreatedBy,
	}

	var insertedID int

	err := db.QueryRowContext(ctx, SQL, params...).Scan(&insertedID)

	if err != nil {
		return *entities.NewActivityRemark(), err
	}

	activityRemark.Id = insertedID

	return activityRemark, nil
}

/**
 * Document
 */
func (repository *ActivityRepositoryImpl) ReadActivityDocumentChecklistsByActivityId(ctx context.Context, tx *sql.Tx, activityId int) ([]entities.ActivityDocChecklist, error) {

	SQL := `
					SELECT
						adc.id,
						a.id AS activity_id,
						ds.id AS doc_section_id,
						ds.name AS doc_section_name,
						dc.id AS doc_category_id,
						dc.name AS doc_category_name,
						dt.id AS doc_type_id,
						dt.name AS doc_type_name,
						adc.is_marked,
						adc.created_date,
						adc.created_by,
						adc.marked_date,
						adc.marked_by
					FROM
						activity_doc_checklist adc
					JOIN activity a ON adc.activity_id = a.id
					JOIN doc_section_master ds ON adc.doc_section_id = ds.id
					JOIN doc_category_master dc ON adc.doc_category_id = dc.id
					JOIN doc_type_master dt ON adc.doc_type_id = dt.id
					WHERE
						adc.activity_id = ?
					`

	params := []interface{}{
		activityId, // activity id
	}

	rows, err := tx.QueryContext(ctx, SQL, params...)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	activityDocChecklists := make([]entities.ActivityDocChecklist, 0)

	for rows.Next() {
		activityDocChecklist := entities.NewActivityDocChecklist()

		err := rows.Scan(
			&activityDocChecklist.Id,
			&activityDocChecklist.Activity.Id,
			&activityDocChecklist.DocSection.Id,
			&activityDocChecklist.DocSection.Name,
			&activityDocChecklist.DocCategory.Id,
			&activityDocChecklist.DocCategory.Name,
			&activityDocChecklist.DocType.Id,
			&activityDocChecklist.DocType.Name,
			&activityDocChecklist.IsMarked,
			&activityDocChecklist.CreatedDate,
			&activityDocChecklist.CreatedBy,
			&activityDocChecklist.MarkedDate,
			&activityDocChecklist.MarkedBy,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}
		activityDocChecklists = append(activityDocChecklists, *activityDocChecklist)
	}

	return activityDocChecklists, nil
}

func (repository *ActivityRepositoryImpl) ReadDocumentChecklistById(ctx context.Context, db *sql.DB, id int) (entities.ActivityDocChecklist, error) {
	SQL := `
					SELECT
						adc.id,
						a.id AS activity_id,
						ds.id AS doc_section_id,
						ds.name AS doc_section_name,
						dc.id AS doc_category_id,
						dc.name AS doc_category_name,
						dt.id AS doc_type_id,
						dt.name AS doc_type_name,
						adc.is_marked,
						adc.created_date,
						adc.created_by,
						adc.marked_date,
						adc.marked_by
					FROM
						activity_doc_checklist adc
					LEFT JOIN activity a ON adc.activity_id = a.id
					LEFT JOIN doc_section_master ds ON adc.doc_section_id = ds.id
					LEFT JOIN doc_category_master dc ON adc.doc_category_id = dc.id
					LEFT JOIN doc_type_master dt ON adc.doc_type_id = dt.id
					WHERE
						adc.id = ?
					`

	params := []interface{}{
		id, // activity id
	}

	documentChecklist := *entities.NewActivityDocChecklist()

	err := db.QueryRowContext(ctx, SQL, params...).Scan(
		&documentChecklist.Id,
		&documentChecklist.Activity.Id,
		&documentChecklist.DocSection.Id,
		&documentChecklist.DocSection.Name,
		&documentChecklist.DocCategory.Id,
		&documentChecklist.DocCategory.Name,
		&documentChecklist.DocType.Id,
		&documentChecklist.DocType.Name,
		&documentChecklist.IsMarked,
		&documentChecklist.CreatedDate,
		&documentChecklist.CreatedBy,
		&documentChecklist.MarkedDate,
		&documentChecklist.MarkedBy,
	)

	if err != nil {
		return *entities.NewActivityDocChecklist(), err
	}

	return documentChecklist, nil
}

func (repository *ActivityRepositoryImpl) ReadDocumentChecklistByActivityId(ctx context.Context, db *sql.DB, activityId int) (entities.ActivityDocChecklist, error) {
	SQL := `
					SELECT
						adc.id,
						a.id AS activity_id,
						ds.id AS doc_section_id,
						ds.name AS doc_section_name,
						dc.id AS doc_category_id,
						dc.name AS doc_category_name,
						dt.id AS doc_type_id,
						dt.name AS doc_type_name,
						adc.is_marked,
						adc.created_date,
						adc.created_by,
						adc.marked_date,
						adc.marked_by
					FROM
						activity_doc_checklist adc
					LEFT JOIN activity a ON adc.activity_id = a.id
					LEFT JOIN doc_section_master ds ON adc.doc_section_id = ds.id
					LEFT JOIN doc_category_master dc ON adc.doc_category_id = dc.id
					LEFT JOIN doc_type_master dt ON adc.doc_type_id = dt.id
					WHERE
						adc.activity_id = ?
					`

	params := []interface{}{
		activityId, // activity id
	}

	documentChecklist := *entities.NewActivityDocChecklist()

	err := db.QueryRowContext(ctx, SQL, params...).Scan(
		&documentChecklist.Id,
		&documentChecklist.Activity.Id,
		&documentChecklist.DocSection.Id,
		&documentChecklist.DocSection.Name,
		&documentChecklist.DocCategory.Id,
		&documentChecklist.DocCategory.Name,
		&documentChecklist.DocType.Id,
		&documentChecklist.DocType.Name,
		&documentChecklist.IsMarked,
		&documentChecklist.CreatedDate,
		&documentChecklist.CreatedBy,
		&documentChecklist.MarkedDate,
		&documentChecklist.MarkedBy,
	)

	if err != nil {
		return *entities.NewActivityDocChecklist(), err
	}

	return documentChecklist, nil
}

func (repository *ActivityRepositoryImpl) CreateActivityDocumentChecklist(ctx context.Context, db *sql.DB, activityDocumentChecklist entities.ActivityDocChecklist) (entities.ActivityDocChecklist, error) {

	SQL := `
					INSERT INTO [activity_doc_checklist] (
						[activity_id], [doc_section_id], [doc_category_id], [doc_type_id], [is_marked], [created_date], [created_by], [marked_date], [marked_by]
					) 
					OUTPUT INSERTED.ID
					VALUES 
						(?, ?, ?, ?, ?, ?, ?, ?, ?)
					`

	params := []interface{}{
		activityDocumentChecklist.Activity.Id,
		helpers.SafeDereference(activityDocumentChecklist.DocSection.Id),
		helpers.SafeDereference(activityDocumentChecklist.DocCategory.Id),
		helpers.SafeDereference(activityDocumentChecklist.DocType.Id),
		helpers.SafeDereference(activityDocumentChecklist.IsMarked),
		helpers.SafeDate(activityDocumentChecklist.CreatedDate),
		helpers.SafeDereference(activityDocumentChecklist.CreatedBy),
		helpers.SafeDate(activityDocumentChecklist.MarkedDate),
		helpers.SafeDereference(activityDocumentChecklist.MarkedBy),
	}

	log.Println(helpers.BindParams(SQL, params))

	var insertedID int

	err := db.QueryRowContext(ctx, SQL, params...).Scan(&insertedID)

	if err != nil {
		return *entities.NewActivityDocChecklist(), err
	}

	activityDocumentChecklist.Id = insertedID

	return activityDocumentChecklist, nil
}

func (repository *ActivityRepositoryImpl) PatchActivityDocumentChecklist(ctx context.Context, db *sql.DB, activityDocumentChecklist entities.ActivityDocChecklist) (entities.ActivityDocChecklist, error) {

	SQL := `
					UPDATE activity_doc_checklist
					SET
						activity_id = CASE WHEN ? != 0 THEN ? ELSE activity_id END,
						doc_section_id = CASE WHEN ? != 0 THEN ? ELSE doc_section_id END,
						doc_category_id = CASE WHEN ? != 0 THEN ? ELSE doc_category_id END,
						doc_type_id = CASE WHEN ? != 0 THEN ? ELSE doc_type_id END,
						is_marked = CASE WHEN ? IS NOT NULL THEN ? ELSE NULL END,
						created_date = CASE WHEN ? IS NOT NULL THEN ? ELSE created_date END,
						created_by = CASE WHEN ? IS NOT NULL THEN ? ELSE created_by END,
						marked_date = CASE WHEN ? IS NOT NULL THEN ? ELSE NULL END,
						marked_by = CASE WHEN ? IS NOT NULL THEN ? ELSE NULL END
					WHERE
						id = ?
					`

	params := []interface{}{
		activityDocumentChecklist.Activity.Id,
		activityDocumentChecklist.Activity.Id,
		activityDocumentChecklist.DocSection.Id,
		activityDocumentChecklist.DocSection.Id,
		activityDocumentChecklist.DocCategory.Id,
		activityDocumentChecklist.DocCategory.Id,
		activityDocumentChecklist.DocType.Id,
		activityDocumentChecklist.DocType.Id,
		activityDocumentChecklist.IsMarked,
		activityDocumentChecklist.IsMarked,
		nil, // created date must be nil for patch
		nil, // created date must be nil for patch
		nil, // created by must be nil for patch
		nil, // created by must be nil for patch
		activityDocumentChecklist.MarkedDate,
		activityDocumentChecklist.MarkedDate,
		activityDocumentChecklist.MarkedBy,
		activityDocumentChecklist.MarkedBy,
		activityDocumentChecklist.Id,
	}

	_, err := db.ExecContext(ctx, SQL, params...)

	if err != nil {
		return *entities.NewActivityDocChecklist(), err
	}

	return activityDocumentChecklist, nil
}

func (repository *ActivityRepositoryImpl) ReadActivityDocChecklistSec(ctx context.Context, db *sql.DB, dto models.DTO, activityId int) (*[]models.DTO, error) {
	log.Println("Activity repository, ReadActivityDocChecklistSec method")

	query := `
			SELECT act.[id], act.[case_id], act.[activity_process],
                                acm.[id], acm.[name], asm.[id], asm.[name],
                                act.[notes], stat.[Id], stat.[name],
                                acr.[id], acr.[caller], acr.[caller_contact],
                                acr.[remark], acr.[created_by], acr.[created_date],
                                dsm.[id], dsm.[name], dcm.[id], dcm.[name],
                                dtm.[id], dtm.[name], adc.[id], adc.[is_marked],
                                adc.[created_by], adc.[created_date],
                                adc.[marked_by], adc.[marked_date]
                        FROM activity act
                        JOIN activity_category_master acm ON acm.[id] = act.[activity_category_id]
                        JOIN activity_subject_master  asm ON asm.[id] = act.[activity_subject_id]
                        JOIN status stat ON stat.[Id] = act.[activity_status_id]
                        JOIN activity_remark acr ON acr.[activity_id] = act.[id]
                        LEFT JOIN activity_doc_checklist adc ON adc.[activity_id] = act.[id]
                        LEFT JOIN doc_section_master dsm ON dsm.id = adc.doc_section_id
                        LEFT JOIN doc_category_master dcm ON dcm.id = adc.doc_category_id
                        LEFT JOIN doc_type_master dtm ON dtm.id = adc.doc_type_id
                        WHERE act.[id] = ?;
			`

	log.Printf("Query: %s\n", query)
	log.Printf("Params: %+v\n", activityId)

	rows, err := db.QueryContext(ctx, query, activityId)
	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}
	defer rows.Close()

	var result []models.DTO

	for rows.Next() {
		activityDocSection := models.NewDTO()

		var (
			docSectionId, docCategoryId, docTypeId, checklistId               sql.NullInt64
			docSectionName, docCategoryName, docTypeName, createdBy, markedBy sql.NullString
			createdDate, markedDate                                           sql.NullTime
		)

		err := rows.Scan(
			&activityDocSection.Activity.Id,
			&activityDocSection.Activity.CaseId,
			&activityDocSection.Activity.ActivityProcess,
			&activityDocSection.ActivityCategory.Id,
			&activityDocSection.ActivityCategory.Name,
			&activityDocSection.ActivitySubject.Id,
			&activityDocSection.ActivitySubject.Name,
			&activityDocSection.Activity.Notes,
			&activityDocSection.Status.Id,
			&activityDocSection.Status.Name,
			&activityDocSection.ActivityRemark.Id,
			&activityDocSection.ActivityRemark.Caller,
			&activityDocSection.ActivityRemark.CallerContact,
			&activityDocSection.ActivityRemark.Remark,
			&activityDocSection.ActivityRemark.CreatedBy,
			&activityDocSection.ActivityRemark.CreatedDate,
			&docSectionId, &docSectionName,
			&docCategoryId, &docCategoryName,
			&docTypeId, &docTypeName,
			&checklistId, &activityDocSection.ActivityDocChecklist.IsMarked,
			&createdBy, &createdDate,
			&markedBy, &markedDate,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		if docSectionId.Valid {
			temp := int(docSectionId.Int64)
			activityDocSection.DocSection.Id = &temp
		} else {
			activityDocSection.DocSection.Id = nil
		}

		if docSectionName.Valid {
			activityDocSection.DocSection.Name = &docSectionName.String
		} else {
			activityDocSection.DocSection.Name = nil
		}

		if docCategoryId.Valid {
			temp := int(docCategoryId.Int64)
			activityDocSection.DocCategory.Id = &temp
		} else {
			activityDocSection.DocCategory.Id = nil
		}

		if docCategoryName.Valid {
			activityDocSection.DocCategory.Name = &docCategoryName.String
		} else {
			activityDocSection.DocCategory.Name = nil
		}

		if docTypeId.Valid {
			temp := int(docTypeId.Int64)
			activityDocSection.DocType.Id = &temp
		} else {
			activityDocSection.DocType.Id = nil
		}

		if docTypeName.Valid {
			activityDocSection.DocType.Name = &docTypeName.String
		} else {
			activityDocSection.DocType.Name = nil
		}
		if checklistId.Valid {
			activityDocSection.ActivityDocChecklist.Id = int(checklistId.Int64)
		} else {
			activityDocSection.ActivityDocChecklist.Id = 0 // atau nilai default lain
		}

		if createdBy.Valid {
			activityDocSection.ActivityDocChecklist.CreatedBy = &createdBy.String
		} else {
			activityDocSection.ActivityDocChecklist.CreatedBy = nil
		}

		if createdDate.Valid {
			activityDocSection.ActivityDocChecklist.CreatedDate = &createdDate.Time
		} else {
			activityDocSection.ActivityDocChecklist.CreatedDate = nil
		}

		if markedBy.Valid {
			activityDocSection.ActivityDocChecklist.MarkedBy = &markedBy.String
		} else {
			activityDocSection.ActivityDocChecklist.MarkedBy = nil
		}

		if markedDate.Valid {
			activityDocSection.ActivityDocChecklist.MarkedDate = &markedDate.Time
		} else {
			activityDocSection.ActivityDocChecklist.MarkedDate = nil
		}

		result = append(result, *activityDocSection)
	}

	if err := rows.Err(); err != nil {
		log.Println("Error during rows iteration:", err)
		return nil, err
	}

	return &result, nil
}
