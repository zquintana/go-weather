package model

import "github.com/zquintana/weather-go/services"

type ApiWeatherResponse struct {
	ShortForecast          string `json:"shortForecast"`
	Temperature            int    `json:"temperature"`
	TemperatureDescription string `json:"temperatureDescription"`
}

func DescribeTemp(temp int) string {
	switch {
	case temp <= 0:
		return "Colder than a penguin’s freezer."
	case temp <= 32:
		return "Ice cube weather — bring marshmallows for the igloo."
	case temp <= 50:
		return "Chilly enough to make your hoodie your best friend."
	case temp <= 68:
		return "Perfect ‘I might actually go outside’ weather."
	case temp <= 80:
		return "Warm enough for shorts, but not for regretting them."
	case temp <= 95:
		return "Sweat-level: public sauna."
	case temp <= 105:
		return "So hot, your flip-flops might fuse to the pavement."
	default:
		return "Welcome to the surface of the sun — hydration is now a full-time job."
	}
}

func NewApiWeatherResponse(govResp *services.WeatherResponse) ApiWeatherResponse {
	currentPeriod := govResp.Properties.Periods[0]

	return ApiWeatherResponse{
		ShortForecast:          currentPeriod.ShortForecast,
		Temperature:            currentPeriod.Temperature,
		TemperatureDescription: DescribeTemp(currentPeriod.Temperature),
	}
}
