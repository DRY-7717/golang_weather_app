package response

type WeatherResponse struct {
	ID          int     `json:"id"`
	City        string  `json:"city"`
	Temprature  float64 `json:"temprature"`
	WeatherDesc string  `json:"weather_desc"`
	CollectedAt string  `json:"collected_at"`
}
