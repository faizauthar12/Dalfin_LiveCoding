package middlewares

import (
	"net/http"

	"github.com/faizauthar12/Dalfin_LiveCoding/app/config"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/models"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/responses"
	"github.com/gofiber/fiber/v2"
)

func TokenMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		cfg := config.Get()

		// check the header
		XToken := c.Request().Header.Peek("X-TOKEN")
		if string(XToken) != cfg.Token {

			response := &models.Response{
				StatusCode: http.StatusUnauthorized,
			}
			return responses.SendResponse(c, response)
		}

		return c.Next()
	}
}
