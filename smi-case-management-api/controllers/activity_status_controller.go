package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"

	"github.com/gofiber/fiber/v2"
)

type ActivityStatusController interface {
	GetActivityStatuses(ctx *fiber.Ctx) error
}

type ActivityStatusControllerImpl struct {
	ActivityService services.ActivityService
}

func NewActivityStatusController(activityService services.ActivityService) ActivityStatusController {
	return &ActivityStatusControllerImpl{
		ActivityService: activityService,
	}
}

// @Summary Get activity statuses
// @Description Get activity statuses
// @Tags ActivityStatus
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetActivityStatus}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/ActivityStatus [get]
func (controller *ActivityStatusControllerImpl) GetActivityStatuses(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	readActivityStatusesResponse, err := controller.ActivityService.ReadActivityStatuses(ctx.Context())

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "FAILED_TO_GET_ACTIVITY_STATUSES",
		})
	}

	response := make([]responses.GetActivityStatus, 0, len(readActivityStatusesResponse))

	for _, readActivityStatusResponse := range readActivityStatusesResponse {
		activityStatus := *responses.NewGetActivityStatus()
		activityStatus.Id = readActivityStatusResponse.ActivityStatus.Id
		activityStatus.Name = readActivityStatusResponse.ActivityStatus.Name
		activityStatus.Code = readActivityStatusResponse.ActivityStatus.Code
		activityStatus.GroupName = readActivityStatusResponse.ActivityStatus.GroupName
		activityStatus.StatusDesc = readActivityStatusResponse.ActivityStatus.StatusDesc
		response = append(response, activityStatus)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
