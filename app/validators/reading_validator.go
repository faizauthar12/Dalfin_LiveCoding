package validators

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/faizauthar12/Dalfin_LiveCoding/app/constants"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/models"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/requests"
	"github.com/gofiber/fiber/v2"
)

type IReadingValidator interface {
	CreateReadingValidator(cfiber *fiber.Ctx) (*requests.ReadingsCreateHTTPBody, *models.Error)
	GetReadingValidator(cfiber *fiber.Ctx) (*requests.ReadingGetHTPPBody, *models.Error)
}

type readingValidator struct{}

func NewReadingValidator() IReadingValidator {
	return &readingValidator{}
}

func (v *readingValidator) CreateReadingValidator(cfiber *fiber.Ctx) (*requests.ReadingsCreateHTTPBody, *models.Error) {

	requestBody := &requests.ReadingsCreateHTTPBody{}
	errorMessages := []string{}

	if err := cfiber.BodyParser(requestBody); err != nil {
		errJson, _ := json.Marshal(err)
		fmt.Println(string(errJson))

		errorMessages = append(errorMessages, constants.ERROR_MESSAGE_INVALID_JSON)
		errorModel := &models.Error{
			StatusCode: http.StatusInternalServerError,
			Code:       constants.ERROR_CODE_INVALID_JSON,
			Message:    errorMessages,
		}

		return nil, errorModel
	}

	deviceId := cfiber.Params("device_id")
	if deviceId != "" {
		requestBody.DeviceID = deviceId
	}

	if requestBody.Status != "" {
		_, isStatusExists := requests.ReadingStatus[requestBody.Status]
		if !isStatusExists {
			errorMessages = append(errorMessages, fmt.Sprintf(constants.ERROR_MESSAGE_VALIDATION, "status", requests.ValidReadingStatus))
		}
	} else {
		errorMessages = append(errorMessages, fmt.Sprintf(constants.ERROR_MESSAGE_VALIDATION, "status", requests.ValidReadingStatus))
	}

	if len(errorMessages) != 0 {
		errorModel := &models.Error{
			StatusCode: http.StatusBadRequest,
			Code:       constants.ERROR_CODE_INVALID_JSON,
			Message:    errorMessages,
		}

		return nil, errorModel
	}

	return requestBody, nil
}

func (v *readingValidator) GetReadingValidator(cfiber *fiber.Ctx) (*requests.ReadingGetHTPPBody, *models.Error) {

	errorMessages := []string{}

	request := &requests.ReadingGetHTPPBody{}

	err := cfiber.QueryParser(request)
	if err != nil {
		errJson, _ := json.Marshal(err)
		fmt.Println(string(errJson))

		errorModel := &models.Error{
			StatusCode: http.StatusInternalServerError,
			Code:       constants.ERROR_CODE_INVALID_JSON,
			Message:    errorMessages,
		}

		return nil, errorModel
	}

	if request.Page <= 0 {
		request.Page = 1
	}

	if request.Limit <= 0 {
		request.Limit = 10
	}

	return request, nil
}
