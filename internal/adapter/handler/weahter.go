package handler

import (
	"golang_weather_app/core/service"
	"golang_weather_app/internal/adapter/handler/response"
	"golang_weather_app/utils/pagination"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type WeatherHandlerInterface interface {
	FindCurrentWeather(c *fiber.Ctx) error
	FindHistoryWeather(c *fiber.Ctx) error
}

type WeatherHandler struct {
	WeatherServiceInterface service.WeatherServiceInterface
}

func NewWeatherHandler(weatherServiceInterface service.WeatherServiceInterface) WeatherHandlerInterface {
	return &WeatherHandler{
		WeatherServiceInterface: weatherServiceInterface,
	}
}

// FindCurrentWeather implements WeatherHandlerInterface.
func (w *WeatherHandler) FindCurrentWeather(c *fiber.Ctx) error {
	var (
		respWeather = response.WeatherResponse{}
		resp        = response.SuccessResponseDefault{}
		respErr     = response.ErrorResponseDefault{}
		ctx         = c.UserContext()
	)

	city := c.Query("city", "")

	result, err := w.WeatherServiceInterface.GetCurrentWeather(ctx, city)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] FindCurrentWeather - 1 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusNotFound).JSON(respErr)
	}

	respWeather.ID = result.ID
	respWeather.City = result.City
	respWeather.Temprature = result.Temprature
	respWeather.WeatherDesc = result.WeatherDesc
	respWeather.CollectedAt = result.CollectedAt.Format("02 Jan 2006 15:04:05")

	resp.Meta.Message = "Get current weather successfully"
	resp.Meta.Status = true
	resp.Data = respWeather
	resp.Pagination = nil
	return c.Status(fiber.StatusOK).JSON(resp)
}

// FindHistoryWeather implements WeatherHandlerInterface.
func (w *WeatherHandler) FindHistoryWeather(c *fiber.Ctx) error {
	var (
		respWeather = []response.WeatherResponse{}
		resp        = response.SuccessResponseDefault{}
		respErr     = response.ErrorResponseDefault{}
		ctx         = c.UserContext()
	)

	city := c.Query("city", "")
	page, pageSize := pagination.GetPaginationParams(c)

	results, total, err := w.WeatherServiceInterface.GetWeatherHistory(ctx, city, page, pageSize)

	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] FindHistoryWeather - 1 ")
		respErr.Message = err.Error()
		respErr.Status = false
		return c.Status(fiber.StatusInternalServerError).JSON(respErr)
	}

	for _, result := range results {
		respWeather = append(respWeather, response.WeatherResponse{
			ID:          result.ID,
			City:        result.City,
			Temprature:  result.Temprature,
			WeatherDesc: result.WeatherDesc,
			CollectedAt: result.CollectedAt.Format("02 Jan 2006 15:04:05"),
		})
	}

	paginationMeta := pagination.CalculatePaginationMeta(page, pageSize, total)

	resp.Meta.Message = "Fetch all weather successfully"
	resp.Meta.Status = true
	resp.Data = respWeather
	resp.Pagination = &paginationMeta
	return c.Status(fiber.StatusOK).JSON(resp)

}
