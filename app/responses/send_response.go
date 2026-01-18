package responses

import (
	"net/http"

	"github.com/faizauthar12/Dalfin_LiveCoding/app/models"
	"github.com/gofiber/fiber/v2"
)

func SendResponse(cfiber *fiber.Ctx, response *models.Response) error {

	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusCreated {
		response.Success = false
	} else {
		response.Success = true
	}

	return cfiber.Status(response.StatusCode).JSON(response)
}
