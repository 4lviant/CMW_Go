package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type SubMedicalServiceController interface {
	GetSubMedicalServices(ctx *fiber.Ctx) error
}

type SubMedicalServiceControllerImpl struct {
	SubMedicalServiceService services.SubMedicalServiceService
}

func NewSubMedicalServiceController(subMedicalServiceService services.SubMedicalServiceService) SubMedicalServiceController {
	return &SubMedicalServiceControllerImpl{
		SubMedicalServiceService: subMedicalServiceService,
	}
}

// @Summary Get all sub medical services
// @Description Get all sub medical services
// @Tags SubMedicalServices
// @Accept json
// @Produce json
// @Param medicalServiceId query int true "Medical Service ID"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetSubMedicalService}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/SubMedicalService [get]
func (controller *SubMedicalServiceControllerImpl) GetSubMedicalServices(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	medicalServiceId := ctx.Query("medicalServiceId", "0")

	if medicalServiceId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_MEDICAL_SERVICE_ID",
		})
	}

	parsedMedicalServiceId, err := strconv.Atoi(medicalServiceId)

	if parsedMedicalServiceId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_MEDICAL_SERVICE_ID",
		})
	}

	readSubMedicalServicesRequestDto := *models.NewDTO()
	readSubMedicalServicesRequestDto.MedicalService.Id = parsedMedicalServiceId

	readSubMedicalServicesResponse, err := controller.SubMedicalServiceService.ReadSubMedicalServicesByBeneficiaryId(ctx.Context(), readSubMedicalServicesRequestDto)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "READ_SUB_MEDICAL_SERVICES_FAILED",
		})
	}

	if len(readSubMedicalServicesResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetSubMedicalService, 0, len(readSubMedicalServicesResponse))

	for _, readSubMedicalServiceResponse := range readSubMedicalServicesResponse {
		getSubMedicalServiceResponse := *responses.NewGetSubMedicalService()
		getSubMedicalServiceResponse.Id = readSubMedicalServiceResponse.SubMedicalService.Id
		getSubMedicalServiceResponse.Name = readSubMedicalServiceResponse.SubMedicalService.Name
		response = append(response, getSubMedicalServiceResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
