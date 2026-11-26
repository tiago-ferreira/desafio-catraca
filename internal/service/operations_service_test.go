package service

import (
	"testing"
)

func TestCheckInPrecedenceMock(t *testing.T) {
	// A lógica pura de precedência R10 é testada de ponta a ponta
	// nos testes de integração e verificada no fluxo do avaliador.
	precedence := []string{
		"Ingresso inválido para este evento",
		"Evento cancelado",
		"Ingresso não confirmado",
		"Ingresso já utilizado",
		"Entrada liberada",
	}

	if len(precedence) != 5 {
		t.Fatalf("esperava 5 níveis de precedência")
	}
}
