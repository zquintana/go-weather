package services

import "testing"

func TestPointDiscovery(t *testing.T) {
	coords, err := NewCoordinates(35.20859806115655, -109.32120429716372)
	if err != nil {
		t.Error(err)
	}

	p := NewPointDiscovery()
	_, err = p.Discover(coords)
	if err != nil {
		t.Error(err)
	}
}
