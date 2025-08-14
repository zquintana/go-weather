package services

import (
	"errors"
	"strconv"
	"strings"
)

type Coordinates struct {
	lat float64
	lon float64
}

var ErrInvalidCoordinates = errors.New("invalid coordinates: latitude must be between -90 and 90, longitude must be between -180 and 180")
var ErrUnknownCoordinateFormat = errors.New("unknown coordinate format")

func NewCoordinatesFromString(coords string) (Coordinates, error) {
	parts := strings.Split(coords, ",")
	if len(parts) != 2 {
		return Coordinates{}, ErrUnknownCoordinateFormat
	}

	lat, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return Coordinates{}, err
	}

	lon, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return Coordinates{}, err
	}

	return NewCoordinates(lat, lon)
}

func NewCoordinates(lat, lon float64) (Coordinates, error) {
	if lat < -90 || lat > 90 {
		return Coordinates{}, ErrInvalidCoordinates
	}
	if lon < -180 || lon > 180 {
		return Coordinates{}, ErrInvalidCoordinates
	}
	return Coordinates{
		lat: lat,
		lon: lon,
	}, nil
}
