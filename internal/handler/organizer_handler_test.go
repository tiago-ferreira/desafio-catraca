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
