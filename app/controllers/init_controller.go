package controllers

import (
	"github.com/faizauthar12/Dalfin_LiveCoding/app/usecases"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/validators"
)

func InitReadingController() IReadingController {
	// validator
	readingValidator := validators.NewReadingValidator()

	// usecase
	readingUseCase := usecases.NewReadingUseCase()

	return NewReadingController(readingUseCase, readingValidator)
}
