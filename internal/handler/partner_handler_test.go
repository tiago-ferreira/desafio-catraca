package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"catraca/internal/service"
)

func TestPartnerAPIWithoutKey(t *testing.T) {
	partnerSvc := service.NewPartnerService(nil, nil, nil)
	h := NewPartnerHandler(partnerSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/partner/events", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	// Sem cabeçalho X-Api-Key deve retornar 401 Unauthorized
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("esperava status 401 Unauthorized, obteve %d", rr.Code)
	}

	expected := `{"error":"unauthorized"}`
	if rr.Body.String() != expected {
		t.Errorf("esperava corpo %s, obteve %s", expected, rr.Body.String())
	}
}

func TestPartnerAPIWithInvalidKey(t *testing.T) {
	partnerSvc := service.NewPartnerService(nil, nil, nil)
	h := NewPartnerHandler(partnerSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/partner/events", nil)
	req.Header.Set("X-Api-Key", "invalid_random_key")
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("esperava status 401 Unauthorized, obteve %d", rr.Code)
	}
}
