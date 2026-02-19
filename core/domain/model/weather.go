package model

import (
	"time"
)

type Weather struct {
	ID          int       `gorm:"column:id;primaryKey"`
	City        string    `gorm:"column:city"`
	Temprature  float64   `gorm:"column:temprature"`
	WeatherDesc string    `gorm:"column:weather_desc"`
	CollectedAt time.Time `gorm:"column:collected_at;autoCreateTime"`
}

func (Weather) TableName() string {
	return "weather_datas"
}
