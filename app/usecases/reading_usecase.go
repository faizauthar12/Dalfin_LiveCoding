package usecases

import (
	"time"

	"github.com/faizauthar12/Dalfin_LiveCoding/app/models"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/requests"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/responses"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/utils"
)

type IReadingUseCase interface {
	CreateReading(request *requests.ReadingsCreateHTTPBody) (*responses.ReadingCreateResponse, *models.Error)
	GetReading(request *requests.ReadingGetHTPPBody) ([]*responses.ReadingCreateResponse, *models.Pagination, *models.Error)
}

type readingUseCase struct{}

func NewReadingUseCase() IReadingUseCase {
	return &readingUseCase{}
}

func (u *readingUseCase) CreateReading(request *requests.ReadingsCreateHTTPBody) (*responses.ReadingCreateResponse, *models.Error) {

	timeNow := time.Now().UTC()

	response := &responses.ReadingCreateResponse{
		ID:           utils.GenerateUUIDV7(),
		AssessmentID: "24bd5613-538b-441d-9fe3-cc94a725671c",
		DeviceID:     request.DeviceID,
		Timestamp:    request.Timestamp,
		DeviceType:   request.DeviceType,
		Parameter:    request.Parameters,
		Status:       request.Status,
		CreatedAt:    &timeNow,
	}

	return response, nil
}

func (u *readingUseCase) GetReading(request *requests.ReadingGetHTPPBody) ([]*responses.ReadingCreateResponse, *models.Pagination, *models.Error) {

	timeNow := time.Now().UTC()

	items := []*responses.ReadingCreateResponse{}
	for ii := 0; ii <= 10; ii++ {
		item := &responses.ReadingCreateResponse{
			ID:           utils.GenerateUUIDV7(),
			AssessmentID: "24bd5613-538b-441d-9fe3-cc94a725671c",
			DeviceID:     request.DeviceID,
			Timestamp:    &timeNow,
			DeviceType:   "ventilator",
			Parameter: &models.Parameter{
				RespiratoryRate: 16,
				TidalVolume:     450,
				PeakPressure:    25,
				Peep:            5,
			},
			Status:    "normal",
			CreatedAt: &timeNow,
		}

		items = append(items, item)
	}

	var total int64 = 100
	totalPage := total / request.Limit

	pagination := &models.Pagination{
		Page:       request.Page,
		Limit:      request.Limit,
		Total:      total,
		TotalPages: totalPage,
	}

	return items, pagination, nil
}
