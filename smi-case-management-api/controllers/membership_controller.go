package controllers

import (
	"smi-case-management-api/helpers"
	"smi-case-management-api/models/responses"
	"smi-case-management-api/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type MembershipController interface {
	ReadMemberInformation(ctx *fiber.Ctx) error
}

type MembershipControllerImpl struct {
	BeneficiaryService services.BeneficiaryService
}

func NewMembershipController(beneficiaryService services.BeneficiaryService) MembershipController {
	return &MembershipControllerImpl{
		BeneficiaryService: beneficiaryService,
	}
}

// @Summary Get member information
// @Description Get member information
// @Tags Membership
// @Accept json
// @Produce json
// @Security BearerToken
// @Param id path int true "Beneficiary ID"
// @Success 200 {object} responses.Global{data=[]responses.GetMemberInformation}
// @Failure 400 {object} responses.Global
// @Failure 404 {object} responses.Global
// @Failure 500 {object} responses.Global
// @Router /api/v1/MemberInformation/{id} [get]
func (controller *MembershipControllerImpl) ReadMemberInformation(ctx *fiber.Ctx) error {
	defer helpers.InternalServerErrorHandler(ctx)

	beneficiaryId := ctx.Params("id")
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

	getMemberInformationResponse, err := controller.BeneficiaryService.ReadMemberInformation(ctx.Context(), parsedBeneficiaryId)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}

	if getMemberInformationResponse == nil || len(*getMemberInformationResponse) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(responses.Global{
			Message: "DATA_NOT_FOUND",
		})
	}

	response := make([]responses.GetMemberInformation, 0, len(*getMemberInformationResponse))

	for _, memberInformation := range *getMemberInformationResponse {
		getMemberInformationResponse := responses.NewGetMemberInformationResponse()
		getMemberInformationResponse.Beneficiary.Id = memberInformation.Beneficiary.Id
		getMemberInformationResponse.Beneficiary.PatientName = memberInformation.Beneficiary.MemberName
		getMemberInformationResponse.Beneficiary.BirthDate = memberInformation.Beneficiary.Birthdate
		getMemberInformationResponse.Beneficiary.CardNumber = memberInformation.Beneficiary.ClientCardNo
		getMemberInformationResponse.Beneficiary.MemberId = memberInformation.Beneficiary.ClientMemberId
		getMemberInformationResponse.Beneficiary.JoinDate = memberInformation.Beneficiary.JoinDate
		getMemberInformationResponse.Beneficiary.ExpiredDate = memberInformation.Beneficiary.ExpiredDate
		getMemberInformationResponse.BeneficiaryPlan.Id = memberInformation.BeneficiaryPlan.Id
		getMemberInformationResponse.IndPolicy.Id = memberInformation.IndPolicy.Id
		getMemberInformationResponse.IndPolicy.IndPolicyNo = memberInformation.IndPolicy.PolicyNo
		getMemberInformationResponse.Policy.Id = memberInformation.Policy.Id
		getMemberInformationResponse.Policy.PolicyHolder = memberInformation.Policy.PolicyNo
		getMemberInformationResponse.Corporate.Id = memberInformation.Corporate.Id
		getMemberInformationResponse.Corporate.Name = memberInformation.Corporate.CorporateName
		getMemberInformationResponse.Payer.Id = memberInformation.Payer.Id
		getMemberInformationResponse.Payer.Name = memberInformation.Payer.PayerName

		response = append(response, getMemberInformationResponse)
	}

	return ctx.Status(fiber.StatusOK).JSON(responses.Global{
		Message: "SUCCESS",
		Data:    response,
	})

}
