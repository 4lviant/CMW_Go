package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"

	"github.com/gofiber/fiber/v2"
)

type ActivityCategoryController interface {
	GetActivityCategories(ctx *fiber.Ctx) error
}

type ActivityCategoryControllerImpl struct {
	ActivityService services.ActivityService
}

func NewActivityCategoryController(activityService services.ActivityService) ActivityCategoryController {
	return &ActivityCategoryControllerImpl{
		ActivityService: activityService,
	}
}

// @Summary Get activity categories
// @Description Get activity categories
// @Tags ActivityCategory
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetActivityCategory}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/ActivityCategory [get]
func (controller *ActivityCategoryControllerImpl) GetActivityCategories(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	readActivityCategoriesResponse, err := controller.ActivityService.ReadActivityCategories(ctx.Context())

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "READ_ACTIVITY_CATEGORIES_FAILED",
		})
	}

	if len(readActivityCategoriesResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetActivityCategory, 0, len(readActivityCategoriesResponse))

	for _, readActivityCategoryResponse := range readActivityCategoriesResponse {
		activityCategory := *responses.NewGetActivityCategory()

		activityCategory.Id = readActivityCategoryResponse.ActivityCategory.Id
		activityCategory.Name = readActivityCategoryResponse.ActivityCategory.Name
		activityCategory.Remark = readActivityCategoryResponse.ActivityCategory.Remark

		response = append(response, activityCategory)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
