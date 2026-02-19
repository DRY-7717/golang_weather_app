package service

import (
	"context"
	"encoding/json"
	"fmt"
	"golang_weather_app/core/domain/entity"
	"golang_weather_app/internal/adapter/handler/response"
	"golang_weather_app/internal/adapter/repository"

	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/rs/zerolog/log"
)

type WeatherServiceInterface interface {
	IngestWeatherData(ctx context.Context) error
	GetCurrentWeather(ctx context.Context, city string) (*entity.WeatherEntity, error)
	GetWeatherHistory(ctx context.Context, city string, page, pageSize int) ([]entity.WeatherEntity, int64, error)
}

type WeatherService struct {
	WeatherRepo repository.WeatherRepoInterface
	HttpClient  *http.Client
}

func NewWeatherService(weatherRepo repository.WeatherRepoInterface) WeatherServiceInterface {

	return &WeatherService{
		WeatherRepo: weatherRepo,
		HttpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

}

const (
	GeocodingAPI = "https://geocoding-api.open-meteo.com/v1/search"
	ForecastAPI  = "https://api.open-meteo.com/v1/forecast"
	TargetCity   = "Jakarta"
)

func (w *WeatherService) fetchCoordinates(cityName string) (float64, float64, error) {
	params := url.Values{}
	params.Set("name", cityName)
	params.Set("count", "1")
	params.Set("language", "en")
	params.Set("format", "json")

	reqURL := fmt.Sprintf("%s?%s", GeocodingAPI, params.Encode())
	resp, err := w.HttpClient.Get(reqURL)

	if err != nil {
		log.Err(err).Msg("geocoding request failed")
		return 0, 0, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Err(err).Msg("failed to read geocoding response")
		return 0, 0, err
	}

	var result response.GeocodingResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Err(err).Msg("failed to parse geocoding response")
		return 0, 0, err
	}

	if len(result.Results) == 0 {
		log.Error().Str("city", cityName).Msg("no results found")
		return 0, 0, err
	}

	city := result.Results[0]
	log.Printf("Found city: %s, %s — Lat: %f, Lon: %f", city.Name, city.Country, city.Latitude, city.Longitude)
	return city.Latitude, city.Longitude, nil
}

func (w *WeatherService) fetchCurrentTemperature(lat, lon float64) (float64, string, error) {
	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%f", lat))
	params.Set("longitude", fmt.Sprintf("%f", lon))
	params.Set("hourly", "temperature_2m")
	params.Set("forecast_days", "1")
	params.Set("timezone", "Asia/Jakarta")

	reqURL := fmt.Sprintf("%s?%s", ForecastAPI, params.Encode())
	resp, err := w.HttpClient.Get(reqURL)
	if err != nil {
		return 0, "", fmt.Errorf("forecast request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Err(err).Msg("failed to read forecast response")
		return 0, "", err
	}

	var result response.ForecastResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Err(err).Msg("failed to parse forecast response")
		return 0, "", err
	}

	if len(result.Hourly.Temperature2m) == 0 {
		return 0, "", fmt.Errorf("no temperature data available")
	}

	// Find the closest hour to current time
	now := time.Now()
	currentHour := now.Format("2006-01-02T15:00")
	temp := result.Hourly.Temperature2m[0]
	desc := ""

	for i, t := range result.Hourly.Time {
		if t == currentHour {
			temp = result.Hourly.Temperature2m[i]
			desc = fmt.Sprintf("Temperature at %s", t)
			break
		}
	}

	if desc == "" {
		desc = fmt.Sprintf("Latest available temperature data at %s", result.Hourly.Time[0])
	}

	return temp, desc, nil
}

// IngestWeatherData implements WeatherServiceInterface.
func (w *WeatherService) IngestWeatherData(ctx context.Context) error {
	log.Info().
		Str("city", TargetCity).
		Msg("Starting weather data ingestion")

	lat, lon, err := w.fetchCoordinates(TargetCity)
	if err != nil {
		log.Err(err).Msg("[SERVICE] IngestWeatherData - failed to get coordinates ")
		return err
	}

	temp, desc, err := w.fetchCurrentTemperature(lat, lon)
	if err != nil {
		log.Err(err).Msg("[SERVICE] IngestWeatherData - failed to get temperature ")
		return err
	}

	entityWeather := entity.WeatherEntity{
		City:        TargetCity,
		Temprature:  temp,
		WeatherDesc: desc,
	}

	if err := w.WeatherRepo.CreateWeather(ctx, entityWeather); err != nil {
		return fmt.Errorf("failed to save weather data: %w", err)
	}

	log.Printf("Weather data saved — City: %s, Temp: %.2f°C, Desc: %s", TargetCity, temp, desc)
	return nil
}

// GetCurrentWeather implements WeatherServiceInterface.
func (w *WeatherService) GetCurrentWeather(ctx context.Context, city string) (*entity.WeatherEntity, error) {
	if city == "" {
		city = TargetCity
	}

	return w.WeatherRepo.FindLatestWeather(ctx, city)
}

// GetWeatherHistory implements WeatherServiceInterface.
func (w *WeatherService) GetWeatherHistory(ctx context.Context, city string, page int, pageSize int) ([]entity.WeatherEntity, int64, error) {
	if city == "" {
		city = TargetCity
	}

	return w.WeatherRepo.GetHistory(ctx, city, page, pageSize)
}
