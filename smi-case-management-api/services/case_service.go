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

type CaseService interface {
	ReadCaseById(ctx context.Context, caseId int) (models.DTO, error)
	ReadCasesDetailByCaseId(ctx context.Context, caseId int) ([]models.DTO, error)
	IsCaseExist(ctx context.Context, caseId int) (bool, error)
	SearchCases(ctx context.Context, searchCasesRequest models.DTO) ([]models.DTO, error)
	ReadPreAdmission(ctx context.Context, request models.DTO) (models.DTO, error)
	PostPreAdmission(ctx context.Context, request requests.PostPreAdmission) (entities.Case, error)
	PutPreAdmission(ctx context.Context, caseId int, request requests.PutPreAdmission) (entities.Case, error)
	PatchPreDiagnose(ctx context.Context, patchPreDiagnoseRequest models.DTO) (models.DTO, error)
	PutStatusApproval(ctx context.Context, putStatusApprovalRequest models.DTO) (models.DTO, error)
	ReadCaseSummary(ctx context.Context, caseId int, beneficiaryId int) (*models.DTO_CaseSummary, error)
	ReadCurrentStatusCase(ctx context.Context, id int) ([]models.DTO, error)
	ReadBillingCaseInfomationByCaseId(ctx context.Context, requestDTO models.DTO) ([]*models.DTO, error)
}

type CaseServiceImpl struct {
	CaseRepository repositories.CaseRepository
	DB             *sql.DB
}

func NewCaseService(caseRepository repositories.CaseRepository, DB *sql.DB) CaseService {
	return &CaseServiceImpl{
		CaseRepository: caseRepository,
		DB:             DB,
	}
}

func (service *CaseServiceImpl) ReadCaseById(ctx context.Context, caseId int) (models.DTO, error) {
	readCaseByIdResponse, err := service.CaseRepository.ReadCaseById(ctx, service.DB, caseId)

	if err != nil {
		return *models.NewDTO(), err
	}

	response := *models.NewDTO()
	response.Case = readCaseByIdResponse

	return response, nil
}

func (service *CaseServiceImpl) ReadCasesDetailByCaseId(ctx context.Context, caseId int) ([]models.DTO, error) {
	readCasesDetailByCaseIdResponse, err := service.CaseRepository.ReadCasesDetailByCaseId(ctx, service.DB, caseId)

	if err != nil {
		return make([]models.DTO, 0), err
	}

	return readCasesDetailByCaseIdResponse, nil
}

func (service *CaseServiceImpl) IsCaseExist(ctx context.Context, caseId int) (bool, error) {
	_, err := service.CaseRepository.ReadCaseById(ctx, service.DB, caseId)

	if err != nil {
		return false, err
	}

	return true, nil
}

func (service *CaseServiceImpl) SearchCases(ctx context.Context, searchCasesRequest models.DTO) ([]models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return make([]models.DTO, 0), err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readCasesResponse, err := service.CaseRepository.ReadCases(ctx, tx, searchCasesRequest.Case)

	if err != nil {
		return make([]models.DTO, 0), err
	}

	response := make([]models.DTO, 0, len(readCasesResponse))

	for _, readCaseResponse := range readCasesResponse {
		dto := *models.NewDTO()
		dto.Case = readCaseResponse
		response = append(response, dto)
	}

	return response, nil
}

func (service *CaseServiceImpl) ReadPreAdmission(ctx context.Context, request models.DTO) (models.DTO, error) {
	readPreAdmissionResponse, err := service.CaseRepository.ReadPreAdmission(ctx, service.DB, request)

	if err != nil {
		return *models.NewDTO(), err
	}

	return readPreAdmissionResponse, nil
}

func (service *CaseServiceImpl) PostPreAdmission(ctx context.Context, request requests.PostPreAdmission) (entities.Case, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return entities.Case{}, err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	postPreAdmission, err := service.CaseRepository.PostPreAdmission(ctx, tx, request)
	if err != nil {
		return *entities.NewCase(), err
	}

	postPreAdmission, err = service.CaseRepository.ReadPreAdmissionByCaseId(ctx, tx, postPreAdmission.Id)
	if err != nil {
		return *entities.NewCase(), err
	}

	return postPreAdmission, nil
}

func (service *CaseServiceImpl) PutPreAdmission(ctx context.Context, caseId int, request requests.PutPreAdmission) (entities.Case, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return entities.Case{}, err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	putPreAdmission, err := service.CaseRepository.PutPreAdmission(ctx, tx, caseId, request)
	if err != nil {
		return *entities.NewCase(), err
	}

	putPreAdmission, err = service.CaseRepository.ReadPreAdmissionByCaseId(ctx, tx, caseId)
	if err != nil {
		return *entities.NewCase(), err
	}

	return putPreAdmission, nil
}

func (service *CaseServiceImpl) PatchPreDiagnose(ctx context.Context, request models.DTO) (models.DTO, error) {
	// tx, err := service.DB.BeginTx(ctx, nil)

	// if err != nil {
	// 	return *models.NewDTO(), err
	// }

	// defer helpers.CommitOrRollbackTransaction(tx)

	_, err := service.CaseRepository.PatchPreDiagnose(ctx, service.DB, request.Case)
	if err != nil {
		return *models.NewDTO(), err
	}

	caseObject, err := service.CaseRepository.ReadCaseById(ctx, service.DB, request.Case.Id)
	if err != nil {
		return *models.NewDTO(), err
	}

	response := *models.NewDTO()
	response.Case = caseObject

	return response, nil
}

func (service *CaseServiceImpl) PutStatusApproval(ctx context.Context, request models.DTO) (models.DTO, error) {
	isUpdateStatusApprovalSuccess, err := service.CaseRepository.UpdateStatusApproval(ctx, service.DB, request.Case)
	if !isUpdateStatusApprovalSuccess || err != nil {
		return *models.NewDTO(), err
	}

	caseEntity, err := service.CaseRepository.ReadCaseById(ctx, service.DB, request.Case.Id)
	if err != nil {
		return *models.NewDTO(), err
	}

	response := *models.NewDTO()
	response.Case = caseEntity

	return response, nil
}

func (service *CaseServiceImpl) ReadCaseSummary(ctx context.Context, caseId int, beneficiaryId int) (*models.DTO_CaseSummary, error) {
	readCaseSummaryResponse, err := service.CaseRepository.ReadCaseSummary(ctx, service.DB, caseId, beneficiaryId)
	if err != nil {
		return nil, err
	}

	if readCaseSummaryResponse == nil {
		log.Println("Read case summary response is nil")
		return nil, nil
	}

	return readCaseSummaryResponse, nil
}

func (service *CaseServiceImpl) ReadCurrentStatusCase(ctx context.Context, caseId int) ([]models.DTO, error) {
	readCurrentStatusCaseResponse, err := service.CaseRepository.ReadCurrentStatusCase(ctx, service.DB, models.DTO{}, caseId)
	if err != nil {
		return nil, err
	}

	if readCurrentStatusCaseResponse == nil {
		log.Println("Read Current Status response is nil")
		return nil, nil
	}

	return readCurrentStatusCaseResponse, nil
}
func (service *CaseServiceImpl) ReadBillingCaseInfomationByCaseId(ctx context.Context, requestDTO models.DTO) ([]*models.DTO, error) {
	readBillingCaseInformationByCaseIdResponse, err := service.CaseRepository.ReadBillingCaseInformationByCaseId(ctx, service.DB, requestDTO)
	if err != nil {
		return nil, err
	}
	return readBillingCaseInformationByCaseIdResponse, nil
}
