package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type ProviderController interface {
	GetProviderList(ctx *fiber.Ctx) error
}

type ProviderControllerImpl struct {
	ProviderService services.ProviderService
}

func NewProviderController(providerService services.ProviderService) ProviderController {
	return &ProviderControllerImpl{
		ProviderService: providerService,
	}
}

// @Summary Get provider list
// @Description Get provider list
// @Tags Provider
// @Accept json
// @Produce json
// @Security BearerToken
// @Param beneficiaryId query int false "Beneficiary Id"
// @Success 200 {object} responses.Global{data=[]responses.GetProviderList}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/ProviderList [get]
func (controller *ProviderControllerImpl) GetProviderList(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	beneficiaryId := ctx.Query("beneficiaryId")
	var parsedBeneficiaryId *int

	if beneficiaryId == "" {
		parsedBeneficiaryId = nil
	} else {
		parsedValue, err := strconv.Atoi(beneficiaryId)
		if err != nil || parsedValue <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_BENEFICIARY_ID",
			})
		}
		parsedBeneficiaryId = &parsedValue
	}

	getProviderListResponse, err := controller.ProviderService.ReadProviderList(ctx.Context(), parsedBeneficiaryId)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getProviderListResponse == nil || len(*getProviderListResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetProviderList, 0, len(*getProviderListResponse))

	for _, provider := range *getProviderListResponse {
		getProviderListResponse := responses.NewGetProviderList()
		getProviderListResponse.Id = provider.Id
		getProviderListResponse.Name = provider.Name

		response = append(response, *getProviderListResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
