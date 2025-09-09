package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/repositories"
)

type IcdService interface {
	ReadPreDiagnose(ctx context.Context, diagnoseCode string, diagnoseDesc string) (*[]entities.Icd, error)
}

type IcdServiceImpl struct {
	IcdRepository repositories.IcdRepository
	DB            *sql.DB
}

func NewIcdService(icdRepository repositories.IcdRepository, db *sql.DB) IcdService {
	return &IcdServiceImpl{
		IcdRepository: icdRepository,
		DB:            db,
	}
}

func (service *IcdServiceImpl) ReadPreDiagnose(ctx context.Context, diagnoseCode string, diagnoseDesc string) (*[]entities.Icd, error) {
	log.Println("ICD service, ReadPreDiagnose method")

	readPreDiagnoseResponse, err := service.IcdRepository.ReadPreDiagnose(ctx, service.DB, diagnoseCode, diagnoseDesc)
	if err != nil {
		return nil, err
	}

	if readPreDiagnoseResponse == nil {
		log.Println("Read pre diagnose response is nil")
		return nil, nil
	}

	return readPreDiagnoseResponse, nil
}
