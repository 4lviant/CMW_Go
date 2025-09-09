package controllers

import (
	"database/sql"
	"errors"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/requests"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type DocumentController interface {
	GetDocSections(ctx *fiber.Ctx) error
	GetDocCategories(ctx *fiber.Ctx) error
	GetDocTypes(ctx *fiber.Ctx) error
	GetDocChecklistByCaseId(ctx *fiber.Ctx) error
	PutMarkedDocument(ctx *fiber.Ctx) error
}

type DocumentControllerImpl struct {
	DocumentService services.DocumentService
}

func NewDocumentController(documentService services.DocumentService) DocumentController {
	return &DocumentControllerImpl{
		DocumentService: documentService,
	}
}

// @Summary Get all document sections
// @Description Get all document sections
// @Tags DocSection
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetDocSection}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/DocSection [get]
func (controller *DocumentControllerImpl) GetDocSections(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	readDocSectionsResponse, err := controller.DocumentService.ReadDocSections(ctx.Context())

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "READ_DOC_SECTIONS_FAILED",
		})
	}

	if len(readDocSectionsResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetDocSection, 0, len(readDocSectionsResponse))

	for _, readDocSectionResponse := range readDocSectionsResponse {
		docSection := *responses.NewGetDocSection()
		docSection.Id = *readDocSectionResponse.DocSection.Id
		docSection.Name = readDocSectionResponse.DocSection.Name
		docSection.Remark = readDocSectionResponse.DocSection.Remark
		response = append(response, docSection)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get all document categories
// @Description Get all document categories
// @Tags DocCategory
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetDocCategory}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/DocCategory [get]
func (controller *DocumentControllerImpl) GetDocCategories(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	readDocCategoriesResponse, err := controller.DocumentService.ReadDocCategories(ctx.Context())

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "READ_DOC_CATEGORIES_FAILED",
		})
	}

	if len(readDocCategoriesResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetDocCategory, 0, len(readDocCategoriesResponse))

	for _, readDocCategoryResponse := range readDocCategoriesResponse {
		docCategory := *responses.NewGetDocCategory()
		docCategory.Id = *readDocCategoryResponse.DocCategory.Id
		docCategory.Name = readDocCategoryResponse.DocCategory.Name
		docCategory.Remark = readDocCategoryResponse.DocCategory.Remark
		response = append(response, docCategory)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get all document types
// @Description Get all document types
// @Tags DocType
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetDocType}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/DocType [get]
func (controller *DocumentControllerImpl) GetDocTypes(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	readDocTypesResponse, err := controller.DocumentService.ReadDocTypes(ctx.Context())

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "READ_DOC_CATEGORIES_FAILED",
		})
	}

	if len(readDocTypesResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetDocType, 0, len(readDocTypesResponse))

	for _, readDocTypeResponse := range readDocTypesResponse {
		docType := *responses.NewGetDocType()
		docType.Id = *readDocTypeResponse.DocType.Id
		docType.Name = readDocTypeResponse.DocType.Name
		docType.Remark = readDocTypeResponse.DocType.Remark
		response = append(response, docType)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Get all document checklist by case id
// @Description Get all document checklist by case id
// @Tags DocChecklist
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Param caseId query int true "Case ID"
// @Success 200 {object} responses.Global{data=[]responses.GetDocChecklist}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/ViewDocumentChecklist [get]
func (controller *DocumentControllerImpl) GetDocChecklistByCaseId(ctx *fiber.Ctx) error {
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

	readDocChecklistResponse, err := controller.DocumentService.ReadDocChecklistByCaseId(ctx.Context(), parsedCaseId)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if len(readDocChecklistResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetDocChecklist, 0, len(readDocChecklistResponse))

	for _, readDocChecklist := range readDocChecklistResponse {
		docChecklist := *responses.NewGetDocChecklist()
		docChecklist.Cases.Id = readDocChecklist.Case.Id
		docChecklist.ActivityDoc.Id = readDocChecklist.ActivityDocChecklist.Id
		docChecklist.ActivityDoc.IsMarked = readDocChecklist.ActivityDocChecklist.IsMarked
		docChecklist.DocSection.Id = readDocChecklist.DocSection.Id
		docChecklist.DocSection.SectionProcess = readDocChecklist.DocSection.Name
		docChecklist.DocCategory.Id = readDocChecklist.DocCategory.Id
		docChecklist.DocCategory.CategoryDocument = readDocChecklist.DocCategory.Name
		docChecklist.DocType.Id = readDocChecklist.DocType.Id
		docChecklist.DocType.DocType = readDocChecklist.DocType.Name
		docChecklist.Activity.Id = readDocChecklist.Activity.Id
		docChecklist.Activity.IdStatus = readDocChecklist.Activity.ActivityStatusId
		docChecklist.Status.Name = readDocChecklist.Status.Name
		docChecklist.ActivityDoc.CreatedBy = readDocChecklist.ActivityDocChecklist.CreatedBy
		docChecklist.ActivityDoc.CreatedDate = readDocChecklist.ActivityDocChecklist.CreatedDate
		docChecklist.ActivityDoc.MarkedBy = readDocChecklist.ActivityDocChecklist.MarkedBy
		docChecklist.ActivityDoc.MarkedDate = readDocChecklist.ActivityDocChecklist.MarkedDate
		response = append(response, docChecklist)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}

// @Summary Update document checklist
// @Description Update document checklist
// @Tags DocChecklist
// @Accept  json
// @Produce  json
// @Security BearerToken
// @Param Id path int true "Id Acticity Document Cheklist"
// @Param body body requests.PutMarkedDocument true "Put Marked Document"
// @Success 200 {object} responses.Global
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/MarkedDocument/{Id} [put]
func (controller *DocumentControllerImpl) PutMarkedDocument(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	idDocChecklist := ctx.Params("Id", "0")

	if idDocChecklist == "0" {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ID_DOC_CHECKLIST",
		})
	}

	parsedIdDocChecklist, err := strconv.Atoi(idDocChecklist)

	if parsedIdDocChecklist <= 0 || err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_ID_DOC_CHECKLIST",
		})
	}

	var putMarkedDocumentRequest requests.PutMarkedDocument
	if err := ctx.BodyParser(&putMarkedDocumentRequest); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(responses.Global{
			Message: "INVALID_REQUEST_BODY",
		})
	}

	putMarkedDocumentResponse, err := controller.DocumentService.PutMarkedDocument(ctx.Context(), parsedIdDocChecklist, putMarkedDocumentRequest)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
				Message: "DATA_NOT_FOUND",
			})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
			Error:   err.Error(),
		})
	}

	response := make([]responses.PutMarkedDocument, 0)

	putMarkedDocument := *responses.NewPutMarkedDocument()
	putMarkedDocument.Id = parsedIdDocChecklist
	putMarkedDocument.IsMarked = putMarkedDocumentResponse.IsMarked
	putMarkedDocument.MarkedDate = putMarkedDocumentResponse.MarkedDate
	putMarkedDocument.MarkedBy = putMarkedDocumentResponse.MarkedBy
	response = append(response, putMarkedDocument)

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})
}
