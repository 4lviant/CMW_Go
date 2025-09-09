package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models/entities"
)

type RoomTypeRepository interface {
	ReadRoomTypeList(ctx context.Context, db *sql.DB) (*[]entities.RoomType, error)
}

type RoomTypeRepositoryImpl struct {
}

func NewRoomTypeRepository() RoomTypeRepository {
	return &RoomTypeRepositoryImpl{}
}

func (repository *RoomTypeRepositoryImpl) ReadRoomTypeList(ctx context.Context, db *sql.DB) (*[]entities.RoomType, error) {
	log.Println("Room Type repository, ReadRoomTypeList method")

	query :=
		`
		SELECT 
			id, 
			name 
		FROM 
			room_type
	`

	log.Printf("Query: %s\n", query)

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}
	defer rows.Close()

	result := make([]entities.RoomType, 0)

	for rows.Next() {
		roomType := entities.NewRoomType()

		err := rows.Scan(
			&roomType.Id,
			&roomType.Name,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		result = append(result, *roomType)
	}

	if err := rows.Err(); err != nil {
		log.Println("Error during rows iteration:", err)
		return nil, err
	}

	return &result, nil
}
