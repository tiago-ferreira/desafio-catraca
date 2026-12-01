package service

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"catraca/internal/domain"

	"github.com/google/uuid"
)

var (
	emailRegex  = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	card16Regex = regexp.MustCompile(`^\d{16}$`)
)

type PartnerService struct {
	db             *sql.DB
	eventService   *EventService
	paymentGateway *PaymentGateway
}

func NewPartnerService(db *sql.DB, eventService *EventService, paymentGateway *PaymentGateway) *PartnerService {
	return &PartnerService{
		db:             db,
		eventService:   eventService,
		paymentGateway: paymentGateway,
	}
}

type PartnerEventResponse struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	StartsAt       string `json:"startsAt"`
	PriceCents     int    `json:"priceCents"`
	AvailableSeats int    `json:"availableSeats"`
}

func (s *PartnerService) ValidateAPIKey(key string) bool {
	if strings.TrimSpace(key) == "" || s.db == nil {
		return false
	}
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM api_keys WHERE key = $1`, key).Scan(&count)
	return err == nil && count > 0
}

func (s *PartnerService) ListEvents() ([]PartnerEventResponse, error) {
	events, err := s.eventService.ListPublishedEvents()
	if err != nil {
		return nil, err
	}

	var res []PartnerEventResponse
	for _, e := range events {
		avail, _ := s.eventService.GetAvailableSeats(e.ID)
		res = append(res, PartnerEventResponse{
			ID:             e.ID,
			Name:           e.Name,
			StartsAt:       e.StartsAt.Format("2006-01-02T15:04:05-07:00"),
			PriceCents:     e.PriceCents,
			AvailableSeats: avail,
		})
	}
	if res == nil {
		res = []PartnerEventResponse{}
	}
	return res, nil
}

type PurchaseRequest struct {
	BuyerEmail string `json:"buyerEmail"`
	CardNumber string `json:"cardNumber"`
}

type PurchaseResponse struct {
	TicketID string `json:"ticketId"`
	Code     string `json:"code"`
	Status   string `json:"status"`
}

func (s *PartnerService) Purchase(eventID string, req PurchaseRequest) (*PurchaseResponse, error) {
	// Precedência de erros:
	// 1. Corpo inválido (campo faltando, e-mail malformado ou cartão sem 16 dígitos) -> 422 invalid_request
	if req.BuyerEmail == "" || req.CardNumber == "" || !emailRegex.MatchString(req.BuyerEmail) || !card16Regex.MatchString(req.CardNumber) {
		return nil, errors.New("invalid_request")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 2. Evento inexistente, em rascunho ou cancelado -> 404 event_not_available
	var event domain.Event
	queryEvent := `SELECT id, capacity, price_cents, status FROM events WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(queryEvent, eventID).Scan(&event.ID, &event.Capacity, &event.PriceCents, &event.Status)
	if errors.Is(err, sql.ErrNoRows) || event.Status != domain.EventStatusPublished {
		return nil, domain.ErrEventNotAvailable
	}
	if err != nil {
		return nil, err
	}

	// 3. Falta de vaga -> 409 sold_out
	var occupied int
	queryOccupied := `SELECT COUNT(*) FROM tickets WHERE event_id = $1 AND status IN ('pending', 'confirmed')`
	if err := tx.QueryRow(queryOccupied, eventID).Scan(&occupied); err != nil {
		return nil, err
	}

	if occupied >= event.Capacity {
		return nil, domain.ErrSoldOut
	}

	ticketID := "tkt_" + uuid.New().String()[:8]
	code := generatePartnerTicketCode()

	insertQuery := `
		INSERT INTO tickets (id, event_id, user_id, buyer_email, price_cents, code, status, checked_in, created_at, updated_at)
		VALUES ($1, $2, NULL, $3, $4, $5, 'pending', FALSE, NOW(), NOW())
	`
	_, err = tx.Exec(insertQuery, ticketID, event.ID, req.BuyerEmail, event.PriceCents, code)
	if err != nil {
		return nil, fmt.Errorf("erro ao inserir ticket: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	if s.paymentGateway != nil {
		s.paymentGateway.ProcessAsync(ticketID, req.CardNumber)
	}

	return &PurchaseResponse{
		TicketID: ticketID,
		Code:     code,
		Status:   "pending",
	}, nil
}

type TicketDetailsResponse struct {
	TicketID  string `json:"ticketId"`
	Code      string `json:"code"`
	EventID   string `json:"eventId"`
	Status    string `json:"status"`
	CheckedIn bool   `json:"checkedIn"`
}

func (s *PartnerService) GetTicket(ticketID string) (*TicketDetailsResponse, error) {
	query := `SELECT id, code, event_id, status, checked_in FROM tickets WHERE id = $1`
	var res TicketDetailsResponse
	err := s.db.QueryRow(query, ticketID).Scan(&res.TicketID, &res.Code, &res.EventID, &res.Status, &res.CheckedIn)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTicketNotFound
	}
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func generatePartnerTicketCode() string {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = charset[int(b[i])%len(charset)]
	}
	return string(b)
}
