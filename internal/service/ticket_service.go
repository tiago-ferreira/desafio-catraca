package service

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"time"

	"catraca/internal/domain"

	"github.com/google/uuid"
)

var cardNumberRegex = regexp.MustCompile(`^\d{16}$`)

type TicketService struct {
	db             *sql.DB
	paymentGateway *PaymentGateway
}

func NewTicketService(db *sql.DB, paymentGateway *PaymentGateway) *TicketService {
	return &TicketService{
		db:             db,
		paymentGateway: paymentGateway,
	}
}

func GenerateTicketCode() string {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = charset[int(b[i])%len(charset)]
	}
	return string(b)
}

func (s *TicketService) CreatePurchase(eventID string, userID *string, buyerEmail, cardNumber string) (*domain.Ticket, error) {
	if !cardNumberRegex.MatchString(cardNumber) {
		return nil, errors.New("invalid_request")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 1. Lock transacional na linha do evento (R07)
	var event domain.Event
	queryEvent := `SELECT id, capacity, price_cents, status FROM events WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(queryEvent, eventID).Scan(&event.ID, &event.Capacity, &event.PriceCents, &event.Status)
	if errors.Is(err, sql.ErrNoRows) || event.Status != domain.EventStatusPublished {
		return nil, domain.ErrEventNotAvailable
	}
	if err != nil {
		return nil, err
	}

	// 2. Contagem de vagas ocupadas (pendentes + confirmadas)
	var occupied int
	queryOccupied := `SELECT COUNT(*) FROM tickets WHERE event_id = $1 AND status IN ('pending', 'confirmed')`
	if err := tx.QueryRow(queryOccupied, eventID).Scan(&occupied); err != nil {
		return nil, err
	}

	if occupied >= event.Capacity {
		return nil, domain.ErrSoldOut
	}

	// 3. Criação atômica do ingresso pendente (R06)
	ticket := &domain.Ticket{
		ID:         "tkt_" + uuid.New().String()[:8],
		EventID:    eventID,
		UserID:     userID,
		BuyerEmail: buyerEmail,
		PriceCents: event.PriceCents, // R03, R12: Congela preço vigente
		Code:       GenerateTicketCode(),
		Status:     domain.TicketStatusPending,
		CheckedIn:  false,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	insertQuery := `
		INSERT INTO tickets (id, event_id, user_id, buyer_email, price_cents, code, status, checked_in, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err = tx.Exec(insertQuery, ticket.ID, ticket.EventID, ticket.UserID, ticket.BuyerEmail, ticket.PriceCents, ticket.Code, ticket.Status, ticket.CheckedIn, ticket.CreatedAt, ticket.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("erro ao inserir ticket: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	if s.paymentGateway != nil {
		s.paymentGateway.ProcessAsync(ticket.ID, cardNumber)
	}

	return ticket, nil
}

func (s *TicketService) ListTicketsByUser(userID string) ([]*domain.Ticket, error) {
	query := `
		SELECT t.id, t.event_id, e.name, t.user_id, t.buyer_email, t.price_cents, t.code, t.status, t.checked_in, t.created_at, t.updated_at
		FROM tickets t
		JOIN events e ON e.id = t.event_id
		WHERE t.user_id = $1
		ORDER BY t.created_at DESC
	`
	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []*domain.Ticket
	for rows.Next() {
		var t domain.Ticket
		if err := rows.Scan(&t.ID, &t.EventID, &t.EventName, &t.UserID, &t.BuyerEmail, &t.PriceCents, &t.Code, &t.Status, &t.CheckedIn, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tickets = append(tickets, &t)
	}
	return tickets, nil
}

func (s *TicketService) GetTicketByID(ticketID string) (*domain.Ticket, error) {
	query := `
		SELECT id, event_id, user_id, buyer_email, price_cents, code, status, checked_in, created_at, updated_at
		FROM tickets
		WHERE id = $1
	`
	var t domain.Ticket
	err := s.db.QueryRow(query, ticketID).Scan(&t.ID, &t.EventID, &t.UserID, &t.BuyerEmail, &t.PriceCents, &t.Code, &t.Status, &t.CheckedIn, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTicketNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}
