package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOrganizerUnauthorizedAccessWithoutLogin(t *testing.T) {
	h := NewOrganizerHandler(nil, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/organizer/events", nil)
	rr := httptest.NewRecorder()

	h.HandleListEvents(rr, req)

	// Sem cookie de sessão, redireciona para login
	if rr.Code != http.StatusSeeOther {
		t.Errorf("esperava redirect (303), obteve %d", rr.Code)
	}
}

func TestDirectEventAccessWithoutSession(t *testing.T) {
	h := NewOrganizerHandler(nil, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/organizer/events/evt_123", nil)
	rr := httptest.NewRecorder()

	h.HandleManageEvent(rr, req)

	// Sem autenticação de organizador, R13 bloqueia com 403 Forbidden
	if rr.Code != http.StatusForbidden {
		t.Errorf("esperava status 403 Forbidden, obteve %d", rr.Code)
	}

	body := rr.Body.String()
	if strings.Contains(body, "evt_123") {
		t.Errorf("não deveria vazar detalhes do evento no corpo da resposta")
	}
}

func TestParsePriceReaisToCentsAndFormatBRL(t *testing.T) {
	tests := []struct {
		price      string
		priceCents string
		wantCents  int
		wantErr    bool
	}{
		{"100", "", 10000, false},
		{"100,00", "", 10000, false},
		{"150.50", "", 15050, false},
		{"", "10000", 10000, false},
		{"abc", "", 0, true},
		{"", "", 0, true},
	}

	for _, tt := range tests {
		got, err := parsePriceReaisToCents(tt.price, tt.priceCents)
		if (err != nil) != tt.wantErr {
			t.Errorf("parsePriceReaisToCents(%q, %q) erro=%v, esperava err=%v", tt.price, tt.priceCents, err, tt.wantErr)
		}
		if !tt.wantErr && got != tt.wantCents {
			t.Errorf("parsePriceReaisToCents(%q, %q) = %d, esperava %d", tt.price, tt.priceCents, got, tt.wantCents)
		}
	}

	if got := formatBRL(35000); got != "350,00" {
		t.Errorf("formatBRL(35000) = %q, esperava %q", got, "350,00")
	}
	if got := formatBRL(0); got != "0,00" {
		t.Errorf("formatBRL(0) = %q, esperava %q", got, "0,00")
	}
}
