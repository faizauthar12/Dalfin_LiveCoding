package responses

import (
	"time"

	"github.com/faizauthar12/Dalfin_LiveCoding/app/models"
)

type ReadingCreateResponse struct {
	ID           string            `json:"id"`
	AssessmentID string            `json:"assessmentId"`
	DeviceID     string            `json:"deviceId"`
	Timestamp    *time.Time        `json:"timestamp"`
	DeviceType   string            `json:"deviceType"`
	Parameter    *models.Parameter `json:"parameters"`
	Status       string            `json:"status"`
	CreatedAt    *time.Time        `json:"createdAt"`
}
