package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"

	"github.com/gofiber/fiber/v2"
)

type ActivitySubjectController interface {
	GetActivitySubjects(ctx *fiber.Ctx) error
}

type ActivitySubjectControllerImpl struct {
	ActivityService services.ActivityService
}

func NewActivitySubjectController(activityService services.ActivityService) ActivitySubjectController {
	return &ActivitySubjectControllerImpl{
		ActivityService: activityService,
	}
}

// @Summary Get activity subjects
// @Description Get activity subjects
// @Tags ActivitySubject
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetActivitySubject}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/ActivitySubject [get]
func (controller *ActivitySubjectControllerImpl) GetActivitySubjects(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	readActivitySubjectsResponse, err := controller.ActivityService.ReadActivitySubjects(ctx.Context())

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "READ_ACTIVITY_SUBJECTS_FAILED",
		})
	}

	if len(readActivitySubjectsResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetActivitySubject, 0, len(readActivitySubjectsResponse))

	for _, readActivitySubjectResponse := range readActivitySubjectsResponse {
		activitySubject := *responses.NewGetActivitySubject()

		activitySubject.Id = readActivitySubjectResponse.ActivitySubject.Id
		activitySubject.Name = readActivitySubjectResponse.ActivitySubject.Name
		activitySubject.Remark = readActivitySubjectResponse.ActivitySubject.Remark

		response = append(response, activitySubject)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
