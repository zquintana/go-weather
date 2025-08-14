package services

import (
	"fmt"
	"resty.dev/v3"
)

type PointDiscoveryResponseProps struct {
	Forecast string `json:"forecast"`
}
type PointDiscoveryResponse struct {
	Properties PointDiscoveryResponseProps `json:"properties"`
}
type PointDiscovery struct {
	client *resty.Client
}
type PointDiscoveryOpt = func(*PointDiscovery)

func WithPointDiscoveryClient(client *resty.Client) PointDiscoveryOpt {
	return func(p *PointDiscovery) {
		p.client = client
	}
}
func NewPointDiscovery(opts ...PointDiscoveryOpt) *PointDiscovery {
	p := &PointDiscovery{
		client: resty.New(),
	}

	for _, opt := range opts {
		opt(p)
	}

	return p
}

func (d *PointDiscovery) Discover(coords Coordinates) (*PointDiscoveryResponse, error) {
	res, err := d.client.R().
		SetResult(&PointDiscoveryResponse{}).
		Get(fmt.Sprintf("https://api.weather.gov/points/%.4f,%4f", coords.lat, coords.lon))

	if err != nil {
		return nil, err
	}

	return res.Result().(*PointDiscoveryResponse), nil
}
