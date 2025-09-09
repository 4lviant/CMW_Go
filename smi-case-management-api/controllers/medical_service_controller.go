package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type MedicalServiceController interface {
	GetMedicalServices(ctx *fiber.Ctx) error
}

type MedicalServiceControllerImpl struct {
	MedicalServiceService services.MedicalServiceService
}

func NewMedicalServiceController(medicalServiceService services.MedicalServiceService) MedicalServiceController {
	return &MedicalServiceControllerImpl{
		MedicalServiceService: medicalServiceService,
	}
}

// @Summary Get all medical services
// @Description Get all medical services
// @Tags MedicalServices
// @Accept  json
// @Produce  json
// @Param beneficiaryId query int true "Beneficiary ID"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetMedicalService}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/MedicalService [get]
func (controller *MedicalServiceControllerImpl) GetMedicalServices(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	beneficiaryId := ctx.Query("beneficiaryId", "0")

	if beneficiaryId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_BENEFICIARY_ID",
		})
	}

	parsedBeneficiaryId, err := strconv.Atoi(beneficiaryId)

	if parsedBeneficiaryId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_BENEFICIARY_ID",
		})
	}

	readMedicalServicesRequestDto := *models.NewDTO()
	readMedicalServicesRequestDto.Beneficiary.Id = parsedBeneficiaryId

	readMedicalServicesResponse, err := controller.MedicalServiceService.ReadMedicalServicesWithPlanByBeneficiaryId(ctx.Context(), readMedicalServicesRequestDto)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "READ_MEDICAL_SERVICES_FAILED",
		})
	}

	if len(readMedicalServicesResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetMedicalService, 0, len(readMedicalServicesResponse))

	for _, readMedicalServiceResponse := range readMedicalServicesResponse {
		getMedicalServiceResponse := *responses.NewGetMedicalService()
		getMedicalServiceResponse.MedicalService.Id = readMedicalServiceResponse.MedicalService.Id
		getMedicalServiceResponse.MedicalService.Name = readMedicalServiceResponse.MedicalService.Name
		getMedicalServiceResponse.PlanMaster.Id = readMedicalServiceResponse.PlanMaster.Id
		getMedicalServiceResponse.PlanMaster.Code = readMedicalServiceResponse.PlanMaster.Code
		response = append(response, getMedicalServiceResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
