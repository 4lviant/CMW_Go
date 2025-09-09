package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	

	"github.com/gofiber/fiber/v2"
)

type PreDiagnoseController interface {
	ReadPreDiagnose(ctx *fiber.Ctx) error
}

type PreDiagnoseControllerImpl struct {
	IcdService services.IcdService
}

func NewPreDiagnoseController(icdService services.IcdService) PreDiagnoseController {
	return &PreDiagnoseControllerImpl{
		IcdService: icdService,
	}
}

// @Summary Search pre-diagnose
// @Description Search ICD pre-diagnose data
// @Tags PreDiagnose
// @Accept json
// @Produce json
// @Security BearerToken
// @Param code query string false "ICD Code"
// @Param description query string false "ICD Description"
// @Success 200 {object} responses.Global{data=[]responses.GetPreDiagnose}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/PreDiagnose/Search [get]
func (controller *PreDiagnoseControllerImpl) ReadPreDiagnose(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	diagnoseCode := ctx.Query("code")
	diagnoseDesc := ctx.Query("description")

	
	if diagnoseCode == "" && diagnoseDesc == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CODE & INVALID_DESCRIPTION",
		})
	}

	preDiagnoseList, err := controller.IcdService.ReadPreDiagnose(ctx.Context(), diagnoseCode, diagnoseDesc)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if preDiagnoseList == nil || len(*preDiagnoseList) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetPreDiagnose, 0, len(*preDiagnoseList))
	for _, icd := range *preDiagnoseList {
		preDiagnoseResponse := responses.GetPreDiagnose{
			Id:              icd.Id,
			ChapterDiagnose: *icd.ChapterDiagnose,
			DiagnoseCode:    *icd.DiagnoseCode,
			DiagnoseDesc:    *icd.DiagnoseDesc,
			CreatedDate:     *icd.CreatedDate,
		}
		response = append(response, preDiagnoseResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
