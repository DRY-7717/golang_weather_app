package scheduler

import (
	"context"
	"golang_weather_app/core/service"
	"log"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron *cron.Cron
	svc  service.WeatherServiceInterface
}

func NewScheduler(svc service.WeatherServiceInterface) *Scheduler {
	return &Scheduler{
		cron: cron.New(),
		svc:  svc,
	}
}

func (s *Scheduler) Start() {
	// Run immediately on startup

	go func() {
		log.Println("Running initial weather ingestion...")
		if err := s.svc.IngestWeatherData(context.Background()); err != nil {
			log.Printf("Initial ingestion error: %v", err)
		}
	}()

	// Schedule every 15 minutes: "*/15 * * * *"
	_, err := s.cron.AddFunc("*/15 * * * *", func() {
		log.Println("Scheduled weather ingestion triggered")
		if err := s.svc.IngestWeatherData(context.Background()); err != nil {
			log.Printf("Scheduled ingestion error: %v", err)
		}
	})
	if err != nil {
		log.Fatalf("Failed to schedule weather ingestion: %v", err)
	}

	s.cron.Start()
	log.Println("Scheduler started — ingesting weather data every 15 minutes")
}

func (s *Scheduler) Stop() {
	s.cron.Stop()
	log.Println("Scheduler stopped")
}
