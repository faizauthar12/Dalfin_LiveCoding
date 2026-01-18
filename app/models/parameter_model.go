package models

type Parameter struct {
	RespiratoryRate int64 `json:"respiratoryRate"`
	TidalVolume     int64 `json:"tidalVolume"`
	PeakPressure    int64 `json:"peakPressure"`
	Peep            int64 `json:"peep"`
}
