package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"catraca/internal/domain"
)

func TestTicketStatusLabel(t *testing.T) {
	cases := map[domain.TicketStatus]string{
		domain.TicketStatusPending:   "pendente",
		domain.TicketStatusConfirmed: "confirmado",
		domain.TicketStatusDeclined:  "recusado",
		domain.TicketStatusCancelled: "cancelado",
		domain.TicketStatusRefunded:  "estornado",
	}
	for status, want := range cases {
		if got := ticketStatusLabel(status); got != want {
			t.Errorf("status %s: esperava %q, obteve %q", status, want, got)
		}
	}
}

func TestStorefrontVitrineWithoutSession(t *testing.T) {
	h := NewStorefrontHandler(nil, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	rr := httptest.NewRecorder()

	h.HandleLogin(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("esperava status 200 para página de login, obteve %d", rr.Code)
	}

	body := rr.Body.String()
	if !strings.Contains(body, "Login do Participante") {
		t.Errorf("esperava formulário de login de participante no corpo")
	}
}
