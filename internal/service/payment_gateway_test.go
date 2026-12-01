package service

import (
	"testing"
	"time"

	"catraca/internal/domain"
)

func TestPaymentGatewayDelaysAndOutcomes(t *testing.T) {
	gw := &PaymentGateway{}

	tests := []struct {
		card            string
		expectedOutcome domain.TicketStatus
		minDuration     time.Duration
		maxDuration     time.Duration
	}{
		{"4000000000000001", domain.TicketStatusConfirmed, 2 * time.Second, 5 * time.Second},
		{"4000000000000002", domain.TicketStatusDeclined, 2 * time.Second, 5 * time.Second},
		{"4000000000000003", domain.TicketStatusConfirmed, 30 * time.Second, 40 * time.Second},
		{"4000000000000004", domain.TicketStatusDeclined, 30 * time.Second, 40 * time.Second},
		{"4000000000009999", domain.TicketStatusDeclined, 2 * time.Second, 5 * time.Second},
	}

	for _, tt := range tests {
		delay, outcome := gw.DetermineDelayAndOutcome(tt.card)
		if outcome != tt.expectedOutcome {
			t.Errorf("cartão %s: esperava desfecho %s, obteve %s", tt.card, tt.expectedOutcome, outcome)
		}
		if delay < tt.minDuration || delay > tt.maxDuration {
			t.Errorf("cartão %s: atraso %v fora do intervalo esperado [%v, %v]", tt.card, delay, tt.minDuration, tt.maxDuration)
		}
	}
}
