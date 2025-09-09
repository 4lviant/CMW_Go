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

type ActivityController interface {
	GetActivities(ctx *fiber.Ctx) error
	GetActivity(ctx *fiber.Ctx) error
	PostActivity(ctx *fiber.Ctx) error
	PatchActivity(ctx *fiber.Ctx) error
	GetActivityRemarks(ctx *fiber.Ctx) error
	PostActivityRemark(ctx *fiber.Ctx) error
	GetActivityDocumentChecklists(ctx *fiber.Ctx) error
	PostActivityDocumentChecklist(ctx *fiber.Ctx) error
	PatchActivityDocumentChecklist(ctx *fiber.Ctx) error
	ReadActivityDocChecklistSec(ctx *fiber.Ctx) error
}

type ActivityControllerImpl struct {
	ActivityService services.ActivityService
	CaseService     services.CaseService
	DocumentService services.DocumentService
}

func NewActivityController(activityService services.ActivityService, caseService services.CaseService, documentService services.DocumentService) ActivityController {
	return &ActivityControllerImpl{
		ActivityService: activityService,
		CaseService:     caseService,
		DocumentService: documentService,
	}
}

// @Summary Get activities test
// @Description Retrieve a list of activities
// @Tags Activity
// @Accept json
// @Produce json
// @Param statusID query int true "Status ID"
// @Param caseID query int true "Case ID"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetActivity}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Activity [get]
func (controller *ActivityControllerImpl) GetActivities(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	statusId := ctx.Query("statusID", "0")
	caseId := ctx.Query("caseID", "0")

	if statusId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_STATUS_ID",
		})
	}

	if caseId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_STATUS_ID",
		})
	}

	parsedStatusId, err := strconv.Atoi(statusId)

	if parsedStatusId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_STATUS_ID",
		})
	}

	parsedCaseId, err := strconv.Atoi(caseId)

	if parsedCaseId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	readActivitiesResponse, err := controller.ActivityService.ReadActivities(ctx.Context(), parsedStatusId, parsedCaseId)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "READ_ACTIVITIES_FAILED",
			Error:   err.Error(),
		})
	}

	if len(readActivitiesResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "ACTIVITIES_NOT_FOUND",
		})
	}

	response := make([]responses.GetActivity, 0, len(readActivitiesResponse))

	for _, readActivityResponse := range readActivitiesResponse {
		activity := *responses.NewGetActivity()
		activity.Id = readActivityResponse.Activity.Id
		activity.Case.Id = readActivityResponse.Activity.Case.Id
		activity.ActivityProcess = readActivityResponse.Activity.ActivityProcess
		activity.ActivityCategory.Id = readActivityResponse.Activity.ActivityCategory.Id
		activity.ActivityCategory.Name = readActivityResponse.Activity.ActivityCategory.Name
		activity.ActivitySubject.Id = readActivityResponse.Activity.ActivitySubject.Id
		activity.ActivitySubject.Name = readActivityResponse.Activity.ActivitySubject.Name
		activity.ActivityStatus.Id = readActivityResponse.Activity.ActivityStatus.Id
		activity.ActivityStatus.Name = &readActivityResponse.Activity.ActivityStatus.Name
		activity.Notes = readActivityResponse.Activity.Notes
		activity.RemarkCount = func() *int {
			remarkCount := readActivityResponse.Activity.RemarkCount
			return &remarkCount
		}()
		response = append(response, activity)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get activity
// @Description Retrieve an activity
// @Tags Activity
// @Accept json
// @Produce json
// @Param activityId path int true "Activity ID"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=responses.GetActivity}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Activity/{activityId} [get]
func (controller *ActivityControllerImpl) GetActivity(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	activityId := ctx.Params("activityId", "0")

	if activityId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	parsedActivityId, err := strconv.Atoi(activityId)

	if parsedActivityId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	readActivityResponse, err := controller.ActivityService.ReadActivityById(ctx.Context(), parsedActivityId)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
				Message: "ACTIVITY_NOT_FOUND",
			})
		} else {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "READ_ACTIVITY_FAILED",
				Error:   err.Error(),
			})
		}
	}

	if readActivityResponse.Activity.Id <= 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "ACTIVITY_NOT_FOUND",
		})
	}

	response := *responses.NewGetActivity()
	response.Id = readActivityResponse.Activity.Id
	response.Case.Id = readActivityResponse.Activity.Case.Id
	response.ActivityProcess = readActivityResponse.Activity.ActivityProcess
	response.ActivityCategory.Id = readActivityResponse.Activity.ActivityCategory.Id
	response.ActivityCategory.Name = readActivityResponse.Activity.ActivityCategory.Name
	response.ActivitySubject.Id = readActivityResponse.Activity.ActivitySubject.Id
	response.ActivitySubject.Name = readActivityResponse.Activity.ActivitySubject.Name
	response.Notes = readActivityResponse.Activity.Notes
	response.ActivityStatus.Id = readActivityResponse.Activity.ActivityStatus.Id
	response.ActivityStatus.Name = &readActivityResponse.Activity.ActivityStatus.Name
	// response.RemarkCount = readActivityResponse.Activity.RemarkCount

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Create activity
// @Description Create activity
// @Tags Activity
// @Accept  json
// @Produce  json
// @Param body body requests.PostActivity true "Post Activity"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=responses.PostActivity}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Activity [post]
func (controller *ActivityControllerImpl) PostActivity(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	request := *requests.NewPostActivity()

	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	createActivityRequest := *models.NewDTO()

	// required
	if request.CaseId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}
	createActivityRequest.Case.Id = request.CaseId

	// required
	if len(request.ActivityProcess) <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_PROCESS",
		})
	}
	createActivityRequest.Activity.ActivityProcess = request.ActivityProcess

	// required
	if request.ActivityCategoryId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_CATEGORY_ID",
		})
	}
	createActivityRequest.ActivityCategory.Id = request.ActivityCategoryId

	// required
	if request.ActivitySubjectId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_SUBJECT_ID",
		})
	}
	createActivityRequest.ActivitySubject.Id = request.ActivitySubjectId

	// required
	if len(request.Notes) <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_NOTES",
		})
	}
	createActivityRequest.Activity.Notes = request.Notes

	// required
	if request.ActivityStatusId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_STATUS_ID",
		})
	}
	createActivityRequest.ActivityStatus.Id = request.ActivityStatusId

	// optional
	if request.CreatedDate != nil {
		createActivityRequest.Activity.CreatedDate = request.CreatedDate
		createActivityRequest.Activity.OpenDate = request.CreatedDate
	} else {
		currentTime := helpers.CurrentTime()
		createActivityRequest.Activity.CreatedDate = currentTime
		createActivityRequest.Activity.OpenDate = currentTime
	}

	// optional
	if request.CreatedBy != nil {
		if len(*request.CreatedBy) <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_CREATED_BY",
			})
		}
		createActivityRequest.Activity.CreatedBy = request.CreatedBy
		createActivityRequest.Activity.OpenUser = request.CreatedBy
	} else {
		createActivityRequest.Activity.CreatedBy = nil
		createActivityRequest.Activity.OpenUser = nil
	}

	if isCaseExist, _ := controller.CaseService.IsCaseExist(ctx.Context(), request.CaseId); !isCaseExist {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "CASE_NOT_FOUND",
		})
	}

	if isActivityCategoryExist, _ := controller.ActivityService.IsActivityCategoryExist(ctx.Context(), request.ActivityCategoryId); !isActivityCategoryExist {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "ACTIVITY_CATEGORY_NOT_FOUND",
		})
	}

	if isActivitySubjectExist, _ := controller.ActivityService.IsActivitySubjectExist(ctx.Context(), request.ActivitySubjectId); !isActivitySubjectExist {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "ACTIVITY_SUBJECT_NOT_FOUND",
		})
	}

	if isActivityStatusExist, _ := controller.ActivityService.IsActivityStatusExist(ctx.Context(), request.ActivityStatusId); !isActivityStatusExist {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "ACTIVITY_STATUS_NOT_FOUND",
		})
	}

	createActivityResponse, err := controller.ActivityService.CreateActivity(ctx.Context(), createActivityRequest)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "CREATE_ACTIVITY_FAILED",
			Error:   err.Error(),
		})
	}

	if createActivityResponse.Activity.Id == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "CREATE_ACTIVITY_FAILED",
		})
	}

	response := *responses.NewPostActivity()
	response.Id = createActivityResponse.Activity.Id
	response.Case.Id = createActivityResponse.Activity.Case.Id
	response.ActivityProcess = createActivityResponse.Activity.ActivityProcess
	response.ActivityCategory.Id = createActivityResponse.Activity.ActivityCategory.Id
	response.ActivityCategory.Name = createActivityResponse.Activity.ActivityCategory.Name
	response.ActivitySubject.Id = createActivityResponse.Activity.ActivitySubject.Id
	response.ActivitySubject.Name = createActivityResponse.Activity.ActivitySubject.Name
	response.Notes = createActivityResponse.Activity.Notes
	response.ActivityStatus.Id = createActivityResponse.Activity.ActivityStatus.Id
	response.ActivityStatus.Name = createActivityResponse.Activity.ActivityStatus.Name
	response.ActivityStatus.Code = createActivityResponse.Activity.ActivityStatus.Code
	response.ActivityStatus.GroupName = createActivityResponse.Activity.ActivityStatus.GroupName
	response.ActivityStatus.StatusDesc = createActivityResponse.Activity.ActivityStatus.StatusDesc
	response.CreatedDate = helpers.ToSQLDateTimeString(createActivityResponse.Activity.CreatedDate)
	response.CreatedBy = createActivityResponse.Activity.CreatedBy

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Patch activity
// @Description Patch activity
// @Tags Activity
// @Accept  json
// @Produce  json
// @Param activityId path int true "Activity ID"
// @Param body body requests.PatchActivity true "Patch Activity"
// @Security BearerToken
// @Success 200 {object} responses.Global
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Activity/{activityId} [patch]
func (controller *ActivityControllerImpl) PatchActivity(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	activityId := ctx.Params("activityId", "0")

	if activityId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	parsedActivityId, err := strconv.Atoi(activityId)

	if parsedActivityId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	request := *requests.NewPatchActivity()

	if err = ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	patchActivityRequest := *models.NewDTO()

	// TODO: Instead of id, use the code of the status
	validActivityStatusIds := map[int]bool{
		// old
		// 156: true, // Open (code: AC_1)
		// 157: true, // In Progress  (code: AC_2)
		// 158: true, // Done (code: AC_3)

		// new (temp)
		160: true, // Open (code: AC_1)
		165: true, // In Progress  (code: AC_2)
		166: true, // Done (code: AC_3)
	}

	// required
	if request.ActivityStatusId <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_STATUS_ID",
		})
	}
	if !validActivityStatusIds[request.ActivityStatusId] {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_STATUS_ID",
		})
	}
	patchActivityRequest.ActivityStatus.Id = request.ActivityStatusId

	// required
	switch request.ActivityStatusId {
	case 160:
		if request.OpenUser == nil || len(*request.OpenUser) <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_OPEN_USER",
			})
		}
		patchActivityRequest.Activity.OpenUser = request.OpenUser
	case 165:
		if request.InProgressUser == nil || len(*request.InProgressUser) <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_IN_PROGRESS_USER",
			})
		}
		patchActivityRequest.Activity.InProgressUser = request.InProgressUser
	case 166:
		if request.DoneUser == nil || len(*request.DoneUser) <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_DONE_USER",
			})
		}
		patchActivityRequest.Activity.DoneUser = request.DoneUser
	}

	if isActivityExist, _ := controller.ActivityService.IsActivityExist(ctx.Context(), parsedActivityId); !isActivityExist {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "ACTIVITY_NOT_FOUND",
		})
	}

	patchActivityResponse, err := controller.ActivityService.PatchActivity(ctx.Context(), parsedActivityId, patchActivityRequest)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "PATCH_ACTIVITY_FAILED",
			Error:   err.Error(),
		})
	}

	if patchActivityResponse.Activity.Id == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "PATCH_ACTIVITY_FAILED",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
	})
}

// @Summary Get activity remarks
// @Description Retrieve a list of activity remarks
// @Tags Activity
// @Accept json
// @Produce json
// @Param activityId path int true "Activity ID"
// @Security BearerToken
// @Success 200 {object} responses.Global
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Activity/{activityId}/Remark [get]
func (controller *ActivityControllerImpl) GetActivityRemarks(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	activityId := ctx.Params("activityId", "0")

	if activityId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	parsedActivityId, err := strconv.Atoi(activityId)

	if parsedActivityId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	readActivityRemarksResponse, err := controller.ActivityService.ReadActivityRemarks(ctx.Context(), parsedActivityId)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "READ_ACTIVITY_REMARKS_FAILED",
		})
	}

	if len(readActivityRemarksResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetActivityRemark, 0, len(readActivityRemarksResponse))

	for _, readActivityRemarkResponse := range readActivityRemarksResponse {
		activityRemark := *responses.NewGetActivityRemark()
		activityRemark.Id = readActivityRemarkResponse.ActivityRemark.Id
		activityRemark.Activity.Id = readActivityRemarkResponse.ActivityRemark.Activity.Id
		activityRemark.Caller = readActivityRemarkResponse.ActivityRemark.Caller
		activityRemark.CallerContact = readActivityRemarkResponse.ActivityRemark.CallerContact
		activityRemark.Remark = readActivityRemarkResponse.ActivityRemark.Remark
		activityRemark.CreatedDate = helpers.ToSQLDateTimeString(readActivityRemarkResponse.ActivityRemark.CreatedDate)
		activityRemark.CreatedBy = readActivityRemarkResponse.ActivityRemark.CreatedBy
		response = append(response, activityRemark)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Post activity remark
// @Description Post activity remark
// @Tags Activity
// @Accept  json
// @Produce  json
// @Param activityId path int true "Activity ID"
// @Param body body requests.PostActivityRemark true "Post Activity Remark"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=responses.PostActivityRemark}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Activity/{activityId}/Remark [post]
func (controller *ActivityControllerImpl) PostActivityRemark(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	activityId := ctx.Params("activityId", "0")

	if activityId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	parsedActivityId, err := strconv.Atoi(activityId)

	if parsedActivityId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	request := *requests.NewPostActivityRemark()

	if err = ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	activityRemarkRequest := *models.NewDTO()

	// required
	if len(request.Caller) <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CALLER",
		})
	} else {
		activityRemarkRequest.ActivityRemark.Caller = &request.Caller
	}

	// optional
	if request.CallerContact != nil {
		if len(*request.CallerContact) <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_CALLER_CONTACT",
			})
		}
		activityRemarkRequest.ActivityRemark.CallerContact = request.CallerContact
	}

	// required
	if len(request.Remark) <= 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REMARK",
		})
	} else {
		activityRemarkRequest.ActivityRemark.Remark = &request.Remark
	}

	// optional
	if request.CreatedDate != nil {
		activityRemarkRequest.ActivityRemark.CreatedDate = request.CreatedDate
	} else {
		activityRemarkRequest.ActivityRemark.CreatedDate = helpers.CurrentTime()
	}

	// optional
	if request.CreatedBy != nil {
		if len(*request.CreatedBy) <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_CREATED_BY",
			})
		}
		activityRemarkRequest.ActivityRemark.CreatedBy = request.CreatedBy
	}

	if isActivityExist, _ := controller.ActivityService.IsActivityExist(ctx.Context(), parsedActivityId); !isActivityExist {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "ACTIVITY_NOT_FOUND",
		})
	}

	createActivityRemarkResponse, err := controller.ActivityService.CreateActivityRemark(ctx.Context(), activityRemarkRequest, parsedActivityId)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "CREATE_ACTIVITY_REMARK_FAILED",
			Error:   err.Error(),
		})
	}

	if createActivityRemarkResponse.ActivityRemark.Id == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "CREATE_ACTIVITY_REMARK_FAILED",
		})
	}

	response := *responses.NewPostActivityRemark()
	response.Id = createActivityRemarkResponse.ActivityRemark.Id
	response.Activity.Id = createActivityRemarkResponse.ActivityRemark.Activity.Id
	response.Caller = createActivityRemarkResponse.ActivityRemark.Caller
	response.CallerContact = createActivityRemarkResponse.ActivityRemark.CallerContact
	response.Remark = createActivityRemarkResponse.ActivityRemark.Remark
	response.CreatedDate = helpers.ToSQLDateTimeString(createActivityRemarkResponse.ActivityRemark.CreatedDate)
	response.CreatedBy = createActivityRemarkResponse.ActivityRemark.CreatedBy

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Post document checklist
// @Description Post document checklist
// @Tags Activity
// @Accept  json
// @Produce  json
// @Param activityId path int true "Activity ID"
// @Param body body requests.PostActivityDocumentChecklist true "Post Document Checklist"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=responses.PostActivityDocumentChecklist}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Activity/{activityId}/DocumentChecklist [post]
func (controller *ActivityControllerImpl) PostActivityDocumentChecklist(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	activityId := ctx.Params("activityId", "0")

	if activityId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	parsedActivityId, err := strconv.Atoi(activityId)

	if parsedActivityId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	request := *requests.NewPostActivityDocumentChecklist()

	if err = ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	activityDocumentChecklistRequest := *models.NewDTO()

	// optional
	if request.DocSectionId != nil {
		if *request.DocSectionId <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_DOC_SECTION_ID",
			})
		}
		activityDocumentChecklistRequest.DocSection.Id = request.DocSectionId
	} else {
		activityDocumentChecklistRequest.DocSection.Id = nil
	}

	// optional
	if request.DocCategoryId != nil {
		if *request.DocCategoryId <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_DOC_CATEGORY_ID",
			})
		}
		activityDocumentChecklistRequest.DocCategory.Id = request.DocCategoryId
	} else {
		activityDocumentChecklistRequest.DocCategory.Id = nil
	}

	// optional
	if request.DocTypeId != nil {
		if *request.DocTypeId <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_DOC_TYPE_ID",
			})
		}
		activityDocumentChecklistRequest.DocType.Id = request.DocTypeId
	} else {
		activityDocumentChecklistRequest.DocType.Id = nil
	}

	currentTime := helpers.CurrentTime()

	// optional
	if request.CreatedDate != nil {
		activityDocumentChecklistRequest.ActivityDocChecklist.CreatedDate = request.CreatedDate
	} else {
		activityDocumentChecklistRequest.ActivityDocChecklist.CreatedDate = currentTime
	}

	// optional
	if request.CreatedBy != nil {
		if len(*request.CreatedBy) <= 0 {
			return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
				Message: "INVALID_CREATED_BY",
			})
		}
		activityDocumentChecklistRequest.ActivityDocChecklist.CreatedBy = request.CreatedBy
	} else {
		activityDocumentChecklistRequest.ActivityDocChecklist.CreatedBy = nil
	}

	// optional
	if request.IsMarked != nil {
		if *request.IsMarked {
			activityDocumentChecklistRequest.ActivityDocChecklist.MarkedBy = activityDocumentChecklistRequest.ActivityDocChecklist.CreatedBy
			activityDocumentChecklistRequest.ActivityDocChecklist.MarkedDate = activityDocumentChecklistRequest.ActivityDocChecklist.CreatedDate
		}
		activityDocumentChecklistRequest.ActivityDocChecklist.IsMarked = request.IsMarked
	}

	if isActivityExist, _ := controller.ActivityService.IsActivityExist(ctx.Context(), parsedActivityId); !isActivityExist {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "ACTIVITY_NOT_FOUND",
		})
	}

	if request.DocCategoryId != nil {
		if isDocCategoryExist, _ := controller.DocumentService.IsDocCategoryExist(ctx.Context(), *request.DocCategoryId); !isDocCategoryExist {
			return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
				Message: "DOC_CATEGORY_NOT_FOUND",
			})
		}
	}

	if request.DocSectionId != nil {
		if isDocSectionExist, _ := controller.DocumentService.IsDocSectionExist(ctx.Context(), *request.DocSectionId); !isDocSectionExist {
			return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
				Message: "DOC_SECTION_NOT_FOUND",
			})
		}
	}

	if request.DocTypeId != nil {
		if isDocTypeExist, _ := controller.DocumentService.IsDocTypeExist(ctx.Context(), *request.DocTypeId); !isDocTypeExist {
			return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
				Message: "DOC_TYPE_NOT_FOUND",
			})
		}
	}

	createActivityDocumentChecklistResponse, err := controller.ActivityService.CreateActivityDocumentChecklist(ctx.Context(), activityDocumentChecklistRequest, parsedActivityId)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "CREATE_ACTIVITY_DOC_CHECKLIST_FAILED",
			Error:   err.Error(),
		})
	}

	if createActivityDocumentChecklistResponse.ActivityDocChecklist.Id <= 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "CREATE_ACTIVITY_DOC_CHECKLIST_FAILED",
		})
	}

	response := *responses.NewPostActivityDocumentChecklist()
	response.Id = createActivityDocumentChecklistResponse.ActivityDocChecklist.Id
	response.Activity.Id = createActivityDocumentChecklistResponse.ActivityDocChecklist.Activity.Id
	response.DocSection.Id = createActivityDocumentChecklistResponse.ActivityDocChecklist.DocSection.Id
	response.DocSection.Name = createActivityDocumentChecklistResponse.ActivityDocChecklist.DocSection.Name
	response.DocCategory.Id = createActivityDocumentChecklistResponse.ActivityDocChecklist.DocCategory.Id
	response.DocCategory.Name = createActivityDocumentChecklistResponse.ActivityDocChecklist.DocCategory.Name
	response.DocType.Id = createActivityDocumentChecklistResponse.ActivityDocChecklist.DocType.Id
	response.DocType.Name = createActivityDocumentChecklistResponse.ActivityDocChecklist.DocType.Name
	response.IsMarked = createActivityDocumentChecklistResponse.ActivityDocChecklist.IsMarked
	response.CreatedDate = helpers.ToSQLDateTimeString(createActivityDocumentChecklistResponse.ActivityDocChecklist.CreatedDate)
	response.CreatedBy = createActivityDocumentChecklistResponse.ActivityDocChecklist.CreatedBy
	response.MarkedDate = helpers.ToSQLDateTimeString(createActivityDocumentChecklistResponse.ActivityDocChecklist.MarkedDate)
	response.MarkedBy = createActivityDocumentChecklistResponse.ActivityDocChecklist.MarkedBy

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get document checklist
// @Description Retrieve a list of document checklist
// @Tags Activity
// @Accept json
// @Produce json
// @Param activityId path int true "Activity ID"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetActivityDocChecklist}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Activity/{activityId}/DocumentChecklist [get]
func (controller *ActivityControllerImpl) GetActivityDocumentChecklists(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	activityId := ctx.Params("activityId", "0")

	if activityId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	parsedActivityId, err := strconv.Atoi(activityId)

	if parsedActivityId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	readDocumentChecklistsResponse, err := controller.ActivityService.ReadActivityDocumentChecklists(ctx.Context(), parsedActivityId)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "READ_ACTIVITY_DOC_CHECKLISTS_FAILED",
			Error:   err.Error(),
		})
	}

	if len(readDocumentChecklistsResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetActivityDocChecklist, 0, len(readDocumentChecklistsResponse))

	for _, readDocumentChecklistResponse := range readDocumentChecklistsResponse {
		activityDocChecklist := *responses.NewGetActivityDocChecklist()
		activityDocChecklist.Id = readDocumentChecklistResponse.ActivityDocChecklist.Id
		activityDocChecklist.Activity.Id = readDocumentChecklistResponse.ActivityDocChecklist.Activity.Id
		activityDocChecklist.DocSection.Id = *readDocumentChecklistResponse.ActivityDocChecklist.DocSection.Id
		activityDocChecklist.DocSection.Name = readDocumentChecklistResponse.ActivityDocChecklist.DocSection.Name
		activityDocChecklist.DocCategory.Id = *readDocumentChecklistResponse.ActivityDocChecklist.DocCategory.Id
		activityDocChecklist.DocCategory.Name = readDocumentChecklistResponse.ActivityDocChecklist.DocCategory.Name
		activityDocChecklist.DocType.Id = *readDocumentChecklistResponse.ActivityDocChecklist.DocType.Id
		activityDocChecklist.DocType.Name = readDocumentChecklistResponse.ActivityDocChecklist.DocType.Name
		activityDocChecklist.IsMarked = readDocumentChecklistResponse.ActivityDocChecklist.IsMarked
		activityDocChecklist.CreatedDate = helpers.ToSQLDateTimeString(readDocumentChecklistResponse.ActivityDocChecklist.CreatedDate)
		activityDocChecklist.CreatedBy = readDocumentChecklistResponse.ActivityDocChecklist.CreatedBy
		activityDocChecklist.MarkedDate = helpers.ToSQLDateTimeString(readDocumentChecklistResponse.ActivityDocChecklist.MarkedDate)
		activityDocChecklist.MarkedBy = readDocumentChecklistResponse.ActivityDocChecklist.MarkedBy
		response = append(response, activityDocChecklist)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Patch document checklist
// @Description Patch document checklist
// @Tags Activity
// @Accept json
// @Produce json
// @Param activityId path int true "Activity ID"
// @Param activityDocChecklistId path int true "Activity Doc Checklist ID"
// @Param body body requests.PatchDocumentChecklist true "Patch Document Checklist"
// @Security BearerToken
// @Success 200 {object} responses.Global
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Activity/{activityId}/DocumentChecklist/{activityDocChecklistId} [patch]
func (controller *ActivityControllerImpl) PatchActivityDocumentChecklist(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	activityId := ctx.Params("activityId", "0")
	activityDocChecklistId := ctx.Params("activityDocChecklistId", "0")

	if activityId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	if activityDocChecklistId == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_DOC_CHECKLIST_ID",
		})
	}

	parsedActivityId, err := strconv.Atoi(activityId)

	if parsedActivityId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	parsedActivityDocChecklistId, err := strconv.Atoi(activityDocChecklistId)

	if parsedActivityDocChecklistId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_DOC_CHECKLIST_ID",
		})
	}

	request := *requests.NewPatchDocumentChecklist()

	if err = ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
		})
	}

	patchActivityDocChecklistRequest := *models.NewDTO()

	patchActivityDocChecklistRequest.Activity.Id = parsedActivityId
	patchActivityDocChecklistRequest.ActivityDocChecklist.Id = parsedActivityDocChecklistId

	// optional
	if request.IsMarked != nil {
		if !*request.IsMarked {
			patchActivityDocChecklistRequest.ActivityDocChecklist.MarkedBy = nil
			patchActivityDocChecklistRequest.ActivityDocChecklist.MarkedDate = nil
		} else {
			// optional
			if request.MarkedBy != nil && len(*request.MarkedBy) <= 0 {
				return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
					Message: "INVALID_MARKED_BY",
				})
			}
			patchActivityDocChecklistRequest.ActivityDocChecklist.MarkedBy = request.MarkedBy

			// optional
			if request.MarkedDate != nil {
				patchActivityDocChecklistRequest.ActivityDocChecklist.MarkedDate = request.MarkedDate
			} else {
				patchActivityDocChecklistRequest.ActivityDocChecklist.MarkedDate = helpers.CurrentTime()
			}
		}
	} else {
		patchActivityDocChecklistRequest.ActivityDocChecklist.MarkedBy = nil
		patchActivityDocChecklistRequest.ActivityDocChecklist.MarkedDate = nil
	}
	patchActivityDocChecklistRequest.ActivityDocChecklist.IsMarked = request.IsMarked

	if isActivityExist, _ := controller.ActivityService.IsActivityExist(ctx.Context(), parsedActivityId); !isActivityExist {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "ACTIVITY_NOT_FOUND",
		})
	}

	if isActivityDocChecklistExist, _ := controller.ActivityService.IsActivityDocumentChecklistExist(ctx.Context(), parsedActivityDocChecklistId); !isActivityDocChecklistExist {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "ACTIVITY_DOC_CHECKLIST_NOT_FOUND",
		})
	}

	patchActivityDocumentChecklistResponse, err := controller.ActivityService.PatchActivityDocumentChecklist(ctx.Context(), patchActivityDocChecklistRequest)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "PATCH_ACTIVITY_DOC_CHECKLIST_FAILED",
			Error:   err.Error(),
		})
	}

	if patchActivityDocumentChecklistResponse.ActivityDocChecklist.Id == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "PATCH_ACTIVITY_DOC_CHECKLIST_FAILED",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
	})
}

// @Summary Get Activity Document Checklist Section
// @Description Get Activity Document Checklist Section
// @Tags Activity
// @Accept json
// @Produce json
// @Security BearerToken
// @Param id path int true "Activity ID"
// @Success 200 {object} responses.Global{data=[]responses.GetActivityDocChecklistSec}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/DocumentChecklistSection/Activity/{id} [get]
func (controller *ActivityControllerImpl) ReadActivityDocChecklistSec(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	activityId := ctx.Params("activityId")
	if activityId == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	parsedActivityId, err := strconv.Atoi(activityId)
	if parsedActivityId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ACTIVITY_ID",
		})
	}

	getActivityDocChecklistSecResponse, err := controller.ActivityService.ReadActivityDocChecklistSec(ctx.Context(), parsedActivityId)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getActivityDocChecklistSecResponse == nil || len(*getActivityDocChecklistSecResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetActivityDocChecklistSec, 0, len(*getActivityDocChecklistSecResponse))

	for _, activityDocSection := range *getActivityDocChecklistSecResponse {
		getActivityDocChecklistSecResponse := responses.NewGetActivityDocChecklistSecResponse()
		getActivityDocChecklistSecResponse.Activity.Id = activityDocSection.Activity.Id
		getActivityDocChecklistSecResponse.Activity.CaseId = activityDocSection.Activity.CaseId
		getActivityDocChecklistSecResponse.Activity.ActivityProcess = activityDocSection.Activity.ActivityProcess
		getActivityDocChecklistSecResponse.Activity.Notes = activityDocSection.Activity.Notes
		getActivityDocChecklistSecResponse.ActivityCategory.Id = activityDocSection.ActivityCategory.Id
		getActivityDocChecklistSecResponse.ActivityCategory.Name = activityDocSection.ActivityCategory.Name
		getActivityDocChecklistSecResponse.ActivitySubject.Id = activityDocSection.ActivitySubject.Id
		getActivityDocChecklistSecResponse.ActivitySubject.Name = activityDocSection.ActivitySubject.Name
		getActivityDocChecklistSecResponse.Status.Id = activityDocSection.Status.Id
		getActivityDocChecklistSecResponse.Status.Name = activityDocSection.Status.Name
		getActivityDocChecklistSecResponse.ActivityRemark.Id = activityDocSection.ActivityRemark.Id
		getActivityDocChecklistSecResponse.ActivityRemark.Caller = activityDocSection.ActivityRemark.Caller
		getActivityDocChecklistSecResponse.ActivityRemark.CallerContact = activityDocSection.ActivityRemark.CallerContact
		getActivityDocChecklistSecResponse.ActivityRemark.Remark = activityDocSection.ActivityRemark.Remark
		getActivityDocChecklistSecResponse.ActivityRemark.CreatedDate = activityDocSection.ActivityRemark.CreatedDate
		getActivityDocChecklistSecResponse.ActivityRemark.CreatedBy = activityDocSection.ActivityRemark.CreatedBy
		getActivityDocChecklistSecResponse.ActivityDocChecklist.Id = activityDocSection.ActivityDocChecklist.Id
		getActivityDocChecklistSecResponse.ActivityDocChecklist.IsMarked = activityDocSection.ActivityDocChecklist.IsMarked
		getActivityDocChecklistSecResponse.ActivityDocChecklist.CreatedBy = activityDocSection.ActivityDocChecklist.CreatedBy
		getActivityDocChecklistSecResponse.ActivityDocChecklist.CreatedDate = activityDocSection.ActivityDocChecklist.CreatedDate
		getActivityDocChecklistSecResponse.ActivityDocChecklist.MarkedBy = activityDocSection.ActivityDocChecklist.MarkedBy
		getActivityDocChecklistSecResponse.ActivityDocChecklist.MarkedDate = activityDocSection.ActivityDocChecklist.MarkedDate
		getActivityDocChecklistSecResponse.DocCategory.Id = activityDocSection.DocCategory.Id
		getActivityDocChecklistSecResponse.DocCategory.Name = activityDocSection.DocCategory.Name
		getActivityDocChecklistSecResponse.DocSection.Id = activityDocSection.DocSection.Id
		getActivityDocChecklistSecResponse.DocSection.Name = activityDocSection.DocSection.Name
		getActivityDocChecklistSecResponse.DocType.Id = activityDocSection.DocType.Id
		getActivityDocChecklistSecResponse.DocType.Name = activityDocSection.DocType.Name

		response = append(response, getActivityDocChecklistSecResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})

}
