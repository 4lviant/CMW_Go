package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type CaseController interface {
	GetCasePreAdmissionData(ctx *fiber.Ctx) error
	PostSearchCases(ctx *fiber.Ctx) error
	GetCaseSummary(ctx *fiber.Ctx) error
	GetCasesDetailByCaseId(ctx *fiber.Ctx) error
	GetCurrentStatusCase(ctx *fiber.Ctx) error
	GetBillingCaseInformation(ctx *fiber.Ctx) error
}

type CaseControllerImpl struct {
	CaseService services.CaseService
}

func NewCaseController(caseService services.CaseService) CaseController {
	return &CaseControllerImpl{
		CaseService: caseService,
	}
}

// @Summary Get case by Id
// @Description Get case by Id
// @Tags Case
// @Accept json
// @Produce json
// @Param Id path int true "Case Id"
// @Param beneficiaryId query int true "Beneficiary Id"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetCasePreAdmissionData}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Cases/{Id} [get]
func (controller *CaseControllerImpl) GetCasePreAdmissionData(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	caseId := ctx.Params("Id")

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

	parsedCaseId, err := strconv.Atoi(caseId)

	if parsedCaseId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	readPreAdmissionRequest := *models.NewDTO()
	readPreAdmissionRequest.Case.Id = parsedCaseId
	readPreAdmissionRequest.Beneficiary.Id = parsedBeneficiaryId

	readPreAdmissionResponse, err := controller.CaseService.ReadPreAdmission(ctx.Context(), readPreAdmissionRequest)

	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
			Error:   err.Error(),
		})
	}

	response := make([]responses.GetCasePreAdmissionData, 0, 1)

	getCasePreAdmissionData := *responses.NewGetCasePreAdmissionData()

	/**
	 * Activity
	 */
	var activities []responses.GetCasePreAdmissionData_Activity
	for _, activity := range readPreAdmissionResponse.Activities {
		activityData := responses.GetCasePreAdmissionData_Activity{
			Id:              activity.Id,
			CaseId:          activity.CaseId,
			ActivityProcess: activity.ActivityProcess,
			ActivityCategory: responses.GetCasePreAdmissionData_Activity_ActivityCategoryMaster{
				Id:   activity.ActivityCategory.Id,
				Name: activity.ActivityCategory.Name,
			},
			ActivitySubject: responses.GetCasePreAdmissionData_Activity_ActivitySubjectMaster{
				Id:   activity.ActivitySubject.Id,
				Name: activity.ActivitySubject.Name,
			},
			Notes: activity.Notes,
			Status: responses.GetCasePreAdmissionData_Activity_Status{
				Id:         activity.Status.Id,
				Name:       activity.Status.Name,
				Code:       activity.Status.Code,
				GroupName:  activity.Status.GroupName,
				StatusDesc: activity.Status.StatusDesc,
			},
			CreatedDate: activity.CreatedDate,
			CreatedBy:   activity.CreatedBy,
		}
		activities = append(activities, activityData)
	}

	getCasePreAdmissionData.Activities = activities

	/**
	 * Beneficiary
	 */
	var beneficiaries []responses.GetCasePreAdmissionData_Beneficiary
	for _, beneficiary := range readPreAdmissionResponse.Beneficiaries {
		beneficiaryData := responses.GetCasePreAdmissionData_Beneficiary{
			Id:             beneficiary.Id,
			MemberName:     beneficiary.MemberName,
			Birthdate:      beneficiary.Birthdate,
			ClientCardNo:   beneficiary.ClientCardNo,
			ClientMemberId: beneficiary.ClientMemberId,
			BeneficiaryPlan: responses.GetCasePreAdmissionData_Beneficiary_BeneficiaryPlan{
				Id:     beneficiary.BeneficiaryPlan.Id,
				PlanId: beneficiary.BeneficiaryPlan.PlanId,
			},
			IndPolicy: responses.GetCasePreAdmissionData_Beneficiary_IndPolicy{
				Id:       beneficiary.IndPolicy.Id,
				PolicyNo: beneficiary.IndPolicy.PolicyNo,
			},
			JoinDate:    beneficiary.JoinDate,
			ExpiredDate: beneficiary.ExpiredDate,
			Policy: responses.GetCasePreAdmissionData_Beneficiary_Policy{
				Id:       beneficiary.Policy.Id,
				PolicyNo: beneficiary.Policy.PolicyNo,
			},
			Corporate: responses.GetCasePreAdmissionData_Beneficiary_Corporate{
				Id:            beneficiary.Corporate.Id,
				CorporateName: beneficiary.Corporate.CorporateName,
			},
			Payer: responses.GetCasePreAdmissionData_Beneficiary_Payer{
				Id:        beneficiary.Payer.Id,
				PayerName: beneficiary.Payer.PayerName,
			},
		}
		beneficiaries = append(beneficiaries, beneficiaryData)
	}

	getCasePreAdmissionData.Beneficiaries = beneficiaries

	/**
	 * Case
	 */

	var cases []responses.GetCasePreAdmissionData_Case
	for _, caseData := range readPreAdmissionResponse.Cases {

		var casesInitialDiagnose = responses.NewGetCasePreAdmissionData_Case_InitialDiagnose()
		var casesInitialDiagnoseIcds = make([]responses.GetCasePreAdmissionData_Case_InitialDiagnose_Icd, 0, 5)
		initialIcdTemps := make([]responses.GetCasePreAdmissionData_Case_InitialDiagnose_Icd, 5)
		for i := range initialIcdTemps {
			initialIcdTemps[i] = *responses.NewGetCasePreAdmissionData_Case_InitialDiagnose_Icd()
		}

		casesInitialDiagnose.InitialDiagnoseDate = caseData.InitialDiagnoseDate
		casesInitialDiagnose.InitialDiagnoseCause = caseData.InitialDiagnoseCause

		initialIcdTemps[0].InitialDiagnoseCode = caseData.InitialDiagnoseIcd1.DiagnoseCode
		initialIcdTemps[0].InitialDiagnoseDesc = caseData.InitialDiagnoseIcd1.DiagnoseDesc
		casesInitialDiagnoseIcds = append(casesInitialDiagnoseIcds, initialIcdTemps[0])

		initialIcdTemps[1].InitialDiagnoseCode = caseData.InitialDiagnoseIcd2.DiagnoseCode
		initialIcdTemps[1].InitialDiagnoseDesc = caseData.InitialDiagnoseIcd2.DiagnoseDesc
		casesInitialDiagnoseIcds = append(casesInitialDiagnoseIcds, initialIcdTemps[1])

		initialIcdTemps[2].InitialDiagnoseCode = caseData.InitialDiagnoseIcd3.DiagnoseCode
		initialIcdTemps[2].InitialDiagnoseDesc = caseData.InitialDiagnoseIcd3.DiagnoseDesc
		casesInitialDiagnoseIcds = append(casesInitialDiagnoseIcds, initialIcdTemps[2])

		initialIcdTemps[3].InitialDiagnoseCode = caseData.InitialDiagnoseIcd4.DiagnoseCode
		initialIcdTemps[3].InitialDiagnoseDesc = caseData.InitialDiagnoseIcd4.DiagnoseDesc
		casesInitialDiagnoseIcds = append(casesInitialDiagnoseIcds, initialIcdTemps[3])

		initialIcdTemps[4].InitialDiagnoseCode = caseData.InitialDiagnoseIcd5.DiagnoseCode
		initialIcdTemps[4].InitialDiagnoseDesc = caseData.InitialDiagnoseIcd5.DiagnoseDesc
		casesInitialDiagnoseIcds = append(casesInitialDiagnoseIcds, initialIcdTemps[4])

		casesInitialDiagnose.Icds = casesInitialDiagnoseIcds

		var casesFinalDiagnose = responses.NewGetCasePreAdmissionData_Case_FinalDiagnose()
		var casesFinalDiagnoseIcds = make([]responses.GetCasePreAdmissionData_Case_FinalDiagnose_Icd, 0, 5)
		finalIcdTemps := make([]responses.GetCasePreAdmissionData_Case_FinalDiagnose_Icd, 5)
		for i := range initialIcdTemps {
			finalIcdTemps[i] = *responses.NewGetCasePreAdmissionData_Case_FinalDiagnose_Icd()
		}

		casesFinalDiagnose.FinalDiagnoseCause = caseData.FinalDiagnoseCause

		finalIcdTemps[0].FinalDiagnoseCode = caseData.FinalDiagnoseIcd1.DiagnoseCode
		finalIcdTemps[0].FinalDiagnoseDesc = caseData.FinalDiagnoseIcd1.DiagnoseDesc
		casesFinalDiagnoseIcds = append(casesFinalDiagnoseIcds, finalIcdTemps[0])

		finalIcdTemps[1].FinalDiagnoseCode = caseData.FinalDiagnoseIcd2.DiagnoseCode
		finalIcdTemps[1].FinalDiagnoseDesc = caseData.FinalDiagnoseIcd2.DiagnoseDesc
		casesFinalDiagnoseIcds = append(casesFinalDiagnoseIcds, finalIcdTemps[1])

		finalIcdTemps[2].FinalDiagnoseCode = caseData.FinalDiagnoseIcd3.DiagnoseCode
		finalIcdTemps[2].FinalDiagnoseDesc = caseData.FinalDiagnoseIcd3.DiagnoseDesc
		casesFinalDiagnoseIcds = append(casesFinalDiagnoseIcds, finalIcdTemps[2])

		finalIcdTemps[3].FinalDiagnoseCode = caseData.FinalDiagnoseIcd4.DiagnoseCode
		finalIcdTemps[3].FinalDiagnoseDesc = caseData.FinalDiagnoseIcd4.DiagnoseDesc
		casesFinalDiagnoseIcds = append(casesFinalDiagnoseIcds, finalIcdTemps[3])

		finalIcdTemps[4].FinalDiagnoseCode = caseData.FinalDiagnoseIcd5.DiagnoseCode
		finalIcdTemps[4].FinalDiagnoseDesc = caseData.FinalDiagnoseIcd5.DiagnoseDesc
		casesFinalDiagnoseIcds = append(casesFinalDiagnoseIcds, finalIcdTemps[4])

		casesFinalDiagnose.Icds = casesFinalDiagnoseIcds

		caseData := responses.GetCasePreAdmissionData_Case{
			Id: caseData.Id,
			MedicalService: responses.GetCasePreAdmissionData_Case_MedicalService{
				Id:   caseData.MedicalService.Id,
				Name: caseData.MedicalService.Name,
			},
			SubMedicalService: responses.GetCasePreAdmissionData_Case_SubMedicalService{
				Id:   caseData.SubMedicalService.Id,
				Name: caseData.SubMedicalService.Name,
			},
			PlanMaster: responses.GetCasePreAdmissionData_Case_PlanMaster{
				Id:   caseData.PlanMaster.Id,
				Name: caseData.PlanMaster.Name,
				Code: caseData.PlanMaster.Code,
			},
			Provider: responses.GetCasePreAdmissionData_Case_Provider{
				Id:   caseData.Provider.Id,
				Name: caseData.Provider.Name,
			},
			Beneficiary: responses.GetCasePreAdmissionData_Case_Beneficiary{
				Id:         caseData.Beneficiary.Id,
				MemberName: caseData.Beneficiary.MemberName,
			},
			ClaimType: responses.GetCasePreAdmissionData_Case_ClaimType{
				Id:   caseData.ClaimType.Id,
				Name: caseData.ClaimType.Name,
			},
			Status: responses.GetCasePreAdmissionData_Case_Status{
				Id:   caseData.Status.Id,
				Name: caseData.Status.Name,
			},
			CaseNo:                   caseData.CaseNo,
			AdmissionDate:            helpers.ToSQLDateTimeString(caseData.AdmissionDate),
			DischargeDate:            helpers.ToSQLDateTimeString(caseData.DischargeDate),
			RegistrationDate:         helpers.ToSQLDateTimeString(caseData.RegistrationDate),
			InitialDiagnose:          *casesInitialDiagnose,
			FinalDiagnose:            *casesFinalDiagnose,
			Remarks:                  caseData.Remarks,
			RequestorTypeId:          caseData.RequestorTypeId,
			PathBeneficiarySignature: caseData.PathBeneficiarySignature,
			PathBeneficiaryPhoto:     caseData.PathBeneficiaryPhoto,
			PathBeneficiaryIdCard:    caseData.PathBeneficiaryIdCard,
			CaseId:                   caseData.CaseId,
			BeneficiaryPlanId:        caseData.BeneficiaryPlanId,
			CreateBy:                 caseData.CreateBy,
			CreateDate:               helpers.ToSQLDateTimeString(caseData.CreateDate),
			UpdateBy:                 caseData.UpdateBy,
			UpdateDate:               helpers.ToSQLDateTimeString(caseData.UpdateDate),
			IsDeleted:                caseData.IsDeleted,
			DoctorName:               caseData.DoctorName,
			Reason:                   caseData.Reason,
			LinkCaseId:               caseData.LinkCaseId,
			IsHighPlan:               caseData.IsHighPlan,
			ReasonClaimTypeId:        caseData.ReasonClaimTypeId,
		}
		cases = append(cases, caseData)
	}

	getCasePreAdmissionData.Cases = cases

	/**
	 * ActivityDocChecklists
	 */
	var activityDocChecklists []responses.GetCasePreAdmissionData_ActivityDocChecklist
	for _, activityDocChecklist := range readPreAdmissionResponse.ActivityDocChecklists {
		activityDocChecklistData := responses.GetCasePreAdmissionData_ActivityDocChecklist{
			Case: responses.GetCasePreAdmissionData_ActivityDocChecklist_Case{
				Id: activityDocChecklist.Case.Id,
			},
			Id: activityDocChecklist.Id,
			DocSection: responses.GetCasePreAdmissionData_ActivityDocChecklist_DocSectionMaster{
				Id:   activityDocChecklist.DocSection.Id,
				Name: activityDocChecklist.DocSection.Name,
			},
			DocCategory: responses.GetCasePreAdmissionData_ActivityDocChecklist_DocCategoryMaster{
				Id:   activityDocChecklist.DocCategory.Id,
				Name: activityDocChecklist.DocCategory.Name,
			},
			DocType: responses.GetCasePreAdmissionData_ActivityDocChecklist_DocTypeMaster{
				Id:   activityDocChecklist.DocType.Id,
				Name: activityDocChecklist.DocType.Name,
			},
			Activity: responses.GetCasePreAdmissionData_ActivityDocChecklist_Activity{
				Id:               activityDocChecklist.Activity.Id,
				ActivityStatusId: activityDocChecklist.Activity.ActivityStatusId,
				Status: responses.GetCasePreAdmissionData_ActivityDocChecklist_Activity_Status{
					Name: activityDocChecklist.Activity.Status.Name,
				},
			},
			CreatedBy:   activityDocChecklist.Activity.CreatedBy,
			CreatedDate: activityDocChecklist.Activity.CreatedDate,
			MarkedBy:    activityDocChecklist.MarkedBy,
			MarkedDate:  activityDocChecklist.MarkedDate,
		}
		activityDocChecklists = append(activityDocChecklists, activityDocChecklistData)
	}

	getCasePreAdmissionData.ActivityDocChecklists = activityDocChecklists

	/**
	 * CaseMonitoring
	 */

	var caseMonitorings []responses.GetCasePreAdmissionData_CaseMonitoring
	for _, caseMonitoring := range readPreAdmissionResponse.CaseMonitorings {
		caseMonitoringData := responses.GetCasePreAdmissionData_CaseMonitoring{
			Id:                   caseMonitoring.Id,
			CaseId:               caseMonitoring.CaseId,
			Symptom:              caseMonitoring.Symptom,
			SymptomDate:          caseMonitoring.SymptomDate,
			SymptomTime:          caseMonitoring.SymptomTime,
			Temperature:          caseMonitoring.Temperature,
			Pulse:                caseMonitoring.Pulse,
			Respiratory:          caseMonitoring.Respiratory,
			PressureSis:          caseMonitoring.PressureSis,
			PressureDis:          caseMonitoring.PressureDis,
			TherapyPlan:          caseMonitoring.TherapyPlan,
			MonitoringCategoryId: &caseMonitoring.MonitoringCategory.Id,
			MonitoringCategory: responses.GetCasePreAdmissionData_CaseMonitoring_MonitoringCategory{
				Name: caseMonitoring.MonitoringCategory.Name,
			},
			MonitoringDate:        caseMonitoring.MonitoringDate,
			MonitoringTime:        caseMonitoring.MonitoringTime,
			MonitoringNote:        caseMonitoring.MonitoringNote,
			GeneralCondition:      caseMonitoring.GeneralCondition,
			HospitalizeIndication: caseMonitoring.HospitalizeIndication,
			Cause:                 caseMonitoring.Cause,
			CreateBy:              caseMonitoring.CreateBy,
			CreateDate:            caseMonitoring.CreateDate,
			UpdateBy:              caseMonitoring.UpdateBy,
			UpdateDate:            caseMonitoring.UpdateDate,
			IsDeleted:             caseMonitoring.IsDeleted,
			CaseAssessment: responses.GetCasePreAdmissionData_CaseMonitoring_CaseAssessment{
				Id: caseMonitoring.CaseAssessment.Id,
				RoomType: responses.GetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomType{
					Id:   caseMonitoring.CaseAssessment.RoomTypeId,
					Name: caseMonitoring.RoomType.Name,
				},
				RoomClass: responses.GetCasePreAdmissionData_CaseMonitoring_CaseAssessment_RoomClass{
					Id:   caseMonitoring.CaseAssessment.RoomClassId,
					Name: caseMonitoring.RoomClass.Name,
				},
				MedicNo:          caseMonitoring.CaseAssessment.MedicNo,
				RoomNo:           caseMonitoring.CaseAssessment.RoomNo,
				Procedures:       caseMonitoring.CaseAssessment.Procedures,
				PractitionerName: caseMonitoring.CaseAssessment.PractitionerName,
				RoomPrice:        caseMonitoring.CaseAssessment.RoomPrice,
				CreateBy:         caseMonitoring.CaseAssessment.CreateBy,
				CreateDate:       caseMonitoring.CaseAssessment.CreateDate,
				UpdateBy:         caseMonitoring.CaseAssessment.UpdateBy,
				UpdateDate:       caseMonitoring.CaseAssessment.UpdateDate,
				IsDeleted:        caseMonitoring.CaseAssessment.IsDeleted,
			},
		}

		caseMonitorings = append(caseMonitorings, caseMonitoringData)
	}

	getCasePreAdmissionData.CaseMonitorings = caseMonitorings

	/**
	 * CaseRelatedCondition
	 */

	var caseRelatedConditions []responses.GetCasePreAdmissionData_CaseRelatedCondition
	for _, caseRelatedCondition := range readPreAdmissionResponse.CaseRelatedConditions {
		caseRelatedConditionData := responses.GetCasePreAdmissionData_CaseRelatedCondition{
			Id:                 caseRelatedCondition.Id,
			CaseId:             caseRelatedCondition.CaseId,
			RelatedConditionId: caseRelatedCondition.RelatedCondition.Id,
			RelatedCondition: responses.GetCasePreAdmissionData_CaseRelatedCondition_RelatedCondition{
				Name: caseRelatedCondition.RelatedCondition.Name,
			},
			CreateBy:   caseRelatedCondition.CreateBy,
			CreateDate: caseRelatedCondition.CreateDate,
			UpdateBy:   caseRelatedCondition.UpdateBy,
			UpdateDate: caseRelatedCondition.UpdateDate,
			IsDeleted:  caseRelatedCondition.IsDeleted,
		}
		caseRelatedConditions = append(caseRelatedConditions, caseRelatedConditionData)
	}

	getCasePreAdmissionData.CaseRelatedConditions = caseRelatedConditions

	response = append(response, getCasePreAdmissionData)

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Search cases
// @Description Search cases
// @Tags Case
// @Accept json
// @Produce json
// @Param body body requests.PostSearchCase true "Search cases"
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.PostSearchCase}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v2/Cases/Search [post]
func (controller *CaseControllerImpl) PostSearchCases(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	request := *requests.NewPostSearchCase()

	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
			Error:   err.Error(),
		})
	}

	searchCasesRequest := *models.NewDTO()

	if request.PayerId != nil {
		searchCasesRequest.Case.Payer.Id = *request.PayerId
	} else {
		searchCasesRequest.Case.Payer.Id = 0
	}

	if request.CorporateId != nil {
		searchCasesRequest.Case.Corporate.Id = *request.CorporateId
	} else {
		searchCasesRequest.Case.Corporate.Id = 0
	}

	if request.ClientCardNo != nil {
		searchCasesRequest.Case.Beneficiary.ClientCardNo = request.ClientCardNo
	} else {
		searchCasesRequest.Case.Beneficiary.ClientCardNo = nil
	}

	if request.AdmissionDate != nil {
		searchCasesRequest.Case.AdmissionDate = request.AdmissionDate
	} else {
		searchCasesRequest.Case.AdmissionDate = nil
	}

	if request.ProviderId != nil {
		searchCasesRequest.Case.Provider.Id = *request.ProviderId
	} else {
		searchCasesRequest.Case.Provider.Id = 0
	}

	if request.CaseStatusId != nil {
		searchCasesRequest.Case.Status.Id = *request.CaseStatusId
	} else {
		searchCasesRequest.Case.Status.Id = 0
	}

	if request.ClientMemberId != nil {
		searchCasesRequest.Case.Beneficiary.ClientMemberId = request.ClientMemberId
	} else {
		searchCasesRequest.Case.Beneficiary.ClientMemberId = nil
	}

	if request.ClaimTypeId != nil {
		searchCasesRequest.Case.ClaimType.Id = *request.ClaimTypeId
	} else {
		searchCasesRequest.Case.ClaimType.Id = 0
	}

	searchCasesResponse, err := controller.CaseService.SearchCases(ctx.Context(), searchCasesRequest)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "SEARCH_CASES_FAILED",
			Error:   err.Error(),
		})
	}

	if len(searchCasesResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "SEARCH_CASES_NOT_FOUND",
		})
	}

	response := make([]responses.PostSearchCase, 0, len(searchCasesResponse))

	for _, searchCaseResponse := range searchCasesResponse {
		postSearchCase := *responses.NewPostSearchCase()
		postSearchCase.Id = searchCaseResponse.Case.Id
		postSearchCase.CaseNo = &searchCaseResponse.Case.CaseNo
		postSearchCase.DoctorName = searchCaseResponse.Case.DoctorName
		postSearchCase.RegistrationDate = helpers.ToSQLDateTimeString(searchCaseResponse.Case.RegistrationDate)
		postSearchCase.AdmissionDate = helpers.ToSQLDateTimeString(searchCaseResponse.Case.AdmissionDate)
		postSearchCase.DischargeDate = helpers.ToSQLDateTimeString(searchCaseResponse.Case.DischargeDate)
		postSearchCase.CreateBy = searchCaseResponse.Case.CreateBy
		postSearchCase.CreateDate = helpers.ToSQLDateTimeString(searchCaseResponse.Case.CreateDate)
		postSearchCase.UpdateBy = searchCaseResponse.Case.UpdateBy
		postSearchCase.UpdateDate = helpers.ToSQLDateTimeString(searchCaseResponse.Case.UpdateDate)
		postSearchCase.IsDeleted = &searchCaseResponse.Case.IsDeleted
		postSearchCase.Beneficiary.Id = searchCaseResponse.Case.Beneficiary.Id
		postSearchCase.Beneficiary.PolicyId = searchCaseResponse.Case.Beneficiary.PolicyId
		postSearchCase.Beneficiary.MemberId = searchCaseResponse.Case.Beneficiary.MemberId
		postSearchCase.Beneficiary.MemberName = searchCaseResponse.Case.Beneficiary.MemberName
		postSearchCase.Beneficiary.ClientMemberId = *searchCaseResponse.Case.Beneficiary.ClientMemberId
		postSearchCase.Beneficiary.ClientCardNo = *searchCaseResponse.Case.Beneficiary.ClientCardNo
		postSearchCase.Beneficiary.JoinDate = helpers.ToSQLDateTimeString(searchCaseResponse.Case.Beneficiary.JoinDate)
		postSearchCase.Beneficiary.EffectiveDate = helpers.ToSQLDateTimeString(&searchCaseResponse.Case.Beneficiary.EffectiveDate)
		postSearchCase.Beneficiary.ExpiredDate = helpers.ToSQLDateTimeString(&searchCaseResponse.Case.Beneficiary.ExpiredDate)
		postSearchCase.Beneficiary.BeneficiaryStatusId = searchCaseResponse.Case.Beneficiary.BeneficiaryStatusId
		postSearchCase.Payer.Id = searchCaseResponse.Case.Payer.Id
		postSearchCase.Payer.PayerCode = searchCaseResponse.Case.Payer.PayerCode
		postSearchCase.Payer.PayerName = searchCaseResponse.Case.Payer.PayerName
		postSearchCase.Corporate.Id = searchCaseResponse.Case.Corporate.Id
		postSearchCase.Corporate.CorporateCode = searchCaseResponse.Case.Corporate.CorporateCode
		postSearchCase.Corporate.CorporateName = searchCaseResponse.Case.Corporate.CorporateName
		postSearchCase.Provider.Id = searchCaseResponse.Case.Provider.Id
		postSearchCase.Provider.Name = searchCaseResponse.Case.Provider.Name
		postSearchCase.Provider.Code = searchCaseResponse.Case.Provider.Code
		postSearchCase.MedicalService.Id = searchCaseResponse.Case.MedicalService.Id
		postSearchCase.MedicalService.Name = searchCaseResponse.Case.MedicalService.Name
		postSearchCase.MedicalService.Code = searchCaseResponse.Case.MedicalService.Code
		postSearchCase.SubMedicalService.Id = searchCaseResponse.Case.SubMedicalService.Id
		postSearchCase.SubMedicalService.Name = searchCaseResponse.Case.SubMedicalService.Name
		postSearchCase.SubMedicalService.Code = searchCaseResponse.Case.SubMedicalService.Code
		postSearchCase.ClaimType.Id = searchCaseResponse.Case.ClaimType.Id
		postSearchCase.ClaimType.Name = searchCaseResponse.Case.ClaimType.Name
		postSearchCase.Status.Id = searchCaseResponse.Case.Status.Id
		postSearchCase.Status.Name = searchCaseResponse.Case.Status.Name
		response = append(response, postSearchCase)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})

	// response := *responses.NewPostSearchCases()
	// response.Id = searchCasesResponse.Case.Id
	// response.CaseNo = searchCasesResponse.Case.CaseNo
	// response.DoctorName = searchCasesResponse.Case.DoctorName
	// response.RegistrationDate = helpers.ToSQLDateTimeString(searchCasesResponse.Case.RegistrationDate)
	// response.AdmissionDate = helpers.ToSQLDateTimeString(searchCasesResponse.Case.AdmissionDate)
	// response.DischargeDate = helpers.ToSQLDateTimeString(searchCasesResponse.Case.DischargeDate)
	// response.CreateBy = searchCasesResponse.Case.CreateBy
	// response.CreateDate = helpers.ToSQLDateTimeString(searchCasesResponse.Case.CreateDate)
	// response.UpdateBy = searchCasesResponse.Case.UpdateBy
	// response.UpdateDate = helpers.ToSQLDateTimeString(searchCasesResponse.Case.UpdateDate)
	// response.IsDeleted = searchCasesResponse.Case.IsDeleted
	// response.Beneficiary.Id = searchCasesResponse.Beneficiary.Id
	// response.Case.Id = createActivityResponse.Activity.Case.Id
	// response.ActivityProcess = createActivityResponse.Activity.ActivityProcess
	// response.ActivityCategory.Id = createActivityResponse.Activity.ActivityCategory.Id
	// response.ActivityCategory.Name = createActivityResponse.Activity.ActivityCategory.Name
	// response.ActivitySubject.Id = createActivityResponse.Activity.ActivitySubject.Id
	// response.ActivitySubject.Name = createActivityResponse.Activity.ActivitySubject.Name
	// response.Notes = createActivityResponse.Activity.Notes
	// response.ActivityStatus.Id = createActivityResponse.Activity.ActivityStatus.Id
	// response.ActivityStatus.Name = createActivityResponse.Activity.ActivityStatus.Name
	// response.ActivityStatus.Code = createActivityResponse.Activity.ActivityStatus.Code
	// response.ActivityStatus.GroupName = createActivityResponse.Activity.ActivityStatus.GroupName
	// response.ActivityStatus.StatusDesc = createActivityResponse.Activity.ActivityStatus.StatusDesc
	// response.CreatedDate = helpers.ToSQLDateTimeString(createActivityResponse.Activity.CreatedDate)
	// response.CreatedBy = createActivityResponse.Activity.CreatedBy

	// return ctx.Status(fiber.StatusOK).JSON(responses.Global{
	// 	Message: "SUCCESS",
	// 	Data:    response,
	// })
}

// @Summary Get case summary
// @Description Get case summary
// @Tags Case
// @Accept json
// @Produce json
// @Security BearerToken
// @Param id path int true "Case ID"
// @Param  beneficiaryId query int true "Beneficiary ID"
// @Success 200 {object} responses.Global{data=responses.GetCaseSummary}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Cases/{id}/Summary [get]
func (controller *CaseControllerImpl) GetCaseSummary(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	caseId := ctx.Params("Id")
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

	beneficiaryId := ctx.Query("beneficiaryId")
	if beneficiaryId == "" {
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

	getCaseSummaryResponse, err := controller.CaseService.ReadCaseSummary(ctx.Context(), parsedCaseId, parsedBeneficiaryId)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getCaseSummaryResponse == nil {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := responses.NewGetCaseSummary()

	// === Member Information ===
	for _, memberInformation := range getCaseSummaryResponse.MememberInformation {
		response.MemberInformation = append(response.MemberInformation, responses.CaseSummary_MemberInformation{
			Id:          memberInformation.Beneficiary.Id,
			PatientName: memberInformation.Beneficiary.MemberName,
			BirthDate:   memberInformation.Beneficiary.Birthdate,
			CardNumber:  memberInformation.Beneficiary.ClientCardNo,
			MemberId:    memberInformation.Beneficiary.ClientMemberId,
			BeneficiaryPlan: responses.MemberInformation_BeneficiaryPlan{
				Id:     memberInformation.Beneficiary.BeneficiaryPlan.Id,
				PlanId: memberInformation.Beneficiary.BeneficiaryPlan.PlanId,
			},
			IndividualPolicy: responses.MemberInformation_IndividualPolicy{
				Id:       memberInformation.IndPolicy.Id,
				PolicyNo: memberInformation.IndPolicy.PolicyNo,
			},
			JoinDate:    memberInformation.Beneficiary.JoinDate,
			ExpiredDate: memberInformation.Beneficiary.ExpiredDate,
			PolicyHolder: responses.MemberInformation_PolicyHolder{
				Id:       memberInformation.Policy.Id,
				PolicyNo: memberInformation.Policy.PolicyNo,
			},
			Corporate: responses.MemberInformation_Corporate{
				Id:   memberInformation.Corporate.Id,
				Name: memberInformation.Corporate.CorporateName,
			},
			Payer: responses.Payer{
				Id:   memberInformation.Payer.Id,
				Name: memberInformation.Payer.PayerName,
			},
		})
	}

	// === Case Admission ===
	caseAdmission := getCaseSummaryResponse.CaseAdmission
	response.CasesAdmission = responses.CaseSummary_CasesAdmission{
		CasesID: caseAdmission.Case.Id,
		MedicalService: responses.CasesAdmission_MedicalService{
			Id:   caseAdmission.MedicalService.Id,
			Name: caseAdmission.MedicalService.Name,
		},
		SubMedicalService: responses.CasesAdmission_SubMedicalService{
			Id:   caseAdmission.SubMedicalService.Id,
			Name: caseAdmission.SubMedicalService.Name,
		},
		Plan: responses.CasesAdmission_Plan{
			Id:       caseAdmission.PlanMaster.Id,
			Name:     caseAdmission.PlanMaster.Name,
			CodePlan: caseAdmission.PlanMaster.Code,
		},
		Provider: responses.CasesAdmission_Provider{
			Id:   caseAdmission.Provider.Id,
			Name: caseAdmission.Provider.Name,
		},
		Beneficiary: responses.CasesAdmission_Beneficiary{
			Id:          caseAdmission.Beneficiary.Id,
			MemberName:  caseAdmission.Beneficiary.MemberName,
			BirthDate:   caseAdmission.Beneficiary.Birthdate,
			CardNo:      caseAdmission.Beneficiary.ClientCardNo,
			MemberId:    caseAdmission.Beneficiary.ClientMemberId,
			JoinDate:    caseAdmission.Beneficiary.JoinDate,
			ExpiredDate: caseAdmission.Beneficiary.ExpiredDate,
		},
		BeneficiaryPlan: responses.CasesAdmission_BeneficiaryPlan{
			Id:     caseAdmission.BeneficiaryPlan.Id,
			PlanId: caseAdmission.BeneficiaryPlan.PlanId,
		},
		Policy: responses.CasesAdmission_Policy{
			Id:           caseAdmission.Policy.Id,
			PolicyHolder: caseAdmission.Policy.PolicyNo,
		},
		Corporate: responses.CasesAdmission_Corporate{
			Id:   caseAdmission.Corporate.Id,
			Name: caseAdmission.Corporate.CorporateName,
		},
		Payer: responses.CasesAdmission_Payer{
			Id:   caseAdmission.Payer.Id,
			Name: caseAdmission.Payer.PayerName,
		},
		ClaimType: responses.CasesAdmission_ClaimType{
			Id:   caseAdmission.ClaimType.Id,
			Name: caseAdmission.ClaimType.Name,
		},
		Status: responses.CasesAdmission_Status{
			Id:   caseAdmission.Status.Id,
			Name: caseAdmission.Status.Name,
		},
		CaseNo:           caseAdmission.Case.CaseNo,
		AdmissionDate:    caseAdmission.Case.AdmissionDate,
		DischargeDate:    caseAdmission.Case.DischargeDate,
		RegistrationDate: caseAdmission.Case.RegistrationDate,
		InitialDiagnose: responses.CasesAdmission_InitialDiagnose{
			Date:  caseAdmission.Case.InitialDiagnoseDate,
			Cause: caseAdmission.Case.InitialDiagnoseCause,
			ICD: []responses.CaseAdmission_InitialDiagnose_ICD{
				{Code: caseAdmission.Case.InitialDiagnoseIcd1.DiagnoseCode, Description: caseAdmission.Case.InitialDiagnoseIcd1.DiagnoseDesc},
				{Code: caseAdmission.Case.InitialDiagnoseIcd2.DiagnoseCode, Description: caseAdmission.Case.InitialDiagnoseIcd2.DiagnoseDesc},
				{Code: caseAdmission.Case.InitialDiagnoseIcd3.DiagnoseCode, Description: caseAdmission.Case.InitialDiagnoseIcd3.DiagnoseDesc},
				{Code: caseAdmission.Case.InitialDiagnoseIcd4.DiagnoseCode, Description: caseAdmission.Case.InitialDiagnoseIcd4.DiagnoseDesc},
				{Code: caseAdmission.Case.InitialDiagnoseIcd5.DiagnoseCode, Description: caseAdmission.Case.InitialDiagnoseIcd5.DiagnoseDesc},
			},
		},
		FinalDiagnose: responses.CasesAdmission_FinalDiagnose{
			Cause: caseAdmission.Case.FinalDiagnoseCause,
			ICD: []responses.CaseAdmission_FinalDiagnose_ICD{
				{Code: caseAdmission.Case.FinalDiagnoseIcd1.DiagnoseCode, Description: caseAdmission.Case.FinalDiagnoseIcd1.DiagnoseDesc},
				{Code: caseAdmission.Case.FinalDiagnoseIcd2.DiagnoseCode, Description: caseAdmission.Case.FinalDiagnoseIcd2.DiagnoseDesc},
				{Code: caseAdmission.Case.FinalDiagnoseIcd3.DiagnoseCode, Description: caseAdmission.Case.FinalDiagnoseIcd3.DiagnoseDesc},
				{Code: caseAdmission.Case.FinalDiagnoseIcd4.DiagnoseCode, Description: caseAdmission.Case.FinalDiagnoseIcd4.DiagnoseDesc},
				{Code: caseAdmission.Case.FinalDiagnoseIcd5.DiagnoseCode, Description: caseAdmission.Case.FinalDiagnoseIcd5.DiagnoseDesc},
			},
		},
		Remarks:                  caseAdmission.Case.Remarks,
		RequestorTypeID:          caseAdmission.Case.RequestorTypeId,
		PathBeneficiarySignature: caseAdmission.Case.PathBeneficiarySignature,
		PathBeneficiaryPhoto:     caseAdmission.Case.PathBeneficiaryPhoto,
		PathBeneficiaryIdCard:    caseAdmission.Case.PathBeneficiaryIdCard,
		CaseId:                   caseAdmission.Case.CaseId,
		BeneficiaryPlanId:        caseAdmission.Case.BeneficiaryPlanId,
		CreateBy:                 caseAdmission.Case.CreateBy,
		CreateDate:               caseAdmission.Case.CreateDate,
		UpdateBy:                 caseAdmission.Case.UpdateBy,
		UpdateDate:               caseAdmission.Case.UpdateDate,
		IsDeleted:                caseAdmission.Case.IsDeleted,
		DoctorName:               caseAdmission.Case.DoctorName,
		Reason:                   caseAdmission.Case.Reason,
		LinkCaseId:               caseAdmission.Case.LinkCaseId,
		IsHighPlan:               caseAdmission.Case.IsHighPlan,
		ReasonClaimTypeId:        caseAdmission.Case.ReasonClaimTypeId,
	}

	// === Billing Summary ===
	billingSummary := getCaseSummaryResponse.BillingSummary

	claimDetails := []responses.BillingSummary_ClaimDetail{}
	for i := range billingSummary.ClaimDetail {
		cd := billingSummary.ClaimDetail[i]
		benefit := entities.Benefit{}
		if i < len(billingSummary.Benefit) {
			benefit = billingSummary.Benefit[i]
		}
		claimDetails = append(claimDetails, responses.BillingSummary_ClaimDetail{
			BenefitId:     benefit.Id,
			BenefitCode:   benefit.Code,
			BenefitName:   benefit.Name,
			ClaimDetailId: cd.Id,
			Incurred:      cd.AmountIncurred,
			Approved:      cd.AmountCovered,
			Excess:        cd.AmountExcess,
			Remarks:       cd.Remarks,
		})
	}

	response.BillingSummary = responses.CaseSummary_BillingSummary{
		Id:           billingSummary.Case.Id,
		CaseId:       billingSummary.Case.CaseId,
		ClaimDetails: claimDetails,
		Corporate: responses.BillingSummary_Corporate{
			CorporateId:   billingSummary.Corporate.Id,
			CorporateName: billingSummary.Corporate.CorporateName,
		},
		Payer: responses.BillingSummary_Payer{
			PayerId:   billingSummary.Payer.Id,
			PayerName: billingSummary.Payer.PayerName,
		},
		TotalAmounts: responses.BillingSummary_TotalAmount{
			TotalIncurred: billingSummary.Case.TotalIncurred,
			TotalApproved: billingSummary.Case.TotalApproved,
			TotalExcess:   billingSummary.Case.TotalExcess,
		},
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get cases detail by case id
// @Description Get cases detail by case id
// @Tags Case
// @Accept json
// @Produce json
// @Security BearerToken
// @Param id path int true "Case ID"
// @Success 200 {object} responses.Global{data=responses.GetCaseDetail}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Cases/{id}/Detail [get]
func (controller *CaseControllerImpl) GetCasesDetailByCaseId(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	caseId := ctx.Params("Id")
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

	getCasesDetailResponse, err := controller.CaseService.ReadCasesDetailByCaseId(ctx.Context(), parsedCaseId)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getCasesDetailResponse == nil || len(getCasesDetailResponse) <= 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	caseDetailResponses := make([]responses.GetCaseDetail, 0)

	for _, getCaseDetailResponse := range getCasesDetailResponse {
		caseResponse := *responses.NewGetCaseDetail()
		caseResponse.Case.Id = getCaseDetailResponse.Case.Id
		caseResponse.Case.CaseNo = getCaseDetailResponse.Case.CaseNo
		caseResponse.Case.AdmissionDate = *helpers.ToSQLDateTimeString(getCaseDetailResponse.Case.AdmissionDate)
		caseResponse.MedicalService.Id = getCaseDetailResponse.MedicalService.Id
		caseResponse.MedicalService.Name = getCaseDetailResponse.MedicalService.Name
		caseResponse.SubMedicalService.Id = getCaseDetailResponse.SubMedicalService.Id
		caseResponse.SubMedicalService.Name = getCaseDetailResponse.SubMedicalService.Name
		caseResponse.PlanMaster.Id = getCaseDetailResponse.PlanMaster.Id
		caseResponse.PlanMaster.Name = getCaseDetailResponse.PlanMaster.Name
		caseResponse.PlanMaster.Code = getCaseDetailResponse.PlanMaster.Code
		caseResponse.Provider.Id = getCaseDetailResponse.Provider.Id
		caseResponse.Provider.Name = getCaseDetailResponse.Provider.Name
		caseResponse.Beneficiary.Id = getCaseDetailResponse.Beneficiary.Id
		caseResponse.Beneficiary.MemberName = getCaseDetailResponse.Beneficiary.MemberName
		caseResponse.Beneficiary.ClientCardNo = getCaseDetailResponse.Beneficiary.ClientCardNo
		caseResponse.Beneficiary.EmployeeMemberId = getCaseDetailResponse.Beneficiary.EmployeeMemberId
		caseResponse.IndPolicy.Id = getCaseDetailResponse.IndPolicy.Id
		caseResponse.IndPolicy.PolicyNo = getCaseDetailResponse.IndPolicy.PolicyNo
		caseResponse.Policy.Id = getCaseDetailResponse.Policy.Id
		caseResponse.Policy.PolicyNo = getCaseDetailResponse.Policy.PolicyNo
		caseResponse.Policy.PolicyHolder = getCaseDetailResponse.Policy.PolicyHolder
		caseResponse.Corporate.Id = getCaseDetailResponse.Corporate.Id
		caseResponse.Corporate.CorporateName = getCaseDetailResponse.Corporate.CorporateName
		caseResponse.Payer.Id = getCaseDetailResponse.Payer.Id
		caseResponse.Payer.PayerName = getCaseDetailResponse.Payer.PayerName

		caseDetailResponses = append(caseDetailResponses, caseResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    caseDetailResponses,
	})
}

// @Summary Get current status case
// @Description Get current status case
// @Tags Case
// @Accept json
// @Produce json
// @Security BearerToken
// @Param id path int true "Case ID"
// @Success 200 {object} responses.Global{data=[]responses.GetCurrentStatusCase}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/Cases/Current/Status/{id} [get]
func (controller *CaseControllerImpl) GetCurrentStatusCase(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	caseId := ctx.Params("id")
	if caseId == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	parsedcaseId, err := strconv.Atoi(caseId)
	if parsedcaseId <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_CASE_ID",
		})
	}

	getCurrentStatusCaseResponse, err := controller.CaseService.ReadCurrentStatusCase(ctx.Context(), parsedcaseId)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getCurrentStatusCaseResponse == nil || len(getCurrentStatusCaseResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetCurrentStatusCase, 0, len(getCurrentStatusCaseResponse))

	for _, currentStatusCase := range getCurrentStatusCaseResponse {
		getCurrentStatusCaseResponse := responses.NewGetCurrentStatusCase()
		getCurrentStatusCaseResponse.Case.Id = currentStatusCase.Case.Id
		getCurrentStatusCaseResponse.Case.CaseStatusId = currentStatusCase.Case.CaseStatusId
		getCurrentStatusCaseResponse.Case.Reason = currentStatusCase.Case.Reason
		getCurrentStatusCaseResponse.Status.Id = currentStatusCase.Status.Id
		getCurrentStatusCaseResponse.Status.Name = currentStatusCase.Status.Name

		response = append(response, *getCurrentStatusCaseResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})

}

// @Summary Get Billing Case Information by case id
// @Description Get Billing Information by case id
// @Tags Billing
// @Accept json
// @Produce json
// @Security BearerToken
// @Param caseId path int true "Case ID"
// @Success 200 {object} responses.Global{data=responses.GetBillingCaseInformation}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/billing/caseInformation/{caseId} [get]
func (controller *CaseControllerImpl) GetBillingCaseInformation(ctx *fiber.Ctx) error {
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

	// DTO permintaan
	requestDTO := models.NewDTO()
	requestDTO.Case.Id = parsedCaseId

	// Ambil data dari service
	resultList, err := controller.CaseService.ReadBillingCaseInfomationByCaseId(ctx.Context(), *requestDTO)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "FAILED_TO_READ_BILLING_CASE_INFORMATION",
		})
	}

	if len(resultList) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	data := resultList[0]

	// Susun response utama
	response := responses.NewGetBillingCaseInformation()
	response.Cases = responses.GetBillingCaseInformation_Cases{
		Id:                    data.Case.Id,
		CaseId:                data.Case.CaseId,
		CaseNo:                data.Case.CaseNo,
		AdmissionDate:         data.Case.AdmissionDate,
		DischargeDate:         data.Case.DischargeDate,
		CaseStatusId:          data.Case.CaseStatusId,
		DoctorName:            data.Case.DoctorName,
		SubMedicalServiceId:   data.Case.SubMedicalServiceId,
		SubMedicalServiceName: data.SubMedicalService.Name,
		MedicalServiceId:      data.MedicalService.Id,
		MedicalServiceName:    data.MedicalService.Name,
		PlanId:                data.Case.PlanId,
		PlanCode:              data.PlanMaster.Code,
		ClaimType: responses.GetBillingCaseInformation_ClaimType{
			Id:          data.ClaimType.Id,
			Name:        data.ClaimType.Name,
			Description: data.ClaimType.Description,
		},
		RegistrationDate:      data.Case.RegistrationDate,
		InitialDiagnoseIcdId:  data.Case.InitialDiagnoseIcdId,
		InitialDiagnoseIcd2Id: data.Case.InitialDiagnoseIcd2Id,
		InitialDiagnoseIcd3Id: data.Case.InitialDiagnoseIcd3Id,
		InitialDiagnoseIcd4Id: data.Case.InitialDiagnoseIcd4Id,
		InitialDiagnoseIcd5Id: data.Case.InitialDiagnoseIcd5Id,
		FinalDiagnoseIcd1Id:   data.Case.FinalDiagnoseIcd1Id,
		FinalDiagnoseIcd2Id:   data.Case.FinalDiagnoseIcd2Id,
		FinalDiagnoseIcd3Id:   data.Case.FinalDiagnoseIcd3Id,
		FinalDiagnoseIcd4Id:   data.Case.FinalDiagnoseIcd4Id,
		FinalDiagnoseIcd5Id:   data.Case.FinalDiagnoseIcd5Id,
		Reason:                data.Case.Reason,
		CreateBy:              data.Case.CreateBy,
		CreateDate:            data.Case.CreateDate,
		Remarks:               data.Case.Remarks,
		IsHighPlan:            data.Case.IsHighPlan,
	}

	response.Monitoring = responses.GetBillingCaseInformation_CaseMonitoring{
		Id: data.CaseMonitoring.Id,
		Assessment: responses.GetBillingCaseInformation_CaseAssessment{
			MedicNo:   data.CaseAssessment.MedicNo,
			RoomClass: data.RoomClass.Name,
			RoomPrice: data.CaseAssessment.RoomPrice,
		},
	}

	response.Claim = responses.GetBillingCaseInformation_Claim{
		ClaimNo:           data.Claim.ClaimNo,
		ProviderInvoiceNo: data.Claim.ProviderInvoiceNo,
	}

	response.Invoice = responses.GetBillingCaseInformation_ClaimBatch{
		InvoiceNumber: data.ClaimBatch.InvoiceNumber,
	}

	response.Beneficiary = responses.GetBillingCaseInformation_Beneficiary{
		Id:             data.Beneficiary.Id,
		ClientCardNo:   data.Beneficiary.ClientCardNo,
		ClientMemberId: data.Beneficiary.ClientMemberId,
		MemberName:     data.Beneficiary.MemberName,
		JoinDate:       data.Beneficiary.JoinDate,
		Birthdate:      data.Beneficiary.Birthdate,
	}

	response.Policy = responses.GetBillingCaseInformation_Policy{
		Id:                 data.Policy.Id,
		PolicyNo:           data.Policy.PolicyNo,
		PolicyHolder:       data.Policy.PolicyHolder,
		StartDate:          data.Policy.StartDate,
		EndDate:            data.Policy.EndDate,
		PolicyInformation:  data.Policy.PolicyInformation,
		IndividualPolicyNo: data.IndPolicy.PolicyNo, // pastikan ini sudah dipetakan dengan benar di repository
	}

	response.Corporate = responses.GetBillingCaseInformation_Corporate{
		Id:            data.Corporate.Id,
		CorporateName: data.Corporate.CorporateName,
		CorporateCode: data.Corporate.CorporateCode,
	}

	response.Payer = responses.GetBillingCaseInformation_Payer{
		Id:        data.Payer.Id,
		PayerName: data.Payer.PayerName,
		PayerCode: data.Payer.PayerCode,
	}

	response.Provider = responses.GetBillingCaseInformation_Provider{
		Id:   data.Provider.Id,
		Name: data.Provider.Name,
		Code: data.Provider.Code,
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
