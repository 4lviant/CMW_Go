package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"

	"github.com/gofiber/fiber/v2"
)

type RoomTypeController interface {
	GetRoomTypeList(ctx *fiber.Ctx) error
}

type RoomTypeControllerImpl struct {
	RoomTypeService services.RoomTypeService
}

func NewRoomTypeController(roomTypeService services.RoomTypeService) RoomTypeController {
	return &RoomTypeControllerImpl{
		RoomTypeService: roomTypeService,
	}
}

// @Summary Get room type
// @Description Get room type
// @Tags RoomType
// @Accept json
// @Produce json
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetRoomType}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/RoomType [get]
func (controller *RoomTypeControllerImpl) GetRoomTypeList(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	getRoomTypeListResponse, err := controller.RoomTypeService.ReadRoomTypeList(ctx.Context())
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getRoomTypeListResponse == nil || len(*getRoomTypeListResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetRoomType, 0, len(*getRoomTypeListResponse))

	for _, roomType := range *getRoomTypeListResponse {
		getRoomTypeListResponse := responses.NewGetRoomType()
		getRoomTypeListResponse.Id = roomType.Id
		getRoomTypeListResponse.Name = roomType.Name

		response = append(response, *getRoomTypeListResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})

}
