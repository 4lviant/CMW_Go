package services

import (
	"context"
	"database/sql"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/repositories"
)

type DiagnoseService interface {
	PatchFinalDiagnose(ctx context.Context, caseId int, request requests.PatchFinalDiagnose) (*entities.Case, error)
	GetInitialAndFinalDiagnoseByCaseId(ctx context.Context, caseId int) (*entities.Case, error)
}

type DiagnoseServiceImpl struct {
	DiagnoseRepository repositories.DiagnoseRepository
	DB                 *sql.DB
}

func NewDiagnoseService(diagnoseRepository repositories.DiagnoseRepository, DB *sql.DB) DiagnoseService {
	return &DiagnoseServiceImpl{
		DiagnoseRepository: diagnoseRepository,
		DB:                 DB,
	}
}

func (service *DiagnoseServiceImpl) PatchFinalDiagnose(ctx context.Context, caseId int, request requests.PatchFinalDiagnose) (*entities.Case, error) {
	tx, err := service.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	if err := service.DiagnoseRepository.UpdateFinalDiagnose(ctx, tx, caseId, request); err != nil {
		tx.Rollback()
		return nil, err
	}

	finalDiagnose, err := service.DiagnoseRepository.ReadFinalDiagnoseByCaseId(ctx, tx, caseId)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return finalDiagnose, nil
}

func (service *DiagnoseServiceImpl) GetInitialAndFinalDiagnoseByCaseId(ctx context.Context, caseId int) (*entities.Case, error) {
	tx, err := service.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	caseInitialAndFinalDiagnose, err := service.DiagnoseRepository.ReadInitialAndFinalDiagnoseByCaseId(ctx, tx, caseId)

	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return caseInitialAndFinalDiagnose, nil
}
