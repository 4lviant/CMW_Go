package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type MonitoringController interface {
	PostMonitoringRecord(ctx *fiber.Ctx) error
	GetMonitoringByCaseId(ctx *fiber.Ctx) error
	PatchMonitoringRecord(ctx *fiber.Ctx) error
}

type MonitoringControllerImpl struct {
	MonitoringService services.MonitoringService
}

func NewMonitoringController(monitoringService services.MonitoringService) MonitoringController {
	return &MonitoringControllerImpl{
		MonitoringService: monitoringService,
	}
}

// @Summary Post Monitoring Record
// @Description Post Monitoring Record
// @Tags Monitoring
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Param body body requests.PostMonitoringRecord true "Post Monitoring Record"
// @Success 200 {object} responses.Global{data=responses.PostMonitoringRecords}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Monitoring/Record [post]
func (controller *MonitoringControllerImpl) PostMonitoringRecord(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	var request requests.PostMonitoringRecord
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	if request.CaseId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	request.CreatedDate = time.Now()
	request.UpdatedDate = time.Now()

	postMonitoringResponse, err := controller.MonitoringService.PostMonitoringRecord(ctx.Context(), request)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
			Error:   err.Error(),
		})
	}

	if postMonitoringResponse == nil {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := responses.NewPostMonitoringRecords()
	response.Id = postMonitoringResponse.Id
	response.CaseId = postMonitoringResponse.CaseId
	response.DateMonitoring = postMonitoringResponse.DateMonitoring
	response.ReceivedBy = postMonitoringResponse.ReceivedBy
	response.RoomBoard = postMonitoringResponse.RoomBoard
	response.Documents = postMonitoringResponse.Documents
	response.SpecialInstruction = postMonitoringResponse.SpecialInstruction
	response.EstimatedCost = postMonitoringResponse.EstimatedCost
	response.DoctorName = postMonitoringResponse.DoctorName
	response.ProviderOfficer = postMonitoringResponse.ProviderOfficer
	response.Subjective = postMonitoringResponse.Subjective
	response.Objective = postMonitoringResponse.Objective
	response.PrimaryDiagnose = postMonitoringResponse.PrimaryDiagnose
	response.SecondaryDiagnose = postMonitoringResponse.SecondaryDiagnose
	response.HospitalizeIndication = postMonitoringResponse.HospitalizeIndication
	response.CurrentTheraphy = postMonitoringResponse.CurrentTheraphy
	response.NextTheraphyPlan = postMonitoringResponse.NextTheraphyPlan
	response.CostCheck = postMonitoringResponse.CostCheck
	response.ActionPlan = postMonitoringResponse.ActionPlan
	response.ODCNuType = postMonitoringResponse.ODCNuType
	response.MedicalAdvice = postMonitoringResponse.MedicalAdvice
	response.CreatedBy = postMonitoringResponse.CreatedBy
	response.CreatedDate = postMonitoringResponse.CreatedDate
	response.UpdatedBy = postMonitoringResponse.UpdatedBy
	response.UpdatedDate = postMonitoringResponse.UpdatedDate

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get Monitoring By Case Id
// @Description Get Monitoring By Case Id
// @Tags Monitoring
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Param id path int true "Case ID"
// @Success 200 {object} responses.Global{data=responses.GetMonitoring}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Monitoring/{id} [get]
func (controller *MonitoringControllerImpl) GetMonitoringByCaseId(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	caseId := ctx.Params("id")
	if caseId == "" {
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

	currentMonitoring, recordMonitorings, err := controller.MonitoringService.ReadMonitoringByCaseId(ctx.Context(), parsedCaseId)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
			Error:   err.Error(),
		})
	}

	if currentMonitoring == nil && len(recordMonitorings) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := responses.NewGetMonitoring()

	if currentMonitoring != nil {
		currentMonitoringResponse := responses.NewGetMonitoring_MonitoringCurrent()
		currentMonitoringResponse.Id = currentMonitoring.Id
		currentMonitoringResponse.CaseId = currentMonitoring.CaseId
		currentMonitoringResponse.DateMonitoring = currentMonitoring.DateMonitoring
		currentMonitoringResponse.ReceivedBy = currentMonitoring.ReceivedBy
		currentMonitoringResponse.RoomBoard = currentMonitoring.RoomBoard
		currentMonitoringResponse.Documents = currentMonitoring.Documents
		currentMonitoringResponse.SpecialInstruction = currentMonitoring.SpecialInstruction
		currentMonitoringResponse.EstimatedCost = currentMonitoring.EstimatedCost
		currentMonitoringResponse.DoctorName = currentMonitoring.DoctorName
		currentMonitoringResponse.ProviderOfficer = currentMonitoring.ProviderOfficer
		currentMonitoringResponse.Subjective = currentMonitoring.Subjective
		currentMonitoringResponse.Objective = currentMonitoring.Objective
		currentMonitoringResponse.PrimaryDiagnose = currentMonitoring.PrimaryDiagnose
		currentMonitoringResponse.SecondaryDiagnose = currentMonitoring.SecondaryDiagnose
		currentMonitoringResponse.HospitalizeIndication = currentMonitoring.HospitalizeIndication
		currentMonitoringResponse.CurrentTheraphy = currentMonitoring.CurrentTheraphy
		currentMonitoringResponse.NextTheraphyPlan = currentMonitoring.NextTheraphyPlan
		currentMonitoringResponse.CostCheck = currentMonitoring.CostCheck
		currentMonitoringResponse.ActionPlan = currentMonitoring.ActionPlan
		currentMonitoringResponse.ODCNuType = currentMonitoring.ODCNuType
		currentMonitoringResponse.MedicalAdvice = currentMonitoring.MedicalAdvice
		currentMonitoringResponse.CreatedBy = currentMonitoring.CreatedBy
		currentMonitoringResponse.CreatedDate = currentMonitoring.CreatedDate
		currentMonitoringResponse.UpdatedBy = currentMonitoring.UpdatedBy
		currentMonitoringResponse.UpdatedDate = currentMonitoring.UpdatedDate
		response.CurrentMonitoring = *currentMonitoringResponse
	}

	// Pre-allocate slice with capacity
	response.MonitoringRecords = make([]responses.GetMonitoring_MonitoringRecord, 0, len(recordMonitorings))

	for _, recordMonitorings := range recordMonitorings {
		recordResponse := responses.NewGetMonitoring_MonitoringRecord()
		recordResponse.Id = recordMonitorings.Id
		recordResponse.CaseId = recordMonitorings.CaseId
		recordResponse.DateMonitoring = recordMonitorings.DateMonitoring
		recordResponse.ReceivedBy = recordMonitorings.ReceivedBy
		recordResponse.RoomBoard = recordMonitorings.RoomBoard
		recordResponse.Documents = recordMonitorings.Documents
		recordResponse.SpecialInstruction = recordMonitorings.SpecialInstruction
		recordResponse.EstimatedCost = recordMonitorings.EstimatedCost
		recordResponse.DoctorName = recordMonitorings.DoctorName
		recordResponse.ProviderOfficer = recordMonitorings.ProviderOfficer
		recordResponse.Subjective = recordMonitorings.Subjective
		recordResponse.Objective = recordMonitorings.Objective
		recordResponse.PrimaryDiagnose = recordMonitorings.PrimaryDiagnose
		recordResponse.SecondaryDiagnose = recordMonitorings.SecondaryDiagnose
		recordResponse.HospitalizeIndication = recordMonitorings.HospitalizeIndication
		recordResponse.CurrentTheraphy = recordMonitorings.CurrentTheraphy
		recordResponse.NextTheraphyPlan = recordMonitorings.NextTheraphyPlan
		recordResponse.CostCheck = recordMonitorings.CostCheck
		recordResponse.ActionPlan = recordMonitorings.ActionPlan
		recordResponse.ODCNuType = recordMonitorings.ODCNuType
		recordResponse.MedicalAdvice = recordMonitorings.MedicalAdvice
		recordResponse.CreatedBy = recordMonitorings.CreatedBy
		recordResponse.CreatedDate = recordMonitorings.CreatedDate
		recordResponse.UpdatedBy = recordMonitorings.UpdatedBy
		recordResponse.UpdatedDate = recordMonitorings.UpdatedDate

		response.MonitoringRecords = append(response.MonitoringRecords, *recordResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Patch Monitoring Record
// @Description Patch Monitoring Record
// @Tags Monitoring
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Param id path int true "Monitoring Record ID"
// @Param caseId query int true "Case ID"
// @Param body body requests.PatchMonitoringRecord true "Patch Monitoring Record"
// @Success 200 {object} responses.Global{data=responses.PatchMonitoringRecords}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Monitoring/Record/{id} [patch]
func (controller *MonitoringControllerImpl) PatchMonitoringRecord(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	id, err := ctx.ParamsInt("id")
	if err != nil || id <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_MONITORING_ID",
		})
	}

	caseId, err := strconv.Atoi(ctx.Query("caseId"))
	if err != nil || caseId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	var request requests.PatchMonitoringRecord
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	request.UpdatedDate = time.Now()

	monitoringRecord, err := controller.MonitoringService.PatchMonitoringRecord(ctx.Context(), id, caseId, request)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
			Error:   err.Error(),
		})
	}

	if monitoringRecord == nil {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := responses.NewPatchMonitoringRecords()
	response.Id = monitoringRecord.Id
	response.CaseId = monitoringRecord.CaseId
	response.DateMonitoring = monitoringRecord.DateMonitoring
	response.ReceivedBy = monitoringRecord.ReceivedBy
	response.RoomBoard = monitoringRecord.RoomBoard
	response.Documents = monitoringRecord.Documents
	response.SpecialInstruction = monitoringRecord.SpecialInstruction
	response.EstimatedCost = monitoringRecord.EstimatedCost
	response.DoctorName = monitoringRecord.DoctorName
	response.ProviderOfficer = monitoringRecord.ProviderOfficer
	response.Subjective = monitoringRecord.Subjective
	response.Objective = monitoringRecord.Objective
	response.PrimaryDiagnose = monitoringRecord.PrimaryDiagnose
	response.SecondaryDiagnose = monitoringRecord.SecondaryDiagnose
	response.HospitalizeIndication = monitoringRecord.HospitalizeIndication
	response.CurrentTheraphy = monitoringRecord.CurrentTheraphy
	response.NextTheraphyPlan = monitoringRecord.NextTheraphyPlan
	response.CostCheck = monitoringRecord.CostCheck
	response.ActionPlan = monitoringRecord.ActionPlan
	response.ODCNuType = monitoringRecord.ODCNuType
	response.MedicalAdvice = monitoringRecord.MedicalAdvice
	response.CreatedBy = monitoringRecord.CreatedBy
	response.CreatedDate = monitoringRecord.CreatedDate
	response.UpdatedBy = monitoringRecord.UpdatedBy
	response.UpdatedDate = monitoringRecord.UpdatedDate

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
