package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/repositories"
)

type RoomClassService interface {
	ReadRoomClassList(ctx context.Context) (*[]entities.RoomClass, error)
}

type RoomClassServiceImpl struct {
	RoomClassRepository repositories.RoomClassRepository
	DB              *sql.DB
}

func NewRoomClassService(roomClassRepository repositories.RoomClassRepository, db *sql.DB) RoomClassService {
	return &RoomClassServiceImpl{
		RoomClassRepository: roomClassRepository,
		DB:              db,
	}
}

func (service *RoomClassServiceImpl) ReadRoomClassList(ctx context.Context) (*[]entities.RoomClass, error) {
	log.Println("Room Class service, ReadRoomClassList method")

	readRoomClassListResponse, err := service.RoomClassRepository.ReadRoomClassList(ctx, service.DB)
	if err != nil {
		return nil, err
	}

	if readRoomClassListResponse == nil {
		log.Println("Read room class list response is nil")
		return nil, nil
	}

	return readRoomClassListResponse, nil
}
