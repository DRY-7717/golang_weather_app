package router

import (
	"golang_weather_app/core/service"
	"golang_weather_app/internal/adapter/handler"
	"golang_weather_app/internal/adapter/repository"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func WeatherRouter(api fiber.Router, db *gorm.DB) {

	weatherRepository := repository.NewWeatherRepository(db)
	weatherService := service.NewWeatherService(weatherRepository)
	weatherHandler := handler.NewWeatherHandler(weatherService)

	api.Get("/current-weather", weatherHandler.FindCurrentWeather)
	api.Get("/history-weather", weatherHandler.FindHistoryWeather)

}
