package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/repositories"
)

type DischargeService interface {
	ReadDischargeFinalApproval(ctx context.Context, caseId int) (*responses.GetDischargeFinalApproval, error)
}

type DischargeServiceImpl struct {
	DischargeRepository repositories.DischargeRepository
	DB                  *sql.DB
}

func NewDischargeService(dischargeRepository repositories.DischargeRepository, db *sql.DB) DischargeService {
	return &DischargeServiceImpl{
		DischargeRepository: dischargeRepository,
		DB:                  db,
	}
}

func (service *DischargeServiceImpl) ReadDischargeFinalApproval(ctx context.Context, caseId int) (*responses.GetDischargeFinalApproval, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	readDischargeFinalApprovalResponse, err := service.DischargeRepository.ReadDischargeFinalApproval(ctx, tx, caseId)
	if err != nil {
		return nil, err
	}

	if readDischargeFinalApprovalResponse == nil {
		log.Println("Read discharge final approval response is nil")
		return nil, nil
	}

	return readDischargeFinalApprovalResponse, nil
}
