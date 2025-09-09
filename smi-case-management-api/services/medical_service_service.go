package services

import (
	"context"
	"database/sql"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/repositories"
)

type MedicalServiceService interface {
	ReadMedicalServicesWithPlanByBeneficiaryId(ctx context.Context, requestDto models.DTO) ([]models.DTO, error)
}

type MedicalServiceServiceImpl struct {
	MedicalServiceRepository repositories.MedicalServiceRepository
	DB                       *sql.DB
}

func NewMedicalServiceService(medicalServiceRepository repositories.MedicalServiceRepository, DB *sql.DB) MedicalServiceService {
	return &MedicalServiceServiceImpl{
		MedicalServiceRepository: medicalServiceRepository,
		DB:                       DB,
	}
}

func (service *MedicalServiceServiceImpl) ReadMedicalServicesWithPlanByBeneficiaryId(ctx context.Context, requestDto models.DTO) ([]models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return make([]models.DTO, 0), err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readMedicalServicesResponseDto, err := service.MedicalServiceRepository.ReadMedicalServicesWithPlanByBeneficiaryId(ctx, tx, requestDto)

	if err != nil {
		return make([]models.DTO, 0), err
	}

	return readMedicalServicesResponseDto, nil

	// response := make([]models.DTO, 0, len(readMedicalServicesResponseDto))

	// for _, readMedicalServiceResponseDto := range readMedicalServicesResponseDto {
	// 	dto := *models.NewDTO()
	// 	dto.MedicalService = readMedicalServiceResponse
	// 	response = append(response, dto)
	// }

	// return response, nil
}
