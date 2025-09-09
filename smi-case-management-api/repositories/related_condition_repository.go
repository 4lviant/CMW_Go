package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models/entities"
)

type RelatedConditionRepository interface {
	ReadRelatedConditions(ctx context.Context, tx *sql.Tx) (*[]entities.RelatedCondition, error)
}

type RelatedConditionRepositoryImpl struct {
}

func NewRelatedConditionRepository() RelatedConditionRepository {
	return &RelatedConditionRepositoryImpl{}
}

func (repository *RelatedConditionRepositoryImpl) ReadRelatedConditions(ctx context.Context, tx *sql.Tx) (*[]entities.RelatedCondition, error) {
	log.Println("Related Condition Repository, ReadRelatedConditions")

	query := "SELECT id, name FROM related_condition"

	log.Printf("Query: %v\n", query)
	rows, err := tx.QueryContext(ctx, query)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	relatedConditions := make([]entities.RelatedCondition, 0)

	for rows.Next() {
		relatedCondition := *entities.NewRelatedCondition()

		err := rows.Scan(
			&relatedCondition.Id,
			&relatedCondition.Name,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		relatedConditions = append(relatedConditions, relatedCondition)
	}

	return &relatedConditions, nil
}
