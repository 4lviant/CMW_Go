package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/repositories"
)

type ProviderService interface {
	ReadProviderList(ctx context.Context, beneficiaryId *int) (*[]entities.Provider, error)
}

type ProviderServiceImpl struct {
	ProviderRepository repositories.ProviderRepository
	DB                 *sql.DB
}

func NewProviderService(providerRepository repositories.ProviderRepository, db *sql.DB) ProviderService {
	return &ProviderServiceImpl{
		ProviderRepository: providerRepository,
		DB:                 db,
	}
}

func (service *ProviderServiceImpl) ReadProviderList(ctx context.Context, beneficiaryId *int) (*[]entities.Provider, error) {
	readProviderListResponse, err := service.ProviderRepository.ReadProviderList(ctx, service.DB, beneficiaryId)
	if err != nil {
		return nil, err
	}

	if readProviderListResponse == nil {
		log.Println("Read provider list response is nil")
		return nil, nil
	}

	return readProviderListResponse, nil
}
