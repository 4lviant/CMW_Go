package middlewares

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

// verify JWT token
func JWTMiddleware() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		authHeader := ctx.Get("Authorization")
		if authHeader == "" {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "UNAUTHORIZED",
			})
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		log.Println("Token: ", tokenString)

		claims := jwt.MapClaims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		// check expiry jwt
		exp, ok := claims["exp"].(float64)
		if !ok {
			log.Println("Invalid JWT: no expiry claim found")
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "Token does not have an expiration claim",
			})
		}

		// convert expiry to time.Time
		expiryTime := time.Unix(int64(exp), 0)
		if time.Now().After(expiryTime) {
			log.Println("Expired JWT: token has expired")
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "JWT has expired",
			})
		}

		if err != nil {
			log.Println("Error parsing JWT: ", err)
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "Invalid JWT",
			})
		}

		if !token.Valid {
			log.Println("Invalid JWT: token is not valid")
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "Invalid JWT",
			})
		}

		ctx.Locals("user", claims)
		return ctx.Next()
	}
}
