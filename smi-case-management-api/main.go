package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"smi-case-management-api/controllers"
	"smi-case-management-api/databases"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/repositories"
	"smi-case-management-api/services"

	_ "smi-case-management-api/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/swagger"
	"github.com/joho/godotenv"
)

//	@title				SMI Case Management API
//	@version			1.0
//	@description	SMI Case Management API
//	@BasePath			/

//	@securityDefinitions.apikey	BearerToken
//	@in							header
//	@name						Authorization
//	@description		Please insert JWT with "Bearer " into field

func main() {

	// Load env
	err := godotenv.Load()
	if err != nil {
		log.Println(err)
		log.Fatalln("Error loading .env file")
	}

	// Initialize database
	db, err := databases.NewSqlServer()
	if err != nil {
		log.Fatalln(err)
	}

	// Initialize repositories
	activityRepository := repositories.NewActivityRepository()
	caseRepository := repositories.NewCaseRepository()
	documentRepository := repositories.NewDocumentRepository()
	medicalServiceRepository := repositories.NewMedicalServiceRepository()
	subMedicalServiceRepository := repositories.NewSubMedicalServiceRepository()
	beneficiaryRepository := repositories.NewBeneficiaryRepository()
	providerRepository := repositories.NewProviderRepository()
	claimRepository := repositories.NewClaimRepository()
	roomTypeRepository := repositories.NewRoomTypeRepository()
	roomClassRepository := repositories.NewRoomClassRepository()
	icdRepository := repositories.NewIcdRepository()
	relatedConditionRepository := repositories.NewRelatedConditionRepository()
	preAdmissionAssesmentRepository := repositories.NewPreAdmissionAssessmentRepository()
	statusRepository := repositories.NewStatusRepository()
	diagnoseRepository := repositories.NewDiagnoseRepository()
	monitoringRepository := repositories.NewMonitoringRepository()
	dischargeRepository := repositories.NewDischargeRepository()

	// Initialize services
	activityService := services.NewActivityService(activityRepository, db)
	caseService := services.NewCaseService(caseRepository, db)
	documentService := services.NewDocumentService(documentRepository, db)
	medicalServiceService := services.NewMedicalServiceService(medicalServiceRepository, db)
	subMedicalServiceService := services.NewSubMedicalServiceService(subMedicalServiceRepository, db)
	beneficiaryService := services.NewBeneficiaryService(beneficiaryRepository, db)
	providerService := services.NewProviderService(providerRepository, db)
	claimService := services.NewClaimService(claimRepository, db)
	roomTypeService := services.NewRoomTypeService(roomTypeRepository, db)
	roomClassService := services.NewRoomClassService(roomClassRepository, db)
	icdService := services.NewIcdService(icdRepository, db)
	relatedConditionService := services.NewRelatedConditionService(relatedConditionRepository, db)
	preAdmissionAssessmentService := services.NewPreAdmissionAssessmentService(preAdmissionAssesmentRepository, db)
	statusService := services.NewStatusService(statusRepository, db)
	diagnoseService := services.NewDiagnoseService(diagnoseRepository, db)
	monitoringService := services.NewMonitoringService(monitoringRepository, db)
	dischargeService := services.NewDischargeService(dischargeRepository, db)

	// Initialize controllers
	activityController := controllers.NewActivityController(activityService, caseService, documentService)
	activityCategoryController := controllers.NewActivityCategoryController(activityService)
	activitySubjectController := controllers.NewActivitySubjectController(activityService)
	activityStatusController := controllers.NewActivityStatusController(activityService)
	documentController := controllers.NewDocumentController(documentService)
	caseController := controllers.NewCaseController(caseService)
	medicalServiceController := controllers.NewMedicalServiceController(medicalServiceService)
	subMedicalServiceController := controllers.NewSubMedicalServiceController(subMedicalServiceService)
	membershipController := controllers.NewMembershipController(beneficiaryService)
	providerController := controllers.NewProviderController(providerService)
	claimController := controllers.NewClaimController(claimService)
	preAdmissionSubmittedFormController := controllers.NewPreAdmissionSubmittedFormController(caseService)
	roomTypeController := controllers.NewRoomTypeController(roomTypeService)
	roomClassController := controllers.NewRoomClassController(roomClassService)
	preDiagnoseController := controllers.NewPreDiagnoseController(icdService)
	relatedConditionController := controllers.NewRelatedConditionController(relatedConditionService)
	preAdmissionAssessmentController := controllers.NewPreAdmissionAssessmentController(preAdmissionAssessmentService, caseService)
	statusApprovalController := controllers.NewStatusApprovalController(caseService, statusService)
	diagnoseController := controllers.NewDiagnoseController(diagnoseService)
	monitoringController := controllers.NewMonitoringController(monitoringService)
	dischargeController := controllers.NewDischargeController(dischargeService)

	// Fiber configuration
	fiberConfig := fiber.Config{
		IdleTimeout: time.Second * 5,
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			// Status code defaults to 500
			code := fiber.StatusInternalServerError

			// Retrieve the custom status code if it's a *fiber.Error
			var e *fiber.Error
			if errors.As(err, &e) {
				code = e.Code
			}

			// Send custom error page
			err = ctx.Status(code).JSON(responses.Global{
				Message: fmt.Sprintf("%v", err.Error()),
			})

			if err != nil {
				// In case the SendFile fails
				return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
					Message: "INTERNAL_SERVER_ERROR",
				})
			}

			// Return from handler
			return nil
		},
	}

	// Initialize Fiber
	app := fiber.New(fiberConfig)

	// CORS (TODO: For security reason, CORS need to be configured properly)
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",                                      // Allows all origins
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS", // Allows all methods
		AllowHeaders: "*",                                      // Allows all headers
	}))

	// Initialize API endpoint prefix
	api := app.Group("/api")

	// Use JWT Middleware
	//api.Use(middlewares.JWTMiddleware())

	// Initialize API version
	v1 := api.Group("/v1")
	v2 := api.Group("/v2")

	// Activity API (v1)
	activityApi := v1.Group("/Activity")
	activityApi.Get("/", activityController.GetActivities)
	activityApi.Get("/:activityId", activityController.GetActivity)
	activityApi.Post("/", activityController.PostActivity)
	activityApi.Patch("/:activityId", activityController.PatchActivity)
	activityApi.Get("/:activityId/Remark", activityController.GetActivityRemarks)
	activityApi.Post("/:activityId/Remark", activityController.PostActivityRemark)
	activityApi.Get("/:activityId/DocumentChecklist", activityController.GetActivityDocumentChecklists)
	activityApi.Post("/:activityId/DocumentChecklist", activityController.PostActivityDocumentChecklist)
	activityApi.Patch("/:activityId/DocumentChecklist/:activityDocChecklistId", activityController.PatchActivityDocumentChecklist)
	activityApi.Patch("/:activityId/DocumentChecklist/:activityDocChecklistId", activityController.PatchActivityDocumentChecklist)
	activityApi.Get("/DocumentChecklistSection/:activityId", activityController.ReadActivityDocChecklistSec)

	// DocumentChecklistSection API (v1)
	documentChecklistSectionApi := v1.Group("/DocumentChecklistSection")
	documentChecklistSectionApi.Get("/Activity/:activityId", activityController.ReadActivityDocChecklistSec)

	// Activity Category API (v1)
	activityCategoryApi := v1.Group("/ActivityCategory")
	activityCategoryApi.Get("/", activityCategoryController.GetActivityCategories)

	// Activity Subject API (v1)
	activitySubjectApi := v1.Group("/ActivitySubject")
	activitySubjectApi.Get("/", activitySubjectController.GetActivitySubjects)

	// ActivityStatus API (v1)
	activityStatusApi := v1.Group("/ActivityStatus")
	activityStatusApi.Get("/", activityStatusController.GetActivityStatuses)

	// DocSection API (v1)
	docSectionApi := v1.Group("/DocSection")
	docSectionApi.Get("/", documentController.GetDocSections)

	// DocCategory API (v1)
	docCategoryApi := v1.Group("/DocCategory")
	docCategoryApi.Get("/", documentController.GetDocCategories)

	// DocTypeAPI (v1)
	docTypeApi := v1.Group("/DocType")
	docTypeApi.Get("/", documentController.GetDocTypes)

	// DocCheklistAPI (v1)
	docChecklistApi := v1.Group("/ViewDocumentChecklist")
	docChecklistApi.Get("", documentController.GetDocChecklistByCaseId)

	markedDocument := v1.Group("/MarkedDocument")
	markedDocument.Put("/:Id", documentController.PutMarkedDocument)

	// RelatedCondition API (v1)
	relatedCondition := v1.Group("/RelatedCondition")
	relatedCondition.Get("", relatedConditionController.GetRelatedConditions)

	// Cases API (v1)
	caseApiV1 := v1.Group("/Cases")
	caseApiV1.Get("/:Id", caseController.GetCasePreAdmissionData)
	caseApiV1.Get("/:Id/Detail", caseController.GetCasesDetailByCaseId)
	caseApiV1.Get("/:Id/Summary", caseController.GetCaseSummary)
	caseApiV1.Get("/Current/Status/:id", caseController.GetCurrentStatusCase)

	// Cases API (v2)
	caseApi := v2.Group("/Cases")
	caseApi.Post("/Search", caseController.PostSearchCases)

	// Medical Service API (v1)
	medicalServiceApi := v1.Group("/MedicalService")
	medicalServiceApi.Get("/", medicalServiceController.GetMedicalServices)

	// Sub Medical Service API (v1)
	subMedicalServiceApi := v1.Group("/SubMedicalService")
	subMedicalServiceApi.Get("/", subMedicalServiceController.GetSubMedicalServices)

	// MemberInformation API (v1)
	memberInformationApi := v1.Group("/MemberInformation")
	memberInformationApi.Get("/:id", membershipController.ReadMemberInformation)

	// ProviderList API (v1)
	providerListApi := v1.Group("/ProviderList")
	providerListApi.Get("", providerController.GetProviderList)

	// ClaimType API (v1)
	claimTypeApi := v1.Group("/ClaimType")
	claimTypeApi.Get("", claimController.GetClaimTypeList)

	// PreAdmission API (v1)
	preAdmissionApi := v1.Group("/PreAdmission")
	preAdmissionApi.Put("/Assessment/Update", preAdmissionAssessmentController.PutPreAdmissionAssessment)
	preAdmissionApi.Post("/Assessment/Submit", preAdmissionAssessmentController.PostPreAdmissionAssessment)

	// PreAdmissionSubmittedForm API (v1)
	preAdmissionSubmittedFormApi := v1.Group("/PreAdmissionSubmitedForm")
	preAdmissionSubmittedFormApi.Post("", preAdmissionSubmittedFormController.PostPreAdmission)
	preAdmissionSubmittedFormApi.Put("/Update/:caseId", preAdmissionSubmittedFormController.PutPreAdmission)

	// PreAdmissionAssessment API (v1)
	preAdmissionAssessmentApi := v1.Group("/PreAdmissionAssessment")
	preAdmissionAssessmentApi.Put("/AddPreDiagnose", preAdmissionAssessmentController.PatchSubmitPreDiagnose)

	// RoomType API (v1)
	roomTypeApi := v1.Group("/RoomType")
	roomTypeApi.Get("", roomTypeController.GetRoomTypeList)

	// RoomClass API (v1)
	roomClassApi := v1.Group("/RoomClass")
	roomClassApi.Get("", roomClassController.GetRoomClassList)

	// PreDiagnose API (v1)
	preDiagnoseApi := v1.Group("/PreDiagnose")
	preDiagnoseApi.Get("/Search", preDiagnoseController.ReadPreDiagnose)

	// Statusl API (v1)
	statusMonitoringApi := v1.Group("/Status")
	statusMonitoringApi.Get("/Cases/:Id", statusApprovalController.GetStatusMonitoring)

	// StatusApproval API (v1)
	statusApprovalApi := v1.Group("/StatusApproval")
	statusApprovalApi.Put("/:caseId", statusApprovalController.PutStatusApproval)
	statusApprovalApi.Get("/Assessment/:caseId", statusApprovalController.GetStatusApproval)
	statusApprovalApi.Get("/PreAdmission", statusApprovalController.GetStatusApprovalPreAdmission)

	// Diagnose API (v1)
	diagnoseApi := v1.Group("/Diagnose")
	diagnoseApi.Patch("/Final/Update/:id", diagnoseController.PatchFinalDiagnose)
	diagnoseApi.Get("/:caseId", diagnoseController.GetInitialAndFinalDiagnoseByCaseId)

	// Monitoring API (v1)
	monitoringApi := v1.Group("/Monitoring")
	monitoringApi.Post("/Record", monitoringController.PostMonitoringRecord)
	monitoringApi.Get("/:id", monitoringController.GetMonitoringByCaseId)
	monitoringApi.Patch("/Record/:id", monitoringController.PatchMonitoringRecord)

	// Billing API (v1)
	BillingApi := v1.Group("/billing")
	BillingApi.Get("/claimDetails/:caseId", claimController.GetBillingClaimDetails)
	BillingApi.Get("/caseInformation/:caseId", caseController.GetBillingCaseInformation)

	// Discharge API (v1)
	dischargeApi := v1.Group("/Cases")
	dischargeApi.Get("/Discharge/Approval/:caseId", dischargeController.GetDischargeFinalApproval)

	// Swagger UI (https://github.com/swaggo/swag)
	app.Get("/*", swagger.HandlerDefault)

	// Start server
	err = app.Listen(os.Getenv("SERVER_HOST") + ":" + os.Getenv("SERVER_PORT"))
	// err = app.Listen(":8080")
	if err != nil {
		log.Fatalln(err)
	}
}
