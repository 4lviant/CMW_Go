package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models/entities"
)

type RoomClassRepository interface {
	ReadRoomClassList(ctx context.Context, db *sql.DB) (*[]entities.RoomClass, error)
}

type RoomClassRepositoryImpl struct {
}

func NewRoomClassRepository() RoomClassRepository {
	return &RoomClassRepositoryImpl{}
}

func (repository *RoomClassRepositoryImpl) ReadRoomClassList(ctx context.Context, db *sql.DB) (*[]entities.RoomClass, error) {
	log.Println("Room Class repository, ReadRoomClassList method")

	query :=
		`
		SELECT 
			id, 
			name 
		FROM 
			room_class
	`

	log.Printf("Query: %s\n", query)

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}
	defer rows.Close()

	result := make([]entities.RoomClass, 0)

	for rows.Next() {
		roomClass := entities.NewRoomClass()

		err := rows.Scan(
			&roomClass.Id,
			&roomClass.Name,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		result = append(result, *roomClass)
	}

	if err := rows.Err(); err != nil {
		log.Println("Error during rows iteration:", err)
		return nil, err
	}

	return &result, nil
}
