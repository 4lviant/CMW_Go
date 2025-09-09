package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"

	"github.com/gofiber/fiber/v2"
)

type RelatedConditionController interface {
	GetRelatedConditions(ctx *fiber.Ctx) error
}

type RelatedConditionControllerImpl struct {
	RelatedConditionService services.RelatedConditionService
}

func NewRelatedConditionController(relatedConditionService services.RelatedConditionService) RelatedConditionController {
	return &RelatedConditionControllerImpl{
		RelatedConditionService: relatedConditionService,
	}
}

// @Summary Get related conditions
// @Description Get related conditions
// @Tags Related Conditions
// @Accept json
// @Produce json
// @Security BearerToken
// @Success 200 {object} responses.GetRelatedConditions
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/RelatedCondition [get]
func (controller *RelatedConditionControllerImpl) GetRelatedConditions(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	getRelatedConditionsResponse, err := controller.RelatedConditionService.ReadRelatedConditions(ctx.Context())
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getRelatedConditionsResponse == nil || len(*getRelatedConditionsResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetRelatedConditions, 0, len(*getRelatedConditionsResponse))

	for _, relatedCondition := range *getRelatedConditionsResponse {
		getRelatedConditionsResponse := responses.NewGetRelatedConditions()
		getRelatedConditionsResponse.Id = relatedCondition.Id
		getRelatedConditionsResponse.Name = relatedCondition.Name

		response = append(response, *getRelatedConditionsResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
