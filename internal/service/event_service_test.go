package service

import (
	"testing"
	"time"

	"catraca/internal/domain"
)

func TestEventCreationValidation(t *testing.T) {
	svc := &EventService{}

	// R01: Data no passado deve ser rejeitada
	pastDate := time.Now().Add(-24 * time.Hour)
	_, err := svc.CreateEvent("org_1", "Show Passado", pastDate, "Bar", 10, 1000)
	if err != domain.ErrInvalidPastDate {
		t.Errorf("esperava ErrInvalidPastDate, obteve %v", err)
	}

	// Lotação < 1
	futureDate := time.Now().Add(24 * time.Hour)
	_, err = svc.CreateEvent("org_1", "Show Zero", futureDate, "Bar", 0, 1000)
	if err != domain.ErrInvalidCapacity {
		t.Errorf("esperava ErrInvalidCapacity, obteve %v", err)
	}

	// Preço <= 0
	_, err = svc.CreateEvent("org_1", "Show Grátis", futureDate, "Bar", 10, 0)
	if err != domain.ErrInvalidPrice {
		t.Errorf("esperava ErrInvalidPrice, obteve %v", err)
	}
}
