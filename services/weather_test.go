package services

import "testing"

func TestWeather(t *testing.T) {
	coords, err := NewCoordinates(35.20859806115655, -109.32120429716372)
	if err != nil {
		t.Error(err)
	}

	w := NewWeather()
	res, err := w.GetForecast(coords)
	if err != nil {
		t.Error(err)
	}

	t.Log(res)
}
