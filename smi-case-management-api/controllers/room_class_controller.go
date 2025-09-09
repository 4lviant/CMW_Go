package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"

	"github.com/gofiber/fiber/v2"
)

type RoomClassController interface {
	GetRoomClassList(ctx *fiber.Ctx) error
}

type RoomClassControllerImpl struct {
	RoomClassService services.RoomClassService
}

func NewRoomClassController(roomClassService services.RoomClassService) RoomClassController {
	return &RoomClassControllerImpl{
		RoomClassService: roomClassService,
	}
}

// @Summary Get room class
// @Description Get room class
// @Tags RoomClass
// @Accept json
// @Produce json
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetRoomClass}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/RoomClass [get]
func (controller *RoomClassControllerImpl) GetRoomClassList(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	getRoomClassListResponse, err := controller.RoomClassService.ReadRoomClassList(ctx.Context())
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getRoomClassListResponse == nil || len(*getRoomClassListResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetRoomClass, 0, len(*getRoomClassListResponse))

	for _, roomClass := range *getRoomClassListResponse {
		getRoomClassListResponse := responses.NewGetRoomClass()
		getRoomClassListResponse.Id = roomClass.Id
		getRoomClassListResponse.Name = roomClass.Name

		response = append(response, *getRoomClassListResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})

}
