package controllers

import (
	"database/sql"
	"errors"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type PreAdmissionAssessmentController interface {
	PutPreAdmissionAssessment(ctx *fiber.Ctx) error
	PatchSubmitPreDiagnose(ctx *fiber.Ctx) error
	PostPreAdmissionAssessment(ctx *fiber.Ctx) error 
}

type PreAdmissionAssessmentControllerImpl struct {
	PreAdmissionAssessmentService services.PreAdmissionAssessmentService
	CaseService                   services.CaseService
}

func NewPreAdmissionAssessmentController(preAdmissionAssessmentService services.PreAdmissionAssessmentService, caseService services.CaseService) PreAdmissionAssessmentController {
	return &PreAdmissionAssessmentControllerImpl{
		PreAdmissionAssessmentService: preAdmissionAssessmentService,
		CaseService:                   caseService,
	}
}

// @Summary Update pre admission assessment
// @Description Update pre admission assessment
// @Tags Pre Admission
// @Accept json
// @Produce json
// @Param monitoringId query int true "Monitoring ID"
// @Param caseId query int true "Case ID"
// @Param body body requests.PutPreAdmissionAssessment true "Pre Admission Assessment"
// @Security BearerToken
// @Success 200 {object} responses.Global
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/PreAdmission/Assessment/Update [put]
func (controller *PreAdmissionAssessmentControllerImpl) PutPreAdmissionAssessment(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	requestMonitoringId := ctx.Query("monitoringId", "0")
	if requestMonitoringId == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_MONITORING_ID",
		})
	}

	parsedMonitoringId, err := strconv.Atoi(requestMonitoringId)
	if parsedMonitoringId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_MONITORING_ID",
		})
	}

	requestCaseId := ctx.Query("caseId")
	if requestCaseId == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	parsedCaseId, err := strconv.Atoi(requestCaseId)
	if parsedCaseId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	request := requests.PutPreAdmissionAssessment{}
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	request.UpdateDate = time.Now()
	request.CaseAssessment.UpdateDate = time.Now()
	if len(request.CaseRelatedCondition) > 0 {
		for i := range request.CaseRelatedCondition {
			request.CaseRelatedCondition[i].UpdateDate = time.Now()
		}
	} else {
		log.Println("No case_related_condition records to update")
	}

	putPreAdmissionAssessmentResponse, err := controller.PreAdmissionAssessmentService.PutPreAdmissionAssessment(ctx.Context(), parsedMonitoringId, parsedCaseId, request)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
				Message: "DATA_NOT_FOUND",
			})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "FAILED_TO_UPDATE_PRE_ADMISSION_ASSESSMENT",
			Error:   err.Error(),
		})
	}

	response := responses.NewPutPreAdmissionAssessment()
	response.Id = putPreAdmissionAssessmentResponse.CaseMonitoring.Id
	response.CaseId = putPreAdmissionAssessmentResponse.CaseMonitoring.CaseId
	response.Symptom = putPreAdmissionAssessmentResponse.CaseMonitoring.Symptom
	response.SymptomDate = putPreAdmissionAssessmentResponse.CaseMonitoring.SymptomDate
	response.Temperature = putPreAdmissionAssessmentResponse.CaseMonitoring.Temperature
	response.Pulse = putPreAdmissionAssessmentResponse.CaseMonitoring.Pulse
	response.Respiratory = putPreAdmissionAssessmentResponse.CaseMonitoring.Respiratory
	response.PressureSis = putPreAdmissionAssessmentResponse.CaseMonitoring.PressureSis
	response.PressureDis = putPreAdmissionAssessmentResponse.CaseMonitoring.PressureDis
	response.TherapyPlan = putPreAdmissionAssessmentResponse.CaseMonitoring.TherapyPlan
	response.MonitoringCategoryId = putPreAdmissionAssessmentResponse.CaseMonitoring.MonitoringCategoryId
	response.MonitoringDate = putPreAdmissionAssessmentResponse.CaseMonitoring.MonitoringDate
	response.MonitoringNote = putPreAdmissionAssessmentResponse.CaseMonitoring.MonitoringNote
	response.MonitoringTime = putPreAdmissionAssessmentResponse.CaseMonitoring.MonitoringTime
	response.GeneralCondition = putPreAdmissionAssessmentResponse.CaseMonitoring.GeneralCondition
	response.HospitalizeIndication = putPreAdmissionAssessmentResponse.CaseMonitoring.HospitalizeIndication
	response.Cause = putPreAdmissionAssessmentResponse.CaseMonitoring.Cause
	response.CreateBy = putPreAdmissionAssessmentResponse.CaseMonitoring.CreateBy
	response.CreateDate = putPreAdmissionAssessmentResponse.CaseMonitoring.CreateDate
	response.IsDeleted = putPreAdmissionAssessmentResponse.CaseMonitoring.IsDeleted
	response.CaseAssessment.RoomTypeId = putPreAdmissionAssessmentResponse.CaseAssessment.RoomTypeId
	response.CaseAssessment.RoomClassId = putPreAdmissionAssessmentResponse.CaseAssessment.RoomClassId
	response.CaseAssessment.MedicNo = putPreAdmissionAssessmentResponse.CaseAssessment.MedicNo
	response.CaseAssessment.RoomNo = putPreAdmissionAssessmentResponse.CaseAssessment.RoomNo
	response.CaseAssessment.Procedures = putPreAdmissionAssessmentResponse.CaseAssessment.Procedures
	response.CaseAssessment.PractitionerName = putPreAdmissionAssessmentResponse.CaseAssessment.PractitionerName
	response.CaseAssessment.RoomPrice = putPreAdmissionAssessmentResponse.CaseAssessment.RoomPrice
	response.CaseAssessment.CreateBy = putPreAdmissionAssessmentResponse.CaseAssessment.CreateBy
	response.CaseAssessment.CreateDate = putPreAdmissionAssessmentResponse.CaseAssessment.CreateDate
	for _, condition := range putPreAdmissionAssessmentResponse.PreAdmissionAssesment_CaseRelatedCondition {
		response.CaseRelatedCondition = append(response.CaseRelatedCondition, responses.PutPreAdmissionAssessment_CaseRelatedCondition{
			RelatedConditionId: condition.RelatedConditionId,
			IsDeleted:          condition.IsDeleted,
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Add Pre Diagnose
// @Description Add Pre Diagnose
// @Tags Pre Admission Assessment
// @Accept json
// @Produce json
// @Param caseId query int true "Case Id"
// @Param body body requests.PatchPreDiagnose true "Submit Pre Diagnose"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.PatchPreDiagnose}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/PreAdmissionAssessment/AddPreDiagnose [put]
func (controller *PreAdmissionAssessmentControllerImpl) PatchSubmitPreDiagnose(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	caseId := ctx.Query("caseId", "0")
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

	patchSubmitPreDiagnoseRequest := *models.NewDTO()

	patchSubmitPreDiagnoseRequest.Case.Id = parsedCaseId
	request := *requests.NewPatchPreDiagnose()
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	if request.InitialDiagnoseIcdId != nil {
		if *request.InitialDiagnoseIcdId <= 0 {
			patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcdId = nil
		} else {
			patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcdId = request.InitialDiagnoseIcdId
		}
	} else {
		patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcdId = nil
	}

	if request.InitialDiagnoseIcd2Id != nil {
		if *request.InitialDiagnoseIcd2Id < 0 {
			patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd2Id = nil
		} else {
			patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd2Id = request.InitialDiagnoseIcd2Id
		}
	} else {
		patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd2Id = nil
	}

	if request.InitialDiagnoseIcd3Id != nil {
		if *request.InitialDiagnoseIcd3Id < 0 {
			patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd3Id = nil
		} else {
			patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd3Id = request.InitialDiagnoseIcd3Id
		}
	} else {
		patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd3Id = nil
	}

	if request.InitialDiagnoseIcd4Id != nil {
		if *request.InitialDiagnoseIcd4Id < 0 {
			patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd4Id = nil
		} else {
			patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd4Id = request.InitialDiagnoseIcd4Id
		}
	} else {
		patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd4Id = nil
	}

	if request.InitialDiagnoseIcd5Id != nil {
		if *request.InitialDiagnoseIcd5Id < 0 {
			patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd5Id = nil
		} else {
			patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd5Id = request.InitialDiagnoseIcd5Id
		}
	} else {
		patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseIcd5Id = nil
	}

	if request.InitialDiagnoseDate != nil {
		patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseDate = request.InitialDiagnoseDate
	} else {
		patchSubmitPreDiagnoseRequest.Case.InitialDiagnoseDate = nil
	}

	patchSubmitPreDiagnoseResponse, err := controller.CaseService.PatchPreDiagnose(ctx.Context(), patchSubmitPreDiagnoseRequest)

	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
			Error:   err.Error(),
		})
	}

	if patchSubmitPreDiagnoseResponse.Case.Id == 0 {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
			Error:   "Cannot get updated case",
		})
	}

	response := make([]responses.PatchPreDiagnose, 0, 1)

	patchPreDiagnose := *responses.NewPatchPreDiagnose()
	patchPreDiagnose.CaseId = &patchSubmitPreDiagnoseResponse.Case.Id
	patchPreDiagnose.InitialDiagnoseIcdId = patchSubmitPreDiagnoseResponse.Case.InitialDiagnoseIcdId
	patchPreDiagnose.InitialDiagnoseIcd2Id = patchSubmitPreDiagnoseResponse.Case.InitialDiagnoseIcd2Id
	patchPreDiagnose.InitialDiagnoseIcd3Id = patchSubmitPreDiagnoseResponse.Case.InitialDiagnoseIcd3Id
	patchPreDiagnose.InitialDiagnoseIcd4Id = patchSubmitPreDiagnoseResponse.Case.InitialDiagnoseIcd4Id
	patchPreDiagnose.InitialDiagnoseIcd5Id = patchSubmitPreDiagnoseResponse.Case.InitialDiagnoseIcd5Id
	patchPreDiagnose.InitialDiagnoseDate = helpers.ToSQLDateTimeString(patchSubmitPreDiagnoseResponse.Case.InitialDiagnoseDate)
	response = append(response, patchPreDiagnose)

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Submit pre admission assessment
// @Description Submit pre admission assessment
// @Tags Pre Admission
// @Accept json
// @Produce json
// @Param body body requests.PostPreAdmissionAssessment true "Pre Admission Assessment"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.PostPreAdmissionAssessment}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/PreAdmission/Assessment/Submit [post]
func (controller *PreAdmissionAssessmentControllerImpl)PostPreAdmissionAssessment(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	request := requests.PostPreAdmissionAssessment{}
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	
	request.CaseMonitoring.CreateDate = time.Now()
	request.CaseAssessment.CreateDate = time.Now()
	if len(request.CaseRelatedCondition) > 0 {
		for i := range request.CaseRelatedCondition {
			request.CaseRelatedCondition[i].CreateDate = time.Now()
		}
	} else {
		log.Println("No case_related_condition records to create")
	}
	

	postPreAdmissionAssessmentResponse, err := controller.PreAdmissionAssessmentService.PostPreAdmissionAssessment(ctx.Context(), request)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "FAILED_TO_CREATE_PRE_ADMISSION_ASSESSMENT",
			Error:   err.Error(),
		})
	}
	log.Println("Error in PostPreAdmissionAssessment:", err)


	response := responses.NewPostPreAdmissionAssessment()
	response.CaseMonitoring = responses.PostPreAdmissionAssessment_CaseMonitoring{
		Id:                    postPreAdmissionAssessmentResponse.CaseMonitoring.Id,
		CaseId:                postPreAdmissionAssessmentResponse.CaseMonitoring.CaseId,
		Symptom:               postPreAdmissionAssessmentResponse.CaseMonitoring.Symptom,
		SymptomDate:           postPreAdmissionAssessmentResponse.CaseMonitoring.SymptomDate,
		Temperature:           postPreAdmissionAssessmentResponse.CaseMonitoring.Temperature,
		Pulse:                 postPreAdmissionAssessmentResponse.CaseMonitoring.Pulse,
		Respiratory:           postPreAdmissionAssessmentResponse.CaseMonitoring.Respiratory,
		PressureSis:           postPreAdmissionAssessmentResponse.CaseMonitoring.PressureSis,
		PressureDis:           postPreAdmissionAssessmentResponse.CaseMonitoring.PressureDis,
		TherapyPlan:           postPreAdmissionAssessmentResponse.CaseMonitoring.TherapyPlan,
		MonitoringCategoryId:  postPreAdmissionAssessmentResponse.CaseMonitoring.MonitoringCategoryId,
		MonitoringDate:        postPreAdmissionAssessmentResponse.CaseMonitoring.MonitoringDate,
		MonitoringNote:        postPreAdmissionAssessmentResponse.CaseMonitoring.MonitoringNote,
		MonitoringTime:        postPreAdmissionAssessmentResponse.CaseMonitoring.MonitoringTime,
		GeneralCondition:      postPreAdmissionAssessmentResponse.CaseMonitoring.GeneralCondition,
		HospitalizeIndication: postPreAdmissionAssessmentResponse.CaseMonitoring.HospitalizeIndication,
		Cause:                 postPreAdmissionAssessmentResponse.CaseMonitoring.Cause,
		CreateBy:              postPreAdmissionAssessmentResponse.CaseMonitoring.CreateBy,
		CreateDate:            postPreAdmissionAssessmentResponse.CaseMonitoring.CreateDate,
		IsDeleted:             postPreAdmissionAssessmentResponse.CaseMonitoring.IsDeleted,
	}

	response.CaseAssessment = responses.PostPreAdmissionAssessment_CaseAssessment{
		RoomTypeId:       postPreAdmissionAssessmentResponse.CaseAssessment.RoomTypeId,
		RoomClassId:      postPreAdmissionAssessmentResponse.CaseAssessment.RoomClassId,
		MedicNo:          postPreAdmissionAssessmentResponse.CaseAssessment.MedicNo,
		RoomNo:           postPreAdmissionAssessmentResponse.CaseAssessment.RoomNo,
		Procedures:       postPreAdmissionAssessmentResponse.CaseAssessment.Procedures,
		PractitionerName: postPreAdmissionAssessmentResponse.CaseAssessment.PractitionerName,
		RoomPrice:        postPreAdmissionAssessmentResponse.CaseAssessment.RoomPrice,
		CreateBy:         postPreAdmissionAssessmentResponse.CaseAssessment.CreateBy,
		CreateDate:       postPreAdmissionAssessmentResponse.CaseAssessment.CreateDate,
	}

	for _, condition := range postPreAdmissionAssessmentResponse.PreAdmissionAssesment_CaseRelatedCondition {
		response.CaseRelatedCondition = append(response.CaseRelatedCondition, responses.PostPreAdmissionAssessment_CaseRelatedCondition{
			RelatedConditionId: condition.RelatedConditionId,
			IsDeleted:          condition.IsDeleted,
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

