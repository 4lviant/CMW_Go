package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/repositories"
)

type RelatedConditionService interface {
	ReadRelatedConditions(ctx context.Context) (*[]entities.RelatedCondition, error)
}

type RelatedConditionServiceImpl struct {
	RelatedConditionRepository repositories.RelatedConditionRepository
	DB                         *sql.DB
}

func NewRelatedConditionService(relatedConditionRepository repositories.RelatedConditionRepository, DB *sql.DB) RelatedConditionService {
	return &RelatedConditionServiceImpl{
		RelatedConditionRepository: relatedConditionRepository,
		DB:                         DB,
	}
}

func (service *RelatedConditionServiceImpl) ReadRelatedConditions(ctx context.Context) (*[]entities.RelatedCondition, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	defer tx.Rollback()

	relatedConditions, err := service.RelatedConditionRepository.ReadRelatedConditions(ctx, tx)
	if err != nil {
		return nil, err
	}

	if relatedConditions == nil {
		log.Println("Read related conditions response is nil")
		return nil, nil
	}

	return relatedConditions, nil
}
