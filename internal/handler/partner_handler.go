package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"catraca/internal/domain"
	"catraca/internal/service"
)

type PartnerHandler struct {
	partnerService *service.PartnerService
}

func NewPartnerHandler(partnerService *service.PartnerService) *PartnerHandler {
	return &PartnerHandler{partnerService: partnerService}
}

func (h *PartnerHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Verificar cabeçalho X-Api-Key em todas as rotas de parceiro
	apiKey := r.Header.Get("X-Api-Key")
	if !h.partnerService.ValidateAPIKey(apiKey) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized"}`))
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/partner")
	parts := strings.Split(strings.Trim(path, "/"), "/")

	if len(parts) == 1 && parts[0] == "events" && r.Method == http.MethodGet {
		h.handleListEvents(w, r)
		return
	}

	if len(parts) == 3 && parts[0] == "events" && parts[2] == "purchases" && r.Method == http.MethodPost {
		h.handlePurchase(w, r, parts[1])
		return
	}

	if len(parts) == 2 && parts[0] == "tickets" && r.Method == http.MethodGet {
		h.handleGetTicket(w, r, parts[1])
		return
	}

	http.NotFound(w, r)
}

func (h *PartnerHandler) handleListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.partnerService.ListEvents()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal_error"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(events)
}

func (h *PartnerHandler) handlePurchase(w http.ResponseWriter, r *http.Request, eventID string) {
	var req service.PurchaseRequest
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"invalid_request"}`))
		return
	}

	resp, err := h.partnerService.Purchase(eventID, req)
	if err != nil {
		if err.Error() == "invalid_request" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`{"error":"invalid_request"}`))
			return
		}
		if errors.Is(err, domain.ErrEventNotAvailable) {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"event_not_available"}`))
			return
		}
		if errors.Is(err, domain.ErrSoldOut) {
			w.WriteHeader(http.StatusConflict)
			w.Write([]byte(`{"error":"sold_out"}`))
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal_error"}`))
		return
	}

	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *PartnerHandler) handleGetTicket(w http.ResponseWriter, r *http.Request, ticketID string) {
	w.Header().Set("Content-Type", "application/json")
	ticket, err := h.partnerService.GetTicket(ticketID)
	if errors.Is(err, domain.ErrTicketNotFound) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"ticket_not_found"}`))
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal_error"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(ticket)
}
