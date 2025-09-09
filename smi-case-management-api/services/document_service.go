package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/repositories"
)

type DocumentService interface {
	ReadDocSections(ctx context.Context) ([]models.DTO, error)
	ReadDocCategories(ctx context.Context) ([]models.DTO, error)
	ReadDocCategoryById(ctx context.Context, docCategoryId int) (models.DTO, error)
	ReadDocTypes(ctx context.Context) ([]models.DTO, error)
	IsDocCategoryExist(ctx context.Context, docCategoryId int) (bool, error)
	IsDocSectionExist(ctx context.Context, docSectionId int) (bool, error)
	IsDocTypeExist(ctx context.Context, docTypeId int) (bool, error)
	ReadDocChecklistByCaseId(ctx context.Context, caseId int) ([]models.DTO, error)
	PutMarkedDocument(ctx context.Context, docChecklistId int, putMarkedDocumentRequest requests.PutMarkedDocument) (entities.ActivityDocChecklist, error)

	// GetDocSections(ctx context.Context) ([]responses.DocSectionResponse, error)
	// GetDocCategories(ctx context.Context) ([]responses.DocCategoryResponse, error)
	// GetDocTypes(ctx context.Context) ([]responses.DocTypeResponse, error)
}

type DocumentServiceImpl struct {
	DocumentRepository repositories.DocumentRepository
	DB                 *sql.DB
}

func NewDocumentService(documentRepository repositories.DocumentRepository, DB *sql.DB) DocumentService {
	return &DocumentServiceImpl{
		DocumentRepository: documentRepository,
		DB:                 DB,
	}
}

func (service *DocumentServiceImpl) ReadDocSections(ctx context.Context) ([]models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readDocSectionsResponse, err := service.DocumentRepository.ReadDocSections(ctx, tx)

	if err != nil {
		return nil, err
	}

	response := make([]models.DTO, 0, len(readDocSectionsResponse))

	for _, readDocSectionResponse := range readDocSectionsResponse {
		dto := *models.NewDTO()
		dto.DocSection = readDocSectionResponse
		response = append(response, dto)
	}

	return response, nil
}

func (service *DocumentServiceImpl) ReadDocCategories(ctx context.Context) ([]models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readDocCategoriesResponse, err := service.DocumentRepository.ReadDocCategories(ctx, tx)

	if err != nil {
		return nil, err
	}

	response := make([]models.DTO, 0, len(readDocCategoriesResponse))

	for _, readDocCategoryResponse := range readDocCategoriesResponse {
		dto := *models.NewDTO()
		dto.DocCategory = readDocCategoryResponse
		response = append(response, dto)
	}

	return response, nil
}

func (service *DocumentServiceImpl) ReadDocCategoryById(ctx context.Context, docCategoryId int) (models.DTO, error) {
	readDocCategoryByIdResponse, err := service.DocumentRepository.ReadDocCategoryById(ctx, service.DB, docCategoryId)

	if err != nil {
		return *models.NewDTO(), err
	}

	response := *models.NewDTO()
	response.DocCategory = readDocCategoryByIdResponse

	return response, nil
}

func (service *DocumentServiceImpl) ReadDocTypes(ctx context.Context) ([]models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readDocTypesResponse, err := service.DocumentRepository.ReadDocTypes(ctx, tx)

	if err != nil {
		return nil, err
	}

	response := make([]models.DTO, 0, len(readDocTypesResponse))

	for _, readDocTypeResponse := range readDocTypesResponse {
		dto := *models.NewDTO()
		dto.DocType = readDocTypeResponse
		response = append(response, dto)
	}

	return response, nil
}

func (service *DocumentServiceImpl) IsDocCategoryExist(ctx context.Context, docCategoryId int) (bool, error) {
	_, err := service.DocumentRepository.ReadDocCategoryById(ctx, service.DB, docCategoryId)

	if err != nil {
		return false, err
	}

	return true, nil
}

func (service *DocumentServiceImpl) IsDocSectionExist(ctx context.Context, docSectionId int) (bool, error) {
	_, err := service.DocumentRepository.ReadDocSectionById(ctx, service.DB, docSectionId)

	if err != nil {
		return false, err
	}

	return true, nil
}

func (service *DocumentServiceImpl) IsDocTypeExist(ctx context.Context, docTypeId int) (bool, error) {
	_, err := service.DocumentRepository.ReadDocTypeById(ctx, service.DB, docTypeId)

	if err != nil {
		return false, err
	}

	return true, nil
}

func (service *DocumentServiceImpl) ReadDocChecklistByCaseId(ctx context.Context, caseId int) ([]models.DTO, error) {
	log.Printf("Document service, ReadDocChecklistByCaseId method")

	readDocChecklistByCaseIdResponse, err := service.DocumentRepository.ReadDocChecklistByCaseId(ctx, service.DB, caseId)

	if err != nil {
		return nil, err
	}

	if readDocChecklistByCaseIdResponse == nil {
		log.Println("Read doc checklist by case id response is nil")
		return nil, nil
	}

	return readDocChecklistByCaseIdResponse, nil
}

func (service *DocumentServiceImpl) PutMarkedDocument(ctx context.Context, docChecklistId int, putMarkedDocumentRequest requests.PutMarkedDocument) (entities.ActivityDocChecklist, error) {
	log.Printf("Document service, PutMarkedDocument method")

	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return *entities.NewActivityDocChecklist(), err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	putMarkedDocument, err := service.DocumentRepository.PutMarkedDocument(ctx, tx, docChecklistId, putMarkedDocumentRequest)
	if err != nil {
		return *entities.NewActivityDocChecklist(), err
	}

	putMarkedDocument, err = service.DocumentRepository.ReadDocChecklistById(ctx, tx, docChecklistId)
	if err != nil {
		return *entities.NewActivityDocChecklist(), err
	}

	return putMarkedDocument, nil
}
