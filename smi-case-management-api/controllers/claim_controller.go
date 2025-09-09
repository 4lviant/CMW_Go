package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type ClaimController interface {
	GetClaimTypeList(ctx *fiber.Ctx) error
	GetBillingClaimDetails(ctx *fiber.Ctx) error
}

type ClaimControllerImpl struct {
	ClaimService services.ClaimService
}

func NewClaimController(claimService services.ClaimService) ClaimController {
	return &ClaimControllerImpl{
		ClaimService: claimService,
	}
}

// @Summary Get claim type
// @Description Get claim type
// @Tags Claim
// @Accept json
// @Produce json
// @Security BearerToken
// @Success 200 {object} responses.Global{data=[]responses.GetClaimType}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/ClaimType [get]
func (controller *ClaimControllerImpl) GetClaimTypeList(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	getClaimTypeListResponse, err := controller.ClaimService.ReadClaimTypeList(ctx.Context())
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getClaimTypeListResponse == nil || len(*getClaimTypeListResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetClaimType, 0, len(*getClaimTypeListResponse))

	for _, claimType := range *getClaimTypeListResponse {
		getClaimTypeListResponse := responses.NewGetClaimType()
		getClaimTypeListResponse.Id = claimType.Id
		getClaimTypeListResponse.Name = claimType.Name

		response = append(response, *getClaimTypeListResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})

}

// @Summary Get Billing Claim Details by case id
// @Description Get Billing Claim Details by case id
// @Tags Billing
// @Accept json
// @Produce json
// @Security BearerToken
// @Param caseId path int true "Case ID"
// @Success 200 {object} responses.Global{data=responses.GetBillingClaimDetail}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/billing/claimDetails/{caseId} [get]
func (controller *ClaimControllerImpl) GetBillingClaimDetails(ctx *fiber.Ctx) error {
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

	// siapkan request DTO
	readBillingClaimDetailByCaseIdRequest := models.NewDTO()
	readBillingClaimDetailByCaseIdRequest.Case.Id = parsedCaseId

	// ambil data dari service
	readBillingClaimDetailByCaseIdResponse, err := controller.ClaimService.ReadBillingClaimDetailByCaseId(ctx.Context(), *readBillingClaimDetailByCaseIdRequest)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "FAILED_TO_READ_BILLING_CLAIM_DETAIL",
		})
	}

	if len(readBillingClaimDetailByCaseIdResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	finalResponse := responses.NewGetBillingClaimDetail()
	finalResponse.Cases = responses.GetBillingClaimDetail_Cases{
		Id:     readBillingClaimDetailByCaseIdResponse[0].Case.Id,
		CaseId: readBillingClaimDetailByCaseIdResponse[0].Case.CaseId,
		CaseNo: readBillingClaimDetailByCaseIdResponse[0].Case.CaseNo,
	}
	finalResponse.Provider = responses.GetBillingClaimDetail_Provider{
		Id:   readBillingClaimDetailByCaseIdResponse[0].Provider.Id,
		Name: *readBillingClaimDetailByCaseIdResponse[0].Provider.Name,
	}

	claimsMap := make(map[int]*responses.GetBillingClaimDetail_Claim)

	for _, item := range readBillingClaimDetailByCaseIdResponse {
		claimId := 0
		if item.Claim.Id != nil {
			claimId = *item.Claim.Id
		}

		// cek apakah claim sudah ditambahkan
		if _, exists := claimsMap[claimId]; !exists {
			claim := responses.NewGetBillingClaimDetail_Claim()
			claim.Id = item.Claim.Id
			claim.ClaimNo = item.Claim.ClaimNo
			claim.CaseId = item.Claim.CaseId
			claim.ProviderInvoiceNo = item.Claim.ProviderInvoiceNo
			claim.ProviderExcessPaid = item.Claim.ProviderExcessPaid
			claimsMap[claimId] = claim
		}

		// isi detail
		detail := responses.NewGetBillingClaimDetail_Detail()
		detail.ClaimDetail = responses.GetBillingClaimDetail_ClaimDetail{
			Id:             item.ClaimDetail.Id,
			AmountIncurred: item.ClaimDetail.AmountIncurred,
			AmountCovered:  item.ClaimDetail.AmountCovered,
			AmountExcess:   item.ClaimDetail.AmountExcess,
			Remarks:        item.ClaimDetail.Remarks,
			Qty:            item.ClaimDetail.Qty,
		}
		detail.Benefit = responses.GetBillingClaimDetail_Benefit{
			Id:   item.Benefit.Id,
			Name: item.Benefit.Name,
		}

		claimsMap[claimId].Details = append(claimsMap[claimId].Details, *detail)
	}

	// masukkan claim ke dalam response
	for _, claim := range claimsMap {
		finalResponse.Claims = append(finalResponse.Claims, *claim)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    *finalResponse, // karena tipe return di swagger {data=responses.GetBillingClaimDetail}
	})
}
