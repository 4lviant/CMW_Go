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

type DocumentRepository interface {
	ReadDocSections(ctx context.Context, tx *sql.Tx) ([]entities.DocSectionMaster, error)
	ReadDocSectionById(ctx context.Context, db *sql.DB, docSectionId int) (entities.DocSectionMaster, error)
	ReadDocCategories(ctx context.Context, tx *sql.Tx) ([]entities.DocCategoryMaster, error)
	ReadDocCategoryById(ctx context.Context, db *sql.DB, docCategoryId int) (entities.DocCategoryMaster, error)
	ReadDocTypes(ctx context.Context, tx *sql.Tx) ([]entities.DocTypeMaster, error)
	ReadDocTypeById(ctx context.Context, db *sql.DB, docTypeId int) (entities.DocTypeMaster, error)
	ReadDocChecklistByCaseId(ctx context.Context, db *sql.DB, caseId int) ([]models.DTO, error)
	PutMarkedDocument(ctx context.Context, tx *sql.Tx, docChecklistId int, putMarkedDocumentRequest requests.PutMarkedDocument) (entities.ActivityDocChecklist, error)
	ReadDocChecklistById(ctx context.Context, tx *sql.Tx, docChecklistId int) (entities.ActivityDocChecklist, error)

	// GetDocSections(ctx context.Context, tx *sql.Tx) ([]entities.DocSection, error)
	// GetDocCategories(ctx context.Context, tx *sql.Tx) ([]entities.DocCategory, error)
	// GetDocTypes(ctx context.Context, tx *sql.Tx) ([]entities.DocType, error)
}

type DocumentRepositoryImpl struct {
}

func NewDocumentRepository() DocumentRepository {
	return &DocumentRepositoryImpl{}
}

func (repository *DocumentRepositoryImpl) ReadDocSections(ctx context.Context, tx *sql.Tx) ([]entities.DocSectionMaster, error) {
	SQL := "SELECT id, name, remark FROM doc_section_master WHERE is_deleted = 0"

	rows, err := tx.QueryContext(ctx, SQL)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	docSections := make([]entities.DocSectionMaster, 0)

	for rows.Next() {
		docSection := *entities.NewDocSectionMaster()

		err := rows.Scan(
			&docSection.Id,
			&docSection.Name,
			&docSection.Remark,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		docSections = append(docSections, docSection)
	}

	return docSections, nil
}

func (repository *DocumentRepositoryImpl) ReadDocSectionById(ctx context.Context, db *sql.DB, docSectionId int) (entities.DocSectionMaster, error) {
	SQL := "SELECT id, name, remark FROM doc_section_master WHERE id = ? AND is_deleted = 0"

	row := db.QueryRowContext(ctx, SQL, docSectionId)

	docSection := *entities.NewDocSectionMaster()

	err := row.Scan(
		&docSection.Id,
		&docSection.Name,
		&docSection.Remark,
	)

	if err != nil {
		log.Println("Error scanning row:", err)
		return *entities.NewDocSectionMaster(), err
	}

	return docSection, nil
}

func (repository *DocumentRepositoryImpl) ReadDocCategories(ctx context.Context, tx *sql.Tx) ([]entities.DocCategoryMaster, error) {
	SQL := "SELECT id, name, remark FROM doc_category_master WHERE is_deleted = 0"

	rows, err := tx.QueryContext(ctx, SQL)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	docCategories := make([]entities.DocCategoryMaster, 0)

	for rows.Next() {
		docCategory := *entities.NewDocCategoryMaster()

		err := rows.Scan(&docCategory.Id, &docCategory.Name, &docCategory.Remark)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		docCategories = append(docCategories, docCategory)
	}

	return docCategories, nil
}

func (repository *DocumentRepositoryImpl) ReadDocCategoryById(ctx context.Context, db *sql.DB, docCategoryId int) (entities.DocCategoryMaster, error) {
	SQL := "SELECT id, name, remark FROM doc_category_master WHERE id = ? AND is_deleted = 0"

	row := db.QueryRowContext(ctx, SQL, docCategoryId)

	docCategory := *entities.NewDocCategoryMaster()

	err := row.Scan(
		&docCategory.Id,
		&docCategory.Name,
		&docCategory.Remark,
	)

	if err != nil {
		log.Println("Error scanning row:", err)
		return *entities.NewDocCategoryMaster(), err
	}

	return docCategory, nil
}

func (repository *DocumentRepositoryImpl) ReadDocTypes(ctx context.Context, tx *sql.Tx) ([]entities.DocTypeMaster, error) {
	SQL := "SELECT id, name, remark, created_date, created_by, is_deleted FROM doc_type_master WHERE is_deleted = 0"

	rows, err := tx.QueryContext(ctx, SQL)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	docTypes := make([]entities.DocTypeMaster, 0)

	for rows.Next() {
		docType := *entities.NewDocTypeMaster()

		err := rows.Scan(
			&docType.Id,
			&docType.Name,
			&docType.Remark,
			&docType.CreatedDate,
			&docType.CreatedBy,
			&docType.IsDeleted,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		docTypes = append(docTypes, docType)
	}

	return docTypes, nil
}

func (repository *DocumentRepositoryImpl) ReadDocTypeById(ctx context.Context, db *sql.DB, docTypeId int) (entities.DocTypeMaster, error) {
	SQL := "SELECT id, name, remark, created_date, created_by, is_deleted FROM doc_type_master WHERE id = ? AND is_deleted = 0"

	row := db.QueryRowContext(ctx, SQL, docTypeId)

	docType := *entities.NewDocTypeMaster()

	err := row.Scan(
		&docType.Id,
		&docType.Name,
		&docType.Remark,
		&docType.CreatedDate,
		&docType.CreatedBy,
		&docType.IsDeleted,
	)

	if err != nil {
		log.Println("Error scanning row:", err)
		return *entities.NewDocTypeMaster(), err
	}

	return docType, nil
}

func (repository *DocumentRepositoryImpl) ReadDocChecklistByCaseId(ctx context.Context, db *sql.DB, caseId int) ([]models.DTO, error) {
	log.Printf("Document Repository, ReadDocChecklistByCaseId")

	SQL := `
		SELECT DISTINCT
			c.id 'caseId',
			adc.id 'idDocChecklist',
			adc.is_marked 'isMarked',
			dsm.id 'idSection',
			dsm.name 'sectionProcess',
			dcm.id 'idCategory',
			dcm.name 'categoryDocument',
			dtm.id 'idType',
			dtm.name 'documentType',
			ac.id 'idActivity',
			ac.activity_status_id 'idActivityStatus',
			stat.name 'statusActivity',
			adc.created_by 'createdBy',
			adc.created_date 'createdDate',
			adc.marked_by 'markedBy',
			adc.marked_date 'markedDate'
		FROM activity_doc_checklist adc
		INNER JOIN activity ac ON ac.id = adc.activity_id
		INNER JOIN cases c ON c.id = ac.case_id
		INNER JOIN doc_section_master dsm ON dsm.id = adc.doc_section_id
		INNER JOIN doc_category_master dcm ON dcm.id = adc.doc_category_id
		INNER JOIN doc_type_master dtm ON dtm.id = adc.doc_type_id
		INNER JOIN status stat ON stat.id = ac.activity_status_id
		WHERE ac.case_id = ?
	`

	log.Printf("Query: %s\n", SQL)
	log.Printf("Case ID: %d\n", caseId)
	rows, err := db.QueryContext(ctx, SQL, caseId)
	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}
	defer rows.Close()

	docChecklists := make([]models.DTO, 0)

	for rows.Next() {
		docChecklist := models.NewDTO()

		err := rows.Scan(
			&docChecklist.Case.Id,
			&docChecklist.ActivityDocChecklist.Id,
			&docChecklist.ActivityDocChecklist.IsMarked,
			&docChecklist.DocSection.Id,
			&docChecklist.DocSection.Name,
			&docChecklist.DocCategory.Id,
			&docChecklist.DocCategory.Name,
			&docChecklist.DocType.Id,
			&docChecklist.DocType.Name,
			&docChecklist.Activity.Id,
			&docChecklist.Activity.ActivityStatusId,
			&docChecklist.Status.Name,
			&docChecklist.ActivityDocChecklist.CreatedBy,
			&docChecklist.ActivityDocChecklist.CreatedDate,
			&docChecklist.ActivityDocChecklist.MarkedBy,
			&docChecklist.ActivityDocChecklist.MarkedDate,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		docChecklists = append(docChecklists, *docChecklist)
	}

	if err := rows.Err(); err != nil {
		log.Println("Error during rows iteration:", err)
		return nil, err
	}

	return docChecklists, nil
}

func (repository *DocumentRepositoryImpl) PutMarkedDocument(ctx context.Context, tx *sql.Tx, docChecklistId int, putMarkedDocumentRequest requests.PutMarkedDocument) (entities.ActivityDocChecklist, error) {
	log.Printf("Document Repository, PutMarkedDocument")

	query := `
	UPDATE activity_doc_checklist
	SET 
		is_marked = ?, 
		marked_by = ?, --byToken
		marked_date = ? -- hardCode UI
	WHERE id = ?
	`

	params := []interface{}{
		putMarkedDocumentRequest.IsMarked,
		putMarkedDocumentRequest.MarkedBy,
		putMarkedDocumentRequest.MarkedDate,
		docChecklistId,
	}

	log.Println("Query with params filled:", helpers.BindParams(query, params))

	_, err := tx.ExecContext(ctx, query, params...)

	if err != nil {
		log.Println("Error executing query:", err)
		return *entities.NewActivityDocChecklist(), err
	}

	return *entities.NewActivityDocChecklist(), nil
}

func (repository *DocumentRepositoryImpl) ReadDocChecklistById(ctx context.Context, tx *sql.Tx, docChecklistId int) (entities.ActivityDocChecklist, error) {
	log.Printf("Document Repository, ReadDocChecklistById")

	SQL := `
		SELECT 
			id 'idDocChecklist',
			is_marked 'isMarked',
			marked_by 'markedBy',
			marked_date 'markedDate'
		FROM activity_doc_checklist
		WHERE id = ?
	`

	log.Printf("Query: %s\n", SQL)
	log.Printf("Doc Checklist ID: %d\n", docChecklistId)
	row := tx.QueryRowContext(ctx, SQL, docChecklistId)

	docChecklist := *entities.NewActivityDocChecklist()

	err := row.Scan(
		&docChecklist.Id,
		&docChecklist.IsMarked,
		&docChecklist.MarkedBy,
		&docChecklist.MarkedDate,
	)

	if err != nil {
		log.Println("Error scanning row:", err)
		return *entities.NewActivityDocChecklist(), err
	}

	return docChecklist, nil
}
