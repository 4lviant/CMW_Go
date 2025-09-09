package controllers

import (
	"database/sql"
	"errors"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type StatusApprovalController interface {
	GetStatusApproval(ctx *fiber.Ctx) error
	PutStatusApproval(ctx *fiber.Ctx) error
	GetStatusApprovalPreAdmission(ctx *fiber.Ctx) error
	GetStatusMonitoring(ctx *fiber.Ctx) error
}

type StatusApprovalControllerImpl struct {
	CaseService   services.CaseService
	StatusService services.StatusService
}

func NewStatusApprovalController(caseService services.CaseService, statusService services.StatusService) StatusApprovalController {
	return &StatusApprovalControllerImpl{
		CaseService:   caseService,
		StatusService: statusService,
	}
}

// @Summary Update status approval
// @Description Update status approval
// @Tags StatusApproval
// @Accept json
// @Produce json
// @Param caseId path int true "Case Id"
// @Param body body requests.PutStatusApproval true "Put Status Approval"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.PutStatusApproval}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/StatusApproval/{caseId} [put]
func (controller *StatusApprovalControllerImpl) PutStatusApproval(ctx *fiber.Ctx) error {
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

	request := *requests.NewPutStatusApproval()

	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	updateStatusApprovalRequest := *models.NewDTO()

	updateStatusApprovalRequest.Case.Id = parsedCaseId

	if request.StatusId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_STATUS_ID",
		})
	}
	updateStatusApprovalRequest.Case.Status.Id = request.StatusId

	if request.Reason == nil || *request.Reason == "" {
		updateStatusApprovalRequest.Case.Reason = nil
	} else {
		updateStatusApprovalRequest.Case.Reason = request.Reason
	}

	if request.UpdateBy == nil || *request.UpdateBy == "" {
		updateStatusApprovalRequest.Case.UpdateBy = nil
	} else {
		updateStatusApprovalRequest.Case.UpdateBy = request.UpdateBy
	}

	if request.UpdateDate == nil {
		updateStatusApprovalRequest.Case.UpdateDate = nil
	} else {
		updateStatusApprovalRequest.Case.UpdateDate = request.UpdateDate
	}

	updateStatusApprovalResponse, err := controller.CaseService.PutStatusApproval(ctx.Context(), updateStatusApprovalRequest)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
				Message: "DATA_NOT_FOUND",
			})
		} else {
			return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
				Message: "INTERNAL_SERVER_ERROR",
				Error:   err.Error(),
			})
		}
	}

	response := make([]responses.PutStatusApproval, 0, 1)

	putStatusApproval := *responses.NewPutStatusApproval()
	putStatusApproval.Id = updateStatusApprovalResponse.Case.Id
	putStatusApproval.CaseStatusId = updateStatusApprovalResponse.Case.Status.Id
	putStatusApproval.Reason = updateStatusApprovalResponse.Case.Reason
	putStatusApproval.UpdateBy = updateStatusApprovalResponse.Case.UpdateBy
	putStatusApproval.UpdateDate = helpers.ToSQLDateTimeString(updateStatusApprovalResponse.Case.UpdateDate)
	response = append(response, putStatusApproval)

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get status approval
// @Description Get status approval
// @Tags StatusApproval
// @Accept json
// @Produce json
// @Param caseId path int true "Case Id"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetStatusApproval}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/StatusApproval/Assessment/{caseId} [get]
func (controller *StatusApprovalControllerImpl) GetStatusApproval(ctx *fiber.Ctx) error {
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

	getStatusApprovalRequest := *models.NewDTO()

	getStatusApprovalRequest.Case.Id = parsedCaseId

	getStatusApprovalResponse, err := controller.StatusService.ReadStatusApproval(ctx.Context(), getStatusApprovalRequest)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getStatusApprovalResponse == nil || len(getStatusApprovalResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetStatusApproval, 0, len(getStatusApprovalResponse))

	for _, status := range getStatusApprovalResponse {
		getStatusApprovalResponse := responses.NewGetStatusApproval()
		getStatusApprovalResponse.Id = status.Id
		getStatusApprovalResponse.Name = status.Name
		getStatusApprovalResponse.Code = status.Code
		getStatusApprovalResponse.GroupName = status.GroupName

		response = append(response, *getStatusApprovalResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get status approval pre-admission
// @Description Get status approval pre-admission
// @Tags StatusApproval
// @Accept json
// @Produce json
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetStatusApprovalPreAdmission}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/StatusApproval/PreAdmission [get]
func (controller *StatusApprovalControllerImpl) GetStatusApprovalPreAdmission(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	getStatusApprovalPreAdmissionResponse, err := controller.StatusService.ReadStatusApprovalPreAdmission(ctx.Context())
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getStatusApprovalPreAdmissionResponse == nil || len(getStatusApprovalPreAdmissionResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetStatusApprovalPreAdmission, 0, len(getStatusApprovalPreAdmissionResponse))

	for _, status := range getStatusApprovalPreAdmissionResponse {
		getStatusApprovalPreAdmissionResponse := responses.NewGetStatusApprovalPreAdmission()
		getStatusApprovalPreAdmissionResponse.Id = status.Id
		getStatusApprovalPreAdmissionResponse.Name = status.Name
		getStatusApprovalPreAdmissionResponse.Code = status.Code
		getStatusApprovalPreAdmissionResponse.GroupName = status.GroupName

		response = append(response, *getStatusApprovalPreAdmissionResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get status monitoring
// @Description Get status cases
// @Tags Status
// @Accept json
// @Produce json
// @Param Id path int true "Id"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetStatusMonitoring}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Status/Cases/{Id} [get]
func (controller *StatusApprovalControllerImpl) GetStatusMonitoring(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	Id := ctx.Params("Id", "0")

	if Id == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ID",
		})
	}

	parsedId, err := strconv.Atoi(Id)

	if parsedId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ID",
		})
	}

	getStatusMonitoringRequest := *models.NewDTO()

	getStatusMonitoringRequest.Status.Id = parsedId

	getStatusMonitoringResponse, err := controller.StatusService.ReadStatusMonitoring(ctx.Context(), getStatusMonitoringRequest)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getStatusMonitoringResponse == nil || len(getStatusMonitoringResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetStatusMonitoring, 0, len(getStatusMonitoringResponse))

	for _, status := range getStatusMonitoringResponse {
		getStatusMonitoringResponse := responses.NewGetStatusMonitoring()
		getStatusMonitoringResponse.Id = status.Id
		getStatusMonitoringResponse.Name = status.Name
		getStatusMonitoringResponse.Code = status.Code

		response = append(response, *getStatusMonitoringResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
