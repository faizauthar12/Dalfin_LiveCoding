package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func MainHTTPHandler() *fiber.App {

	fiberApp := fiber.New(
		fiber.Config{
			AppName:           "Dalfin Live Code Test",
			EnablePrintRoutes: true,
		},
	)

	// midleware
	fiberApp.Use(
		cors.New(),
		logger.New(),
		recover.New(),
	)

	return fiberApp
}
