package controllers

import (
	"database/sql"
	"errors"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type PreAdmissionSubmittedFormController interface {
	PostPreAdmission(ctx *fiber.Ctx) error
	PutPreAdmission(ctx *fiber.Ctx) error
}

type PreAdmissionSubmittedFormControllerImpl struct {
	CaseService services.CaseService
}

func NewPreAdmissionSubmittedFormController(caseService services.CaseService) PreAdmissionSubmittedFormController {
	return &PreAdmissionSubmittedFormControllerImpl{
		CaseService: caseService,
	}
}

// @Summary Create pre admission form
// @Description Create pre admission form
// @Tags Pre Admission Submitted Form
// @Accept json
// @Produce json
// @Param body body requests.PostPreAdmission true "Pre Admission Submitted Form"
// @Security BearerToken
// @Success 200 {object} responses.Global
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/PreAdmissionSubmitedForm [post]
func (controller *PreAdmissionSubmittedFormControllerImpl) PostPreAdmission(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	request := *requests.NewPostPreAdmission()
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	request.CreatedDate = time.Now()

	// Ambil CreatedBy dari token autentikasi
	// createdBy, ok := ctx.Locals("user").(string)
	// if !ok || createdBy == "" {
	// 	return ctx.Status(fiber.StatusUnauthorized).JSON(responses.Global{
	// 		Message: "INVALID_CREATED_BY",
	// 	})
	// }
	// request.CreatedBy = createdBy

	if request.CreatedBy == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CREATED_BY",
		})
	}

	if request.MedicalServiceId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_MEDICAL_SERVICE_ID",
		})
	}

	if request.SubMedicalServiceId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_SUB_MEDICAL_SERVICE_ID",
		})
	}

	if request.PlanId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_PLAN_ID",
		})
	}

	if request.ProviderId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_PROVIDER_ID",
		})
	}

	if request.BeneficiaryId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_BENEFICIARY_ID",
		})
	}

	if request.ClaimTypeId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CLAIM_TYPE_ID",
		})
	}

	if request.CaseStatusId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_STATUS_ID",
		})
	}

	if request.CaseNo == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_NO",
		})
	}

	if request.AdmissionDate.IsZero() {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ADMISSION_DATE",
		})
	}

	// if request.RegistrationDate.IsZero() {
	// 	return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
	// 		Message: "INVALID_REGISTRATION_DATE",
	// 	})
	// }

	if request.RequestorTypeId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUESTOR_TYPE_ID",
		})
	}

	if request.CaseId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	if request.IsDeleted != 0 && request.IsDeleted != 1 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_IS_DELETED",
		})
	}

	if request.DoctorName == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_DOCTOR_NAME",
		})
	}

	if request.BeneficiaryPlanId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_BENEFICIARY_PLAN_ID",
		})
	}

	postPreAdmissionResponse, err := controller.CaseService.PostPreAdmission(ctx.Context(), request)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "FAILED_TO_CREATE_PRE_ADMISSION",
			Error:   err.Error(),
		})
	}

	response := *responses.NewPostPreAdmission()
	response.Id = postPreAdmissionResponse.Id
	response.MedicalServiceId = postPreAdmissionResponse.MedicalServiceId
	response.SubMedicalServiceId = postPreAdmissionResponse.SubMedicalServiceId
	response.PlanId = postPreAdmissionResponse.PlanId
	response.ProviderId = postPreAdmissionResponse.ProviderId
	response.BeneficiaryId = postPreAdmissionResponse.BeneficiaryId
	response.ClaimTypeId = postPreAdmissionResponse.ClaimTypeId
	response.CaseStatusId = postPreAdmissionResponse.CaseStatusId
	response.CaseNo = postPreAdmissionResponse.CaseNo
	response.AdmissionDate = postPreAdmissionResponse.AdmissionDate
	response.RegistrationDate = postPreAdmissionResponse.RegistrationDate
	response.Remarks = postPreAdmissionResponse.Remarks
	response.RequestorTypeId = postPreAdmissionResponse.RequestorTypeId
	response.CaseId = postPreAdmissionResponse.CaseId
	response.CreatedBy = postPreAdmissionResponse.CreateBy
	response.CreatedDate = postPreAdmissionResponse.CreateDate
	response.IsDeleted = postPreAdmissionResponse.IsDeleted
	response.DoctorName = postPreAdmissionResponse.DoctorName
	response.BeneficiaryPlanId = postPreAdmissionResponse.BeneficiaryPlanId

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Update pre admission form
// @Description Update pre admission form
// @Tags Pre Admission Submitted Form
// @Accept json
// @Produce json
// @Param caseId path int true "Case Id"
// @Param body body requests.PutPreAdmission true "Pre Admission Submitted Form"
// @Security BearerToken
// @Success 200 {object} responses.Global
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/PreAdmissionSubmitedForm/Update/{caseId} [put]
func (controller *PreAdmissionSubmittedFormControllerImpl) PutPreAdmission(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	caseId := ctx.Params("caseId")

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

	request := *requests.NewPutPreAdmission()
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	request.UpdatedDate = time.Now()

	// Ambil UpdatedBy dari sesi atau token autentikasi
	// updatedBy, ok := ctx.Locals("user").(string)
	// if !ok || updatedBy == "" {
	// 	return ctx.Status(fiber.StatusUnauthorized).JSON(responses.Global{
	// 		Message: "INVALID_UPDATED_BY",
	// 	})
	// }
	// request.UpdatedBy = updatedBy

	if request.UpdatedBy == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_UPDATED_BY",
		})
	}

	if request.MedicalServiceId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_MEDICAL_SERVICE_ID",
		})
	}

	if request.SubMedicalServiceId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_SUB_MEDICAL_SERVICE_ID",
		})
	}

	if request.PlanId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_PLAN_ID",
		})
	}

	if request.ProviderId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_PROVIDER_ID",
		})
	}

	if request.ClaimTypeId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CLAIM_TYPE_ID",
		})
	}

	if request.AdmissionDate.IsZero() {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ADMISSION_DATE",
		})
	}

	// if request.RegisterDate.IsZero() {
	// 	return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
	// 		Message: "INVALID_REGISTER_DATE",
	// 	})
	// }

	if request.DoctorName == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_DOCTOR_NAME",
		})
	}

	putPreAdmissionResponse, err := controller.CaseService.PutPreAdmission(ctx.Context(), parsedCaseId, request)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
				Message: "DATA_NOT_FOUND",
			})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "FAILED_TO_UPDATE_PRE_ADMISSION",
			Error:   err.Error(),
		})
	}

	response := *responses.NewPutPreAdmission()
	response.MedicalServiceId = putPreAdmissionResponse.MedicalServiceId
	response.SubMedicalServiceId = putPreAdmissionResponse.SubMedicalServiceId
	response.PlanId = putPreAdmissionResponse.PlanId
	response.ProviderId = putPreAdmissionResponse.ProviderId
	response.ClaimTypeId = putPreAdmissionResponse.ClaimTypeId
	response.AdmissionDate = putPreAdmissionResponse.AdmissionDate
	response.RegisterDate = putPreAdmissionResponse.RegistrationDate
	response.DoctorName = putPreAdmissionResponse.DoctorName
	response.Remarks = putPreAdmissionResponse.Remarks
	response.UpdatedBy = putPreAdmissionResponse.UpdateBy
	response.UpdatedDate = putPreAdmissionResponse.UpdateDate

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
