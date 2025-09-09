package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type DischargeController interface {
	GetDischargeFinalApproval(ctx *fiber.Ctx) error
}

type DischargeControllerImpl struct {
	DischargeService services.DischargeService
}

func NewDischargeController(dischargeService services.DischargeService) DischargeController {
	return &DischargeControllerImpl{
		DischargeService: dischargeService,
	}
}

// @Summary Get discharge final approval
// @Description Get discharge final approval
// @Tags Discharge
// @Accept json
// @Produce json
// @Security BearerToken
// @Param caseId path int true "Case ID"
// @Success 200 {object} responses.Global{data=responses.GetDischargeFinalApproval}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Cases/Discharge/Approval/{caseId} [get]
func (controller *DischargeControllerImpl) GetDischargeFinalApproval(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	caseIDStr := ctx.Params("caseId")
	caseID, err := strconv.Atoi(caseIDStr)
	if err != nil || caseID <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	response, err := controller.DischargeService.ReadDischargeFinalApproval(ctx.Context(), caseID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if response == nil {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
