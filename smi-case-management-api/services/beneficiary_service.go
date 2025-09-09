package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models"
	"smi-case-management-api/repositories"
)

type BeneficiaryService interface {
	ReadMemberInformation(ctx context.Context, id int) (*[]models.DTO, error)
}

type BeneficiaryServiceImpl struct {
	BeneficiaryRepository repositories.BeneficiaryRepository
	DB                    *sql.DB
}

func NewBeneficiaryService(beneficiaryRepository repositories.BeneficiaryRepository, db *sql.DB) BeneficiaryService {
	return &BeneficiaryServiceImpl{
		BeneficiaryRepository: beneficiaryRepository,
		DB:                    db,
	}
}

func (service *BeneficiaryServiceImpl) ReadMemberInformation(ctx context.Context, beneficiaryId int) (*[]models.DTO, error) {
	readMemberInformationResponse, err := service.BeneficiaryRepository.ReadMemberInformation(ctx, service.DB, models.DTO{}, beneficiaryId)
	if err != nil {
		return nil, err
	}

	if readMemberInformationResponse == nil {
		log.Println("Read member information response is nil")
		return nil, nil
	}

	return readMemberInformationResponse, nil
}
