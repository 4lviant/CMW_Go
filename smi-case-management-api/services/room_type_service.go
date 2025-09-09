package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/repositories"
)

type RoomTypeService interface {
	ReadRoomTypeList(ctx context.Context) (*[]entities.RoomType, error)
}

type RoomTypeServiceImpl struct {
	RoomTypeRepository repositories.RoomTypeRepository
	DB              *sql.DB
}

func NewRoomTypeService(roomTypeRepository repositories.RoomTypeRepository, db *sql.DB) RoomTypeService {
	return &RoomTypeServiceImpl{
		RoomTypeRepository: roomTypeRepository,
		DB:              db,
	}
}

func (service *RoomTypeServiceImpl) ReadRoomTypeList(ctx context.Context) (*[]entities.RoomType, error) {
	log.Println("Room Type service, ReadRoomTypeList method")

	readRoomTypeListResponse, err := service.RoomTypeRepository.ReadRoomTypeList(ctx, service.DB)
	if err != nil {
		return nil, err
	}

	if readRoomTypeListResponse == nil {
		log.Println("Read room type list response is nil")
		return nil, nil
	}

	return readRoomTypeListResponse, nil
}
