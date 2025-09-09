package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type DiagnoseController interface {
	PatchFinalDiagnose(ctx *fiber.Ctx) error
	GetInitialAndFinalDiagnoseByCaseId(ctx *fiber.Ctx) error
}

type DiagnoseControllerImpl struct {
	DiagnoseService services.DiagnoseService
}

func NewDiagnoseController(diagnoseService services.DiagnoseService) DiagnoseController {
	return &DiagnoseControllerImpl{
		DiagnoseService: diagnoseService,
	}
}

// @Summary Update Final Diagnose
// @Description Update Final Diagnose
// @Tags Diagnose
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Param id path int true "Case ID"
// @Param body body requests.PatchFinalDiagnose true "Patch Final Diagnose"
// @Success 200 {object} responses.Global{data=responses.PatchFinalDiagnose}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Diagnose/Final/Update/{id} [patch]
func (controller *DiagnoseControllerImpl) PatchFinalDiagnose(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	caseId := ctx.Params("id", "0")
	parsedCaseId, err := strconv.Atoi(caseId)
	if parsedCaseId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	var request requests.PatchFinalDiagnose
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	patchFinalDiagnoseResponse, err := controller.DiagnoseService.PatchFinalDiagnose(ctx.Context(), parsedCaseId, request)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if patchFinalDiagnoseResponse == nil {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := responses.NewPatchFinalDiagnose()
	response.CaseId = patchFinalDiagnoseResponse.Id
	response.FinalDiagnose1 = patchFinalDiagnoseResponse.FinalDiagnoseIcd1Id
	response.FinalDiagnose2 = patchFinalDiagnoseResponse.FinalDiagnoseIcd2Id
	response.FinalDiagnose3 = patchFinalDiagnoseResponse.FinalDiagnoseIcd3Id
	response.FinalDiagnose4 = patchFinalDiagnoseResponse.FinalDiagnoseIcd4Id
	response.FinalDiagnose5 = patchFinalDiagnoseResponse.FinalDiagnoseIcd5Id
	response.FinalDiagnoseCause = patchFinalDiagnoseResponse.FinalDiagnoseCause
	response.UpdateBy = patchFinalDiagnoseResponse.UpdateBy
	response.UpdateDate = patchFinalDiagnoseResponse.UpdateDate

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get Initial and Final Diagnose by Case ID
// @Description Get Initial and Final Diagnose by Case ID
// @Tags Diagnose
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Param caseId path int true "Case ID"
// @Success 200 {object} responses.Global{data=responses.GetInitialAndFinalDiagnose}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Diagnose/{caseId} [get]
func (controller *DiagnoseControllerImpl) GetInitialAndFinalDiagnoseByCaseId(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	caseId := ctx.Params("caseId", "0")
	if caseId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	parsedCaseId, err := strconv.Atoi(caseId)
	if parsedCaseId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	getInitialAndFinalDiagnose, err := controller.DiagnoseService.GetInitialAndFinalDiagnoseByCaseId(ctx.Context(), parsedCaseId)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getInitialAndFinalDiagnose == nil {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := responses.NewGetInitialAndFinalDiagnose()
	response.CaseId = getInitialAndFinalDiagnose.Id

	response.PreDiagnose = make([]responses.GetInitialAndFinalDiagnose_Icd, 5)
	response.PreDiagnose[0].Id = getInitialAndFinalDiagnose.InitialDiagnoseIcdId
	response.PreDiagnose[0].Code = getInitialAndFinalDiagnose.InitialDiagnoseIcdCode
	response.PreDiagnose[0].Desc = getInitialAndFinalDiagnose.InitialDiagnoseIcdDesc
	response.PreDiagnose[1].Id = getInitialAndFinalDiagnose.InitialDiagnoseIcd2Id
	response.PreDiagnose[1].Code = getInitialAndFinalDiagnose.InitialDiagnoseIcd2Code
	response.PreDiagnose[1].Desc = getInitialAndFinalDiagnose.InitialDiagnoseIcd2Desc
	response.PreDiagnose[2].Id = getInitialAndFinalDiagnose.InitialDiagnoseIcd3Id
	response.PreDiagnose[2].Code = getInitialAndFinalDiagnose.InitialDiagnoseIcd3Code
	response.PreDiagnose[2].Desc = getInitialAndFinalDiagnose.InitialDiagnoseIcd3Desc
	response.PreDiagnose[3].Id = getInitialAndFinalDiagnose.InitialDiagnoseIcd4Id
	response.PreDiagnose[3].Code = getInitialAndFinalDiagnose.InitialDiagnoseIcd4Code
	response.PreDiagnose[3].Desc = getInitialAndFinalDiagnose.InitialDiagnoseIcd4Desc
	response.PreDiagnose[4].Id = getInitialAndFinalDiagnose.InitialDiagnoseIcd5Id
	response.PreDiagnose[4].Code = getInitialAndFinalDiagnose.InitialDiagnoseIcd5Code
	response.PreDiagnose[4].Desc = getInitialAndFinalDiagnose.InitialDiagnoseIcd5Desc

	response.PreDiagnoseCause = getInitialAndFinalDiagnose.InitialDiagnoseCause
	response.PreDiagnoseDate = helpers.ToSQLDateTimeString(getInitialAndFinalDiagnose.InitialDiagnoseDate)

	response.FinalDiagnose = make([]responses.GetInitialAndFinalDiagnose_Icd, 5)
	response.FinalDiagnose[0].Id = getInitialAndFinalDiagnose.FinalDiagnoseIcd1Id
	response.FinalDiagnose[0].Code = getInitialAndFinalDiagnose.FinalDiagnoseIcd1Code
	response.FinalDiagnose[0].Desc = getInitialAndFinalDiagnose.FinalDiagnoseIcd1Desc
	response.FinalDiagnose[1].Id = getInitialAndFinalDiagnose.FinalDiagnoseIcd2Id
	response.FinalDiagnose[1].Code = getInitialAndFinalDiagnose.FinalDiagnoseIcd2Code
	response.FinalDiagnose[1].Desc = getInitialAndFinalDiagnose.FinalDiagnoseIcd2Desc
	response.FinalDiagnose[2].Id = getInitialAndFinalDiagnose.FinalDiagnoseIcd3Id
	response.FinalDiagnose[2].Code = getInitialAndFinalDiagnose.FinalDiagnoseIcd3Code
	response.FinalDiagnose[2].Desc = getInitialAndFinalDiagnose.FinalDiagnoseIcd3Desc
	response.FinalDiagnose[3].Id = getInitialAndFinalDiagnose.FinalDiagnoseIcd4Id
	response.FinalDiagnose[3].Code = getInitialAndFinalDiagnose.FinalDiagnoseIcd4Code
	response.FinalDiagnose[3].Desc = getInitialAndFinalDiagnose.FinalDiagnoseIcd4Desc
	response.FinalDiagnose[4].Id = getInitialAndFinalDiagnose.FinalDiagnoseIcd5Id
	response.FinalDiagnose[4].Code = getInitialAndFinalDiagnose.FinalDiagnoseIcd5Code
	response.FinalDiagnose[4].Desc = getInitialAndFinalDiagnose.FinalDiagnoseIcd5Desc

	response.FinalDiagnoseCause = getInitialAndFinalDiagnose.FinalDiagnoseCause

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
