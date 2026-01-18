package utils

import "github.com/google/uuid"

func GenerateUUIDV7() string {

	uuidv7, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}

	return uuidv7.String()
}
