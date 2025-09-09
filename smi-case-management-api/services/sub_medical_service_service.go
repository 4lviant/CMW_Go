package services

import (
	"context"
	"database/sql"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/repositories"
)

type SubMedicalServiceService interface {
	ReadSubMedicalServicesByBeneficiaryId(ctx context.Context, requestDto models.DTO) ([]models.DTO, error)
}

type SubMedicalServiceServiceImpl struct {
	SubMedicalServiceRepository repositories.SubMedicalServiceRepository
	DB                          *sql.DB
}

func NewSubMedicalServiceService(subMedicalServiceRepository repositories.SubMedicalServiceRepository, DB *sql.DB) SubMedicalServiceService {
	return &SubMedicalServiceServiceImpl{
		SubMedicalServiceRepository: subMedicalServiceRepository,
		DB:                          DB,
	}
}

func (service *SubMedicalServiceServiceImpl) ReadSubMedicalServicesByBeneficiaryId(ctx context.Context, requestDto models.DTO) ([]models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return make([]models.DTO, 0), err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readSubMedicalServicesResponse, err := service.SubMedicalServiceRepository.ReadSubMedicalServicesByMedicalServiceId(ctx, tx, requestDto)

	if err != nil {
		return make([]models.DTO, 0), err
	}

	response := make([]models.DTO, 0, len(readSubMedicalServicesResponse))

	for _, readSubMedicalServiceResponse := range readSubMedicalServicesResponse {
		dto := *models.NewDTO()
		dto.SubMedicalService = readSubMedicalServiceResponse
		response = append(response, dto)
	}

	return response, nil
}
