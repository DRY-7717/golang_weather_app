package router

import (
	"golang_weather_app/config"
	"golang_weather_app/core/service"
	"golang_weather_app/internal/adapter/repository"
	scheduler "golang_weather_app/internal/adapter/sheduler"
	"time"

	"github.com/gofiber/contrib/swagger"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/rs/zerolog/log"
)

func Init(config *config.Config) (*fiber.App, *scheduler.Scheduler) {

	// get connection database
	db, err := config.ConnectionPostgres()
	if err != nil {
		log.Error().Err(err).Msg("Error connecting to database")
	}

	// Start scheduler
	weatherRepository := repository.NewWeatherRepository(db.DB)
	weatherService := service.NewWeatherService(weatherRepository)
	sched := scheduler.NewScheduler(weatherService)
	sched.Start()

	// set fiber
	app := fiber.New(fiber.Config{
		IdleTimeout:  10 * time.Second,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})

	app.Use(cors.New(
		cors.Config{
			AllowOrigins: "*",
		},
	))

	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${method} ${path} (${latency})\n",
	}))

	// 	docs = "./docs/dev.swagger.json"
	// }

	app.Use(swagger.New(swagger.Config{
		BasePath: "/api",
		FilePath: "./docs/docs.swagger.json",
		Path:     "swagger",
		Title:    "Swagger API Docs",
		CacheAge: -1,
	}))

	api := app.Group("/api")

	// check api run
	api.Get("/check", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ok",
			"message":   "Server is running",
			"timestamp": time.Now().Unix(),
		})
	})

	WeatherRouter(api, db.DB)

	return app, sched

}
