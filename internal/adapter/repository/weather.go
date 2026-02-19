package repository

import (
	"context"
	"golang_weather_app/core/domain/entity"
	"golang_weather_app/core/domain/model"
	"golang_weather_app/utils/pagination"

	"time"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type WeatherRepoInterface interface {
	CreateWeather(ctx context.Context, req entity.WeatherEntity) error
	FindLatestWeather(ctx context.Context, city string) (*entity.WeatherEntity, error)
	GetHistory(ctx context.Context, city string, page, pageSize int) ([]entity.WeatherEntity, int64, error)
}

type WeatherRepository struct {
	DB *gorm.DB
}

func NewWeatherRepository(db *gorm.DB) WeatherRepoInterface {
	return &WeatherRepository{
		DB: db,
	}
}

// CreateWeather implements WeatherRepoInterface.
func (w *WeatherRepository) CreateWeather(ctx context.Context, req entity.WeatherEntity) error {
	modelWeather := model.Weather{
		City:        req.City,
		Temprature:  req.Temprature,
		WeatherDesc: req.WeatherDesc,
		CollectedAt: time.Now(),
	}

	if err := w.DB.Create(&modelWeather).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] CreateWeather - 1 ")
		return err
	}
	return nil
}

// FindLatestWeather implements WeatherRepoInterface.
func (w *WeatherRepository) FindLatestWeather(ctx context.Context, city string) (*entity.WeatherEntity, error) {
	modelWeather := model.Weather{}

	err := w.DB.Where("city = ?", city).Order("collected_at desc").First(&modelWeather).Error

	if err != nil {
		log.Err(err).Msg("[REPOSITORY] FindLatestWeather - 1 ")
		return nil, err
	}

	return &entity.WeatherEntity{
		ID:          modelWeather.ID,
		City:        modelWeather.City,
		Temprature:  modelWeather.Temprature,
		WeatherDesc: modelWeather.WeatherDesc,
		CollectedAt: modelWeather.CollectedAt,
	}, nil

}

// GetHistory implements WeatherRepoInterface.
func (w *WeatherRepository) GetHistory(ctx context.Context, city string, page, pageSize int) ([]entity.WeatherEntity, int64, error) {
	var (
		total        int64
		modelWeather []model.Weather
	)

	query := w.DB.Model(&model.Weather{})

	if city != "" {
		query = query.Where("city = ?", city)
	}

	if err := query.Count(&total).Error; err != nil {
		log.Err(err).Msg("[REPOSITORY] GetHistory - 1 ")
		return nil, 0, err
	}

	err := query.Scopes(pagination.Paginate(page, pageSize)).Order("collected_at desc").Find(&modelWeather).Error

	if err != nil {
		log.Err(err).Msg("[REPOSITORY] GetHistory - 2 ")
		return nil, 0, err
	}

	weatherEntities := make([]entity.WeatherEntity, 0, len(modelWeather))
	for _, weather := range modelWeather {

		weatherEntities = append(weatherEntities, entity.WeatherEntity{
			ID:          weather.ID,
			City:        weather.City,
			Temprature:  weather.Temprature,
			WeatherDesc: weather.WeatherDesc,
			CollectedAt: weather.CollectedAt,
		})

	}

	return weatherEntities, total, nil

}
