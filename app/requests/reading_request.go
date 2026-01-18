package requests

import (
	"time"

	"github.com/faizauthar12/Dalfin_LiveCoding/app/models"
)

type ReadingsCreateHTTPBody struct {
	Timestamp  *time.Time        `json:"timestamp"`
	DeviceType string            `json:"deviceType"`
	Parameters *models.Parameter `json:"parameters"`
	Status     string            `json:"status"`
	DeviceID   string            `json:"-"`
}

var ReadingStatus = map[string]bool{
	"normal":   true,
	"warning":  true,
	"critical": true,
}

const ValidReadingStatus = "normal, warning, critical"

type ReadingGetHTPPBody struct {
	DeviceID string `json:"deviceId"`
	Page     int64  `form:"page"`
	Limit    int64  `from:"limit"`
}
