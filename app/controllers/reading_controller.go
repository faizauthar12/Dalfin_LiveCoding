package controllers

import (
	"net/http"

	"github.com/faizauthar12/Dalfin_LiveCoding/app/models"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/responses"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/usecases"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/validators"
	"github.com/gofiber/fiber/v2"
)

type IReadingController interface {
	CreateReading(cfiber *fiber.Ctx) error
	GetReading(cfiber *fiber.Ctx) error
}

type readingController struct {
	readingUseCase   usecases.IReadingUseCase
	readingValidator validators.IReadingValidator
}

func NewReadingController(
	readingUseCase usecases.IReadingUseCase,
	readingValidator validators.IReadingValidator,
) IReadingController {
	return &readingController{
		readingUseCase:   readingUseCase,
		readingValidator: readingValidator,
	}
}

func (c *readingController) CreateReading(cfiber *fiber.Ctx) error {

	response := &models.Response{}

	request, errorLog := c.readingValidator.CreateReadingValidator(cfiber)
	if errorLog != nil {
		response.StatusCode = errorLog.StatusCode
		response.Error = errorLog
		return responses.SendResponse(cfiber, response)
	}

	readingData, errorLog := c.readingUseCase.CreateReading(request)
	if errorLog != nil {
		response.StatusCode = errorLog.StatusCode
		response.Error = errorLog
		return responses.SendResponse(cfiber, response)
	}

	response.StatusCode = http.StatusOK
	response.Data = readingData
	return responses.SendResponse(cfiber, response)
}

func (c *readingController) GetReading(cfiber *fiber.Ctx) error {

	response := &models.Response{}

	request, errorLog := c.readingValidator.GetReadingValidator(cfiber)
	if errorLog != nil {
		response.StatusCode = errorLog.StatusCode
		response.Error = errorLog
		return responses.SendResponse(cfiber, response)
	}

	readingData, pagination, errorLog := c.readingUseCase.GetReading(request)
	if errorLog != nil {
		response.StatusCode = errorLog.StatusCode
		response.Error = errorLog
		return responses.SendResponse(cfiber, response)
	}

	response.StatusCode = http.StatusOK
	response.Data = readingData
	response.Pagination = pagination
	return responses.SendResponse(cfiber, response)
}
