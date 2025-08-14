package services

import (
	"errors"
	"testing"
)

func TestCoordinates(t *testing.T) {
	_, err := NewCoordinatesFromString("35.20859806115655/-109.32120429716372")
	if !errors.Is(err, ErrUnknownCoordinateFormat) {
		t.Error(err)
	}

	_, err = NewCoordinatesFromString("91.20859806115655,-109.32120429716372")
	if !errors.Is(err, ErrInvalidCoordinates) {
		t.Error(err)
	}

	_, err = NewCoordinatesFromString("35.20859806115655,-109.32120429716372")
	if err != nil {
		t.Error(err)
	}
}
