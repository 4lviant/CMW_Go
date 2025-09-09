package services

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/repositories"
)

type ActivityService interface {
	// Activity
	CreateActivity(ctx context.Context, request models.DTO) (models.DTO, error)
	ReadActivities(ctx context.Context, statusId int, caseId int) ([]models.DTO, error)
	ReadActivityById(ctx context.Context, id int) (models.DTO, error)
	PatchActivity(ctx context.Context, id int, request models.DTO) (models.DTO, error)
	IsActivityExist(ctx context.Context, activityId int) (bool, error)

	// Activity Category
	ReadActivityCategories(ctx context.Context) ([]models.DTO, error)
	IsActivityCategoryExist(ctx context.Context, activityCategoryId int) (bool, error)

	// Activity Subject
	ReadActivitySubjects(ctx context.Context) ([]models.DTO, error)
	IsActivitySubjectExist(ctx context.Context, activitySubjectId int) (bool, error)

	// Activity Status
	ReadActivityStatuses(ctx context.Context) ([]models.DTO, error)
	IsActivityStatusExist(ctx context.Context, activityStatusId int) (bool, error)

	// Activity Remark
	ReadActivityRemarks(ctx context.Context, id int) ([]models.DTO, error)
	CreateActivityRemark(ctx context.Context, request models.DTO, activityId int) (models.DTO, error)

	// Document
	ReadActivityDocumentChecklists(ctx context.Context, activityId int) ([]models.DTO, error)
	ReadActivityDocChecklistSec(ctx context.Context, activityId int) (*[]models.DTO,error)
	CreateActivityDocumentChecklist(ctx context.Context, request models.DTO, activityId int) (models.DTO, error)
	PatchActivityDocumentChecklist(ctx context.Context, request models.DTO) (models.DTO, error)
	IsActivityDocumentChecklistExist(ctx context.Context, activityDocumentChecklistId int) (bool, error)
}

type ActivityServiceImpl struct {
	ActivityRepository repositories.ActivityRepository
	DB                 *sql.DB
}

func NewActivityService(activityRepository repositories.ActivityRepository, DB *sql.DB) ActivityService {
	return &ActivityServiceImpl{
		ActivityRepository: activityRepository,
		DB:                 DB,
	}
}

/**
 * Activity
 */

func (service *ActivityServiceImpl) ReadActivities(ctx context.Context, statusId int, caseId int) ([]models.DTO, error) {
	readActivitiesResponse, err := service.ActivityRepository.ReadActivities(ctx, service.DB, statusId, caseId)

	if err != nil {
		return make([]models.DTO, 0), err
	}

	response := make([]models.DTO, 0, len(readActivitiesResponse))

	for _, readActivityResponse := range readActivitiesResponse {
		dto := *models.NewDTO()
		dto.Activity = readActivityResponse
		response = append(response, dto)
	}

	return response, nil
}

func (service *ActivityServiceImpl) CreateActivity(ctx context.Context, request models.DTO) (models.DTO, error) {

	activity := *entities.NewActivity()

	activity.Case.Id = request.Case.Id
	activity.ActivityProcess = request.Activity.ActivityProcess
	activity.ActivityCategory.Id = request.ActivityCategory.Id
	activity.ActivitySubject.Id = request.ActivitySubject.Id
	activity.Notes = request.Activity.Notes
	activity.ActivityStatus.Id = request.ActivityStatus.Id
	activity.OpenUser = request.Activity.OpenUser
	activity.OpenDate = request.Activity.OpenDate
	activity.InProgressUser = request.Activity.InProgressUser
	activity.InProgressDate = request.Activity.InProgressDate
	activity.DoneUser = request.Activity.DoneUser
	activity.DoneDate = request.Activity.DoneDate
	activity.CreatedDate = request.Activity.CreatedDate
	activity.CreatedBy = request.Activity.CreatedBy

	activity, err := service.ActivityRepository.CreateActivity(ctx, service.DB, activity)

	if err != nil {
		return *models.NewDTO(), err
	}

	activity, err = service.ActivityRepository.ReadActivityById(ctx, service.DB, activity.Id)

	if err != nil {
		return *models.NewDTO(), err
	}

	response := *models.NewDTO()
	response.Activity = activity

	return response, nil
}

func (service *ActivityServiceImpl) ReadActivityById(ctx context.Context, id int) (models.DTO, error) {
	readActivityByIdResponse, err := service.ActivityRepository.ReadActivityById(ctx, service.DB, id)

	if err != nil {
		return *models.NewDTO(), err
	}

	response := *models.NewDTO()
	response.Activity = readActivityByIdResponse

	return response, nil
}

func (service *ActivityServiceImpl) PatchActivity(ctx context.Context, id int, request models.DTO) (models.DTO, error) {

	activity := *entities.NewActivity()
	activity.Id = id
	activity.ActivityStatus.Id = request.ActivityStatus.Id

	switch activity.ActivityStatus.Id {
	case 160:
		if request.Activity.OpenDate != nil {
			activity.OpenDate = request.Activity.OpenDate
		} else {
			activity.OpenDate = helpers.CurrentTime()
		}
		activity.OpenUser = request.Activity.OpenUser
	case 165:
		if request.Activity.InProgressDate != nil {
			activity.InProgressDate = request.Activity.InProgressDate
		} else {
			activity.InProgressDate = helpers.CurrentTime()
		}
		activity.InProgressUser = request.Activity.InProgressUser
	case 166:
		if request.Activity.DoneDate != nil {
			activity.DoneDate = request.Activity.DoneDate
		} else {
			activity.DoneDate = helpers.CurrentTime()
		}
		activity.DoneUser = request.Activity.DoneUser
	}

	activity, err := service.ActivityRepository.PatchActivity(ctx, service.DB, activity)

	if err != nil {
		return *models.NewDTO(), err
	}

	activity, err = service.ActivityRepository.ReadActivityById(ctx, service.DB, activity.Id)

	if err != nil {
		return *models.NewDTO(), err
	}

	response := *models.NewDTO()
	response.Activity = activity

	// response.Id = activity.Id
	// response.Case.Id = activity.CaseId
	// response.ActivityProcess = activity.ActivityProcess
	// response.ActivityCategory.Id = activity.ActivityCategory.Id
	// response.ActivityCategory.Name = activity.ActivityCategory.Name
	// response.ActivitySubject.Id = activity.ActivitySubject.Id
	// response.ActivitySubject.Name = activity.ActivitySubject.Name
	// response.Notes = activity.Notes
	// response.ActivityStatus.Id = activity.ActivityStatus.Id
	// response.ActivityStatus.Name = activity.ActivityStatus.Name
	// response.OpenDate = activity.OpenDate
	// response.OpenUser = activity.OpenUser
	// response.InProgressDate = activity.InProgressDate
	// response.InProgressUser = activity.InProgressUser
	// response.DoneDate = activity.DoneDate
	// response.DoneUser = activity.DoneUser
	// response.CreatedDate = activity.CreatedDate
	// response.CreatedBy = activity.CreatedBy

	return response, nil
}

func (service *ActivityServiceImpl) IsActivityExist(ctx context.Context, activityId int) (bool, error) {
	_, err := service.ActivityRepository.ReadActivityById(ctx, service.DB, activityId)

	if err != nil {
		return false, err
	}

	return true, nil
}

/**
 * Activity Category
 */
func (service *ActivityServiceImpl) ReadActivityCategories(ctx context.Context) ([]models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readActivityCategoriesResponse, err := service.ActivityRepository.ReadActivityCategories(ctx, tx)

	if err != nil {
		return nil, err
	}

	response := make([]models.DTO, 0, len(readActivityCategoriesResponse))

	for _, readActivityCategoryResponse := range readActivityCategoriesResponse {
		dto := *models.NewDTO()
		dto.ActivityCategory = readActivityCategoryResponse
		response = append(response, dto)
	}

	return response, nil
}

func (service *ActivityServiceImpl) IsActivityCategoryExist(ctx context.Context, activityCategoryId int) (bool, error) {
	_, err := service.ActivityRepository.ReadActivityCategoryById(ctx, service.DB, activityCategoryId)

	if err != nil {
		return false, err
	}

	return true, nil
}

/**
 * Activity Subject
 */
func (service *ActivityServiceImpl) ReadActivitySubjects(ctx context.Context) ([]models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readActivitySubjectsResponse, err := service.ActivityRepository.ReadActivitySubjects(ctx, tx)

	if err != nil {
		return nil, err
	}

	response := make([]models.DTO, 0, len(readActivitySubjectsResponse))

	for _, readActivitySubjectResponse := range readActivitySubjectsResponse {
		dto := *models.NewDTO()
		dto.ActivitySubject = readActivitySubjectResponse
		response = append(response, dto)
	}

	return response, nil
}

func (service *ActivityServiceImpl) IsActivitySubjectExist(ctx context.Context, activitySubjectId int) (bool, error) {
	_, err := service.ActivityRepository.ReadActivitySubjectById(ctx, service.DB, activitySubjectId)

	if err != nil {
		return false, err
	}

	return true, nil
}

/**
 * Activity Status
 */

func (service *ActivityServiceImpl) ReadActivityStatuses(ctx context.Context) ([]models.DTO, error) {
	readActivityStatusesResponse, err := service.ActivityRepository.ReadActivityStatuses(ctx, service.DB)

	if err != nil {
		return nil, err
	}

	response := make([]models.DTO, 0, len(readActivityStatusesResponse))

	for _, readActivityStatusResponse := range readActivityStatusesResponse {
		dto := *models.NewDTO()
		dto.ActivityStatus = readActivityStatusResponse
		response = append(response, dto)
	}

	return response, nil
}

func (service *ActivityServiceImpl) IsActivityStatusExist(ctx context.Context, activityStatusId int) (bool, error) {
	_, err := service.ActivityRepository.ReadActivityStatusById(ctx, service.DB, activityStatusId)

	if err != nil {
		return false, err
	}

	return true, nil
}

/**
 * Activity Remark
 */
func (service *ActivityServiceImpl) ReadActivityRemarks(ctx context.Context, id int) ([]models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	readActivityRemarksResponse, err := service.ActivityRepository.ReadActivityRemarks(ctx, tx, id)

	if err != nil {
		return nil, err
	}

	response := make([]models.DTO, 0, len(readActivityRemarksResponse))

	for _, readActivityRemarkResponse := range readActivityRemarksResponse {
		dto := *models.NewDTO()
		dto.ActivityRemark = readActivityRemarkResponse
		response = append(response, dto)
	}

	return response, nil
}

func (service *ActivityServiceImpl) CreateActivityRemark(ctx context.Context, request models.DTO, activityId int) (models.DTO, error) {

	activityRemark := *entities.NewActivityRemark()

	activityRemark.Activity.Id = activityId
	activityRemark.Caller = request.ActivityRemark.Caller
	activityRemark.CallerContact = request.ActivityRemark.CallerContact
	activityRemark.Remark = request.ActivityRemark.Remark
	activityRemark.CreatedDate = request.ActivityRemark.CreatedDate
	activityRemark.CreatedBy = request.ActivityRemark.CreatedBy

	activityRemark, err := service.ActivityRepository.CreateActivityRemark(ctx, service.DB, activityRemark)

	if err != nil {
		return *models.NewDTO(), err
	}

	activityRemark, err = service.ActivityRepository.ReadActivityRemarkById(ctx, service.DB, activityRemark.Id)

	if err != nil {
		return *models.NewDTO(), err
	}

	response := *models.NewDTO()
	response.ActivityRemark = activityRemark

	return response, nil
}

/**
 * Document
 */
func (service *ActivityServiceImpl) ReadActivityDocumentChecklists(ctx context.Context, activityId int) ([]models.DTO, error) {
	tx, err := service.DB.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	defer helpers.CommitOrRollbackTransaction(tx)

	activityDocumentChecklists, err := service.ActivityRepository.ReadActivityDocumentChecklistsByActivityId(ctx, tx, activityId)

	if err != nil {
		return nil, err
	}

	response := make([]models.DTO, 0, len(activityDocumentChecklists))

	for _, activityDocumentChecklist := range activityDocumentChecklists {
		dto := *models.NewDTO()
		dto.ActivityDocChecklist = activityDocumentChecklist
		response = append(response, dto)
	}

	return response, nil
}


func (service *ActivityServiceImpl) CreateActivityDocumentChecklist(ctx context.Context, request models.DTO, activityId int) (models.DTO, error) {

	activityDocumentChecklist := *entities.NewActivityDocChecklist()

	activityDocumentChecklist.Activity.Id = activityId
	activityDocumentChecklist.DocSection.Id = request.DocSection.Id
	activityDocumentChecklist.DocCategory.Id = request.DocCategory.Id
	activityDocumentChecklist.DocType.Id = request.DocType.Id
	activityDocumentChecklist.IsMarked = request.ActivityDocChecklist.IsMarked
	activityDocumentChecklist.CreatedDate = request.ActivityDocChecklist.CreatedDate
	activityDocumentChecklist.CreatedBy = request.ActivityDocChecklist.CreatedBy
	activityDocumentChecklist.MarkedDate = request.ActivityDocChecklist.MarkedDate
	activityDocumentChecklist.MarkedBy = request.ActivityDocChecklist.MarkedBy

	activityDocumentChecklist, err := service.ActivityRepository.CreateActivityDocumentChecklist(ctx, service.DB, activityDocumentChecklist)

	if err != nil {
		return *models.NewDTO(), err
	}

	activityDocumentChecklist, err = service.ActivityRepository.ReadDocumentChecklistById(ctx, service.DB, activityDocumentChecklist.Id)

	if err != nil {
		return *models.NewDTO(), err
	}

	response := *models.NewDTO()
	response.ActivityDocChecklist = activityDocumentChecklist

	return response, nil
}

func (service *ActivityServiceImpl) PatchActivityDocumentChecklist(ctx context.Context, request models.DTO) (models.DTO, error) {

	activityDocumentChecklist := *entities.NewActivityDocChecklist()

	activityDocumentChecklist.Id = request.ActivityDocChecklist.Id
	activityDocumentChecklist.Activity.Id = request.Activity.Id
	activityDocumentChecklist.IsMarked = request.ActivityDocChecklist.IsMarked
	activityDocumentChecklist.MarkedDate = request.ActivityDocChecklist.MarkedDate
	activityDocumentChecklist.MarkedBy = request.ActivityDocChecklist.MarkedBy

	activityDocumentChecklist, err := service.ActivityRepository.PatchActivityDocumentChecklist(ctx, service.DB, activityDocumentChecklist)

	if err != nil {
		return *models.NewDTO(), err
	}

	activityDocumentChecklist, err = service.ActivityRepository.ReadDocumentChecklistById(ctx, service.DB, activityDocumentChecklist.Id)

	if err != nil {
		return *models.NewDTO(), err
	}

	response := *models.NewDTO()

	// For now, only the Id is returned
	// If in the future the response needs to return the whole object, other fields can be added here
	response.ActivityDocChecklist.Id = activityDocumentChecklist.Id

	return response, nil
}

func (service *ActivityServiceImpl) IsActivityDocumentChecklistExist(ctx context.Context, activityDocumentChecklistId int) (bool, error) {
	_, err := service.ActivityRepository.ReadDocumentChecklistById(ctx, service.DB, activityDocumentChecklistId)

	if err != nil {
		return false, err
	}

	return true, nil
}

func (service *ActivityServiceImpl) ReadActivityDocChecklistSec(ctx context.Context, activityId int) (*[]models.DTO, error) {
	readActivityDocChecklistSecResponse, err := service.ActivityRepository.ReadActivityDocChecklistSec(ctx, service.DB, models.DTO{}, activityId)
	if err != nil {
		return nil, err
	}

	if readActivityDocChecklistSecResponse == nil {
		log.Println("Read activity document Cheklist Section response is nil")
		return nil, nil
	}

	return readActivityDocChecklistSecResponse, nil
}

