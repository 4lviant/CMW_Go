package helpers

import (
	"log"
	"smi-case-management-api/models/responses"

	"github.com/gofiber/fiber/v2"
)

func PanifIfError(err error) {
	if err != nil {
		panic(err)
	}
}

func InternalServerErrorHandler(ctx *fiber.Ctx) {
	if r := recover(); r != nil {
		log.Println(r.(error).Error())
		ctx.Status(fiber.StatusInternalServerError).JSON(responses.Global{
			Message: "INTERNAL_SERVER_ERROR",
		})
	}
}
