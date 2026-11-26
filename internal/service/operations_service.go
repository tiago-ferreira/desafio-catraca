package service

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"catraca/internal/domain"
)

type OperationsService struct {
	db           *sql.DB
	eventService *EventService
}

func NewOperationsService(db *sql.DB, eventService *EventService) *OperationsService {
	return &OperationsService{
		db:           db,
		eventService: eventService,
	}
}

type DashboardMetrics struct {
	EventID        string `json:"eventId"`
	Confirmed      int    `json:"confirmed"`
	Pending        int    `json:"pending"`
	CheckIns       int    `json:"checkIns"`
	AvailableSeats int    `json:"availableSeats"`
	RevenueCents   int    `json:"revenueCents"`
	Refunded       int    `json:"refunded"`
}

// R10: Validação sequencial rigorosa de check-in
func (s *OperationsService) CheckIn(organizerID, eventID, code string) (string, error) {
	// 1. Verificar isolamento do organizador
	event, err := s.eventService.GetEventForOrganizer(organizerID, eventID)
	if err != nil {
		return "", domain.ErrUnauthorizedAccess
	}

	// Buscar ingresso pelo código
	var ticket domain.Ticket
	queryTicket := `
		SELECT id, event_id, price_cents, code, status, checked_in 
		FROM tickets 
		WHERE code = $1
	`
	err = s.db.QueryRow(queryTicket, code).Scan(
		&ticket.ID, &ticket.EventID, &ticket.PriceCents,
		&ticket.Code, &ticket.Status, &ticket.CheckedIn,
	)

	// Regra 1: O código não existe ou é de outro evento
	if errors.Is(err, sql.ErrNoRows) || ticket.EventID != event.ID {
		return "Ingresso inválido para este evento", nil
	}
	if err != nil {
		return "", err
	}

	// Regra 2: O evento está cancelado
	if event.Status == domain.EventStatusCancelled {
		return "Evento cancelado", nil
	}

	// Regra 3: O ingresso não está confirmado
	if ticket.Status != domain.TicketStatusConfirmed {
		return "Ingresso não confirmado", nil
	}

	// Regra 4: O ingresso já passou pelo check-in
	if ticket.CheckedIn {
		return "Ingresso já utilizado", nil
	}

	// Regra 5: Nenhuma das anteriores: Entrada liberada
	_, err = s.db.Exec(`UPDATE tickets SET checked_in = TRUE, updated_at = NOW() WHERE id = $1`, ticket.ID)
	if err != nil {
		return "", fmt.Errorf("erro ao registrar check-in: %w", err)
	}

	return "Entrada liberada", nil
}

// R11: Cancelamento irreversível de evento
func (s *OperationsService) CancelEvent(organizerID, eventID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Trava o evento e verifica permissão
	var event domain.Event
	queryEvent := `SELECT id, organizer_id, status FROM events WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(queryEvent, eventID).Scan(&event.ID, &event.OrganizerID, &event.Status)
	if errors.Is(err, sql.ErrNoRows) || event.OrganizerID != organizerID {
		return domain.ErrUnauthorizedAccess
	}
	if err != nil {
		return err
	}

	if event.Status == domain.EventStatusCancelled {
		return domain.ErrEventAlreadyCancelled
	}

	now := time.Now()

	// 2. Evento passa a cancelado
	_, err = tx.Exec(`UPDATE events SET status = 'cancelled', updated_at = $1 WHERE id = $2`, now, eventID)
	if err != nil {
		return err
	}

	// 3. Confirmados viram estornados ('refunded')
	_, err = tx.Exec(`
		UPDATE tickets 
		SET status = 'refunded', updated_at = $1 
		WHERE event_id = $2 AND status = 'confirmed'
	`, now, eventID)
	if err != nil {
		return err
	}

	// 4. Pendentes viram cancelados ('cancelled')
	_, err = tx.Exec(`
		UPDATE tickets 
		SET status = 'cancelled', updated_at = $1 
		WHERE event_id = $2 AND status = 'pending'
	`, now, eventID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// R12: Painel de gestão do evento
func (s *OperationsService) GetEventDashboard(organizerID, eventID string) (*DashboardMetrics, error) {
	event, err := s.eventService.GetEventForOrganizer(organizerID, eventID)
	if err != nil {
		return nil, domain.ErrUnauthorizedAccess
	}

	var confirmed, pending, checkIns, refunded, revenue int

	// Confirmados: inclusive os que já passaram pelo check-in
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM tickets WHERE event_id = $1 AND status = 'confirmed'`, event.ID).Scan(&confirmed)

	// Pendentes
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM tickets WHERE event_id = $1 AND status = 'pending'`, event.ID).Scan(&pending)

	// Check-ins: confirmados que já passaram pelo check-in
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM tickets WHERE event_id = $1 AND status = 'confirmed' AND checked_in = TRUE`, event.ID).Scan(&checkIns)

	// Estornados
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM tickets WHERE event_id = $1 AND status = 'refunded'`, event.ID).Scan(&refunded)

	// Receita: soma do valor pago pelos ingressos confirmados
	var sumRev sql.NullInt64
	_ = s.db.QueryRow(`SELECT SUM(price_cents) FROM tickets WHERE event_id = $1 AND status = 'confirmed'`, event.ID).Scan(&sumRev)
	if sumRev.Valid {
		revenue = int(sumRev.Int64)
	}

	// Vagas disponíveis conforme R05 (0 se cancelado)
	avail := 0
	if event.Status != domain.EventStatusCancelled {
		avail = event.Capacity - (pending + confirmed)
		if avail < 0 {
			avail = 0
		}
	}

	return &DashboardMetrics{
		EventID:        event.ID,
		Confirmed:      confirmed,
		Pending:        pending,
		CheckIns:       checkIns,
		AvailableSeats: avail,
		RevenueCents:   revenue,
		Refunded:       refunded,
	}, nil
}
