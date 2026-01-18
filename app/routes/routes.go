package routes

import (
	"net/http"

	"github.com/faizauthar12/Dalfin_LiveCoding/app/controllers"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/handlers"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/middlewares"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/models"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/responses"
	"github.com/gofiber/fiber/v2"
)

func NewHTTPRoute() *fiber.App {

	// initialize controller
	readingController := controllers.InitReadingController()

	f := handlers.MainHTTPHandler()

	// ===================
	// Public Routes
	// ===================
	fPublic := f.Group("/")

	// health check
	fPublic.Get("/health", healthCheck)

	tokenMiddleware := middlewares.TokenMiddleware()
	fAuth := f.Group("/", tokenMiddleware)

	fAuth.Post("/api/devices/:device_id/readings", readingController.CreateReading)

	return f
}

func healthCheck(c *fiber.Ctx) error {
	response := &models.Response{
		StatusCode: http.StatusOK,
	}
	return responses.SendResponse(c, response)
}
