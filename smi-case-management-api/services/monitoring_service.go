package services

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/repositories"
)

type MonitoringService interface {
	PostMonitoringRecord(ctx context.Context, monitoringRequest requests.PostMonitoringRecord) (*entities.CaseMonitoringRecords, error)
	ReadMonitoringByCaseId(ctx context.Context, caseId int) (*entities.CaseMonitoringCurrent, []*entities.CaseMonitoringRecords, error)
	PatchMonitoringRecord(ctx context.Context, id int, caseId int, monitoringRequest requests.PatchMonitoringRecord) (*entities.CaseMonitoringRecords, error)
}

type MonitoringServiceImpl struct {
	MonitoringRepository repositories.MonitoringRepository
	DB                   *sql.DB
}

func NewMonitoringService(monitoringRepository repositories.MonitoringRepository, DB *sql.DB) MonitoringService {
	return &MonitoringServiceImpl{
		MonitoringRepository: monitoringRepository,
		DB:                   DB,
	}
}

func (service *MonitoringServiceImpl) PostMonitoringRecord(ctx context.Context, monitoringRequest requests.PostMonitoringRecord) (*entities.CaseMonitoringRecords, error) {
	tx, err := service.DB.BeginTx(ctx, nil)
	if err != nil {
		log.Println("Error starting transaction:", err)
		return nil, err
	}

	insertedId, err := service.MonitoringRepository.PostMonitoringRecord(ctx, tx, monitoringRequest)
	if err != nil {
		tx.Rollback()
		log.Println("Error post monitoring record:", err)
		return nil, err
	}

	monitoringRecord, err := service.MonitoringRepository.ReadMonitoringRecordById(ctx, tx, insertedId)
	if err != nil {
		tx.Rollback()
		log.Println("Error read monitoring record by inserted ID:", err)
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		log.Println("Error commit transaction:", err)
		return nil, err
	}

	return monitoringRecord, nil
}

func (service *MonitoringServiceImpl) ReadMonitoringByCaseId(ctx context.Context, caseId int) (*entities.CaseMonitoringCurrent, []*entities.CaseMonitoringRecords, error) {
	tx, err := service.DB.BeginTx(ctx, nil)
	if err != nil {
		log.Println("Error starting transaction:", err)
		return nil, nil, err
	}

	currentMonitoring, recordMonitorings, err := service.MonitoringRepository.ReadMonitoringByCaseId(ctx, tx, caseId)
	if err != nil {
		tx.Rollback()
		log.Println("Error read monitoring by case ID:", err)
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		log.Println("Error commit transaction:", err)
		return nil, nil, err
	}

	return currentMonitoring, recordMonitorings, nil
}

func (service *MonitoringServiceImpl) PatchMonitoringRecord(ctx context.Context, id int, caseId int, monitoringRequest requests.PatchMonitoringRecord) (*entities.CaseMonitoringRecords, error) {
	tx, err := service.DB.BeginTx(ctx, nil)
	if err != nil {
		log.Println("Error starting transaction:", err)
		return nil, err
	}

	err = service.MonitoringRepository.UpdateMonitoringRecord(ctx, tx, id, caseId, monitoringRequest)
	if err != nil {
		tx.Rollback()
		if errors.Is(err, sql.ErrNoRows) {
			log.Println("Record not found for update:", err)
			return nil, nil
		}
		log.Println("Error update monitoring record:", err)
		return nil, err
	}

	monitoringRecord, err := service.MonitoringRepository.ReadMonitoringRecordById(ctx, tx, id)
	if err != nil {
		tx.Rollback()
		log.Println("Error read monitoring record by ID:", err)
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		log.Println("Error commit transaction:", err)
		return nil, err
	}
	return monitoringRecord, nil
}
