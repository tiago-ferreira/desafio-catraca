package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
