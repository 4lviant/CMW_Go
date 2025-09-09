package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/repositories"
)

type ClaimService interface {
	ReadClaimTypeList(ctx context.Context) (*[]entities.ClaimType, error)
	ReadBillingClaimDetailByCaseId(ctx context.Context, requestDTO models.DTO) ([]*models.DTO, error)
}

type ClaimServiceImpl struct {
	ClaimRepository repositories.ClaimRepository
	DB              *sql.DB
}

func NewClaimService(claimRepository repositories.ClaimRepository, db *sql.DB) ClaimService {
	return &ClaimServiceImpl{
		ClaimRepository: claimRepository,
		DB:              db,
	}
}

func (service *ClaimServiceImpl) ReadClaimTypeList(ctx context.Context) (*[]entities.ClaimType, error) {
	log.Println("Claim service, ReadClaimTypeList method")

	readClaimTypeListResponse, err := service.ClaimRepository.ReadClaimTypeList(ctx, service.DB)
	if err != nil {
		return nil, err
	}

	if readClaimTypeListResponse == nil {
		log.Println("Read claim type list response is nil")
		return nil, nil
	}

	return readClaimTypeListResponse, nil
}

func (service *ClaimServiceImpl) ReadBillingClaimDetailByCaseId(ctx context.Context, requestDTO models.DTO) ([]*models.DTO, error) {
	readBillingClaimDetailByCaseIdResponse, err := service.ClaimRepository.ReadBillingClaimDetailByCaseId(ctx, service.DB, requestDTO)
	if err != nil {
		return nil, err
	}

	// if need to do some transformation, do it here

	return readBillingClaimDetailByCaseIdResponse, nil
}
