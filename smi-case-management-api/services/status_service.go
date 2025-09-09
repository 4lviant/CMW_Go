package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/repositories"
)

type StatusService interface {
	ReadStatusApproval(ctx context.Context, request models.DTO) ([]entities.Status, error)
	ReadStatusApprovalPreAdmission(ctx context.Context) ([]entities.Status, error)
	ReadStatusMonitoring(ctx context.Context, request models.DTO) ([]entities.Status, error)
}

type StatusServiceImpl struct {
	StatusRepository repositories.StatusRepository
	DB               *sql.DB
}

func NewStatusService(statusRepository repositories.StatusRepository, DB *sql.DB) StatusService {
	return &StatusServiceImpl{
		StatusRepository: statusRepository,
		DB:               DB,
	}
}

func (service *StatusServiceImpl) ReadStatusApproval(ctx context.Context, request models.DTO) ([]entities.Status, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return make([]entities.Status, 0), err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readStatusApprovalResponse, err := service.StatusRepository.GetStatusApproval(ctx, tx, request.Case.Id)
	if err != nil {
		return nil, err
	}

	if readStatusApprovalResponse == nil {
		log.Println("Read status approval response is nil")
		return nil, nil
	}

	return readStatusApprovalResponse, nil
}

func (service *StatusServiceImpl) ReadStatusApprovalPreAdmission(ctx context.Context) ([]entities.Status, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return make([]entities.Status, 0), err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readStatusApprovalResponse, err := service.StatusRepository.GetStatusApprovalPreAdmission(ctx, tx)
	if err != nil {
		return nil, err
	}

	if readStatusApprovalResponse == nil {
		log.Println("Read status approval response is nil")
		return nil, nil
	}

	return readStatusApprovalResponse, nil
}

func (service *StatusServiceImpl) ReadStatusMonitoring(ctx context.Context, request models.DTO) ([]entities.Status, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return make([]entities.Status, 0), err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readStatusMonitoringResponse, err := service.StatusRepository.GetStatusMonitoring(ctx, tx, request.Status.Id)
	if err != nil {
		return nil, err
	}

	if readStatusMonitoringResponse == nil {
		log.Println("Read status Monitoring response is nil")
		return nil, nil
	}

	return readStatusMonitoringResponse, nil
}
