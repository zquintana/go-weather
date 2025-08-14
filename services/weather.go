package services

import (
	"resty.dev/v3"
)

type WeatherPeriods struct {
	Name          string
	Temperature   int
	ShortForecast string
}
type WeatherResponseProperties struct {
	Periods []WeatherPeriods `json:"periods"`
}
type WeatherResponse struct {
	Properties WeatherResponseProperties `json:"properties"`
}

type Weather struct {
	client *resty.Client
}
type WeatherOpt = func(*Weather)

func NewWeather(opts ...WeatherOpt) *Weather {
	w := &Weather{
		client: resty.New(),
	}

	for _, opt := range opts {
		opt(w)
	}

	return w
}

func (w *Weather) GetForecast(coords Coordinates) (*WeatherResponse, error) {
	discovery := NewPointDiscovery(WithPointDiscoveryClient(w.client))
	resp, err := discovery.Discover(coords)
	if err != nil {
		return nil, err
	}

	return w.GetForecastFromUrl(resp.Properties.Forecast)
}

func (w *Weather) GetForecastFromUrl(url string) (*WeatherResponse, error) {
	res, err := w.client.R().
		SetResult(&WeatherResponse{}).
		Get(url)

	if err != nil {
		return nil, err
	}

	return res.Result().(*WeatherResponse), nil
}
