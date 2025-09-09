package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/repositories"
)

type PreAdmissionAssessmentService interface {
	PutPreAdmissionAssessment(ctx context.Context, monitoringId int, caseId int, request requests.PutPreAdmissionAssessment) (models.DTO, error)
	PostPreAdmissionAssessment(ctx context.Context, request requests.PostPreAdmissionAssessment) (models.DTO, error)
}

type PreAdmissionAssessmentServiceImpl struct {
	PreAdmissionAssessmentRepository repositories.PreAdmissionAssessmentRepository
	DB                               *sql.DB
}

func NewPreAdmissionAssessmentService(preAdmissionAssessmentRepository repositories.PreAdmissionAssessmentRepository, DB *sql.DB) PreAdmissionAssessmentService {
	return &PreAdmissionAssessmentServiceImpl{
		PreAdmissionAssessmentRepository: preAdmissionAssessmentRepository,
		DB:                               DB,
	}
}

func (service *PreAdmissionAssessmentServiceImpl) PutPreAdmissionAssessment(ctx context.Context, monitoringId int, caseId int, request requests.PutPreAdmissionAssessment) (models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.DTO{}, err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	err = service.PreAdmissionAssessmentRepository.PutPreAdmissionAssessment(ctx, tx, monitoringId, caseId, request)
	if err != nil {
		return models.DTO{}, err
	}

	caseMonitoring, err := service.PreAdmissionAssessmentRepository.ReadPreAdmissionAssessment(ctx, tx, monitoringId, caseId, request)
	if err != nil {
		return models.DTO{}, err
	}

	return caseMonitoring, nil
}

func (service *PreAdmissionAssessmentServiceImpl) PostPreAdmissionAssessment(ctx context.Context, request requests.PostPreAdmissionAssessment) (models.DTO, error) {
    tx, err := service.DB.BeginTx(ctx, nil)
    if err != nil {
        log.Println("Failed to begin transaction:", err)
        return models.DTO{}, err
    }

    defer func() {
        if r := recover(); r != nil {
            tx.Rollback()
        }
    }()

    
    response, err := service.PreAdmissionAssessmentRepository.PostPreAdmissionAssessment(ctx, tx, request)
    if err != nil {
        tx.Rollback()
        log.Println("Error inserting pre-admission assessment:", err)
        return models.DTO{}, err
    }


    readResponse, err := service.PreAdmissionAssessmentRepository.ReadPostPreAdmissionAssessment(ctx, tx, response.CaseMonitoring.Id, response.CaseMonitoring.CaseId, request)
    if err != nil {
        tx.Rollback()
        log.Println("Error reading pre-admission assessment:", err)
        return models.DTO{}, err
    }

    err = tx.Commit()
    if err != nil {
        log.Println("Failed to commit transaction:", err)
        return models.DTO{}, err
    }

    return readResponse, nil
}
