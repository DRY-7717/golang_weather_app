package entity

import "time"

type WeatherEntity struct {
	ID          int       `json:"id"`
	City        string    `json:"city"`
	Temprature  float64   `json:"temprature"`
	WeatherDesc string    `json:"weather_desc"`
	CollectedAt time.Time `json:"collected_at"`
}
