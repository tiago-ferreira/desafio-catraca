package service

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"catraca/internal/domain"

	"github.com/google/uuid"
)

type EventService struct {
	db *sql.DB
}

func NewEventService(db *sql.DB) *EventService {
	return &EventService{db: db}
}

func (s *EventService) CreateEvent(organizerID, name string, startsAt time.Time, location string, capacity, priceCents int) (*domain.Event, error) {
	if startsAt.Before(time.Now()) {
		return nil, domain.ErrInvalidPastDate
	}
	if capacity < 1 {
		return nil, domain.ErrInvalidCapacity
	}
	if priceCents <= 0 {
		return nil, domain.ErrInvalidPrice
	}

	event := &domain.Event{
		ID:          "evt_" + uuid.New().String()[:8],
		OrganizerID: organizerID,
		Name:        name,
		StartsAt:    startsAt,
		Location:    location,
		Capacity:    capacity,
		PriceCents:  priceCents,
		Status:      domain.EventStatusDraft,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	query := `
		INSERT INTO events (id, organizer_id, name, starts_at, location, capacity, price_cents, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := s.db.Exec(query, event.ID, event.OrganizerID, event.Name, event.StartsAt, event.Location, event.Capacity, event.PriceCents, event.Status, event.CreatedAt, event.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("erro ao salvar evento: %w", err)
	}

	return event, nil
}

func (s *EventService) UpdateEvent(organizerID, eventID, name string, startsAt time.Time, location string, capacity, priceCents int) (*domain.Event, error) {
	if startsAt.Before(time.Now()) {
		return nil, domain.ErrInvalidPastDate
	}
	if capacity < 1 {
		return nil, domain.ErrInvalidCapacity
	}
	if priceCents <= 0 {
		return nil, domain.ErrInvalidPrice
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var current domain.Event
	queryCurrent := `SELECT id, organizer_id, name, starts_at, location, capacity, price_cents, status FROM events WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(queryCurrent, eventID).Scan(
		&current.ID, &current.OrganizerID, &current.Name, &current.StartsAt,
		&current.Location, &current.Capacity, &current.PriceCents, &current.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUnauthorizedAccess
	}
	if err != nil {
		return nil, err
	}

	// R13: Isolamento
	if current.OrganizerID != organizerID {
		return nil, domain.ErrUnauthorizedAccess
	}

	// R11: Evento cancelado não pode ser editado
	if current.Status == domain.EventStatusCancelled {
		return nil, domain.ErrEventAlreadyCancelled
	}

	// R03: Lotação nunca pode ficar menor que as vagas ocupadas (pendentes + confirmados)
	var occupied int
	queryOccupied := `SELECT COUNT(*) FROM tickets WHERE event_id = $1 AND status IN ('pending', 'confirmed')`
	if err := tx.QueryRow(queryOccupied, eventID).Scan(&occupied); err != nil {
		return nil, err
	}

	if capacity < occupied {
		return nil, domain.ErrCapacityBelowOccupied
	}

	now := time.Now()
	updateQuery := `
		UPDATE events 
		SET name = $1, starts_at = $2, location = $3, capacity = $4, price_cents = $5, updated_at = $6
		WHERE id = $7
	`
	_, err = tx.Exec(updateQuery, name, startsAt, location, capacity, priceCents, now, eventID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	current.Name = name
	current.StartsAt = startsAt
	current.Location = location
	current.Capacity = capacity
	current.PriceCents = priceCents
	current.UpdatedAt = now

	return &current, nil
}

func (s *EventService) PublishEvent(organizerID, eventID string) (*domain.Event, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var event domain.Event
	query := `SELECT id, organizer_id, name, starts_at, location, capacity, price_cents, status FROM events WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(query, eventID).Scan(
		&event.ID, &event.OrganizerID, &event.Name, &event.StartsAt,
		&event.Location, &event.Capacity, &event.PriceCents, &event.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUnauthorizedAccess
	}
	if err != nil {
		return nil, err
	}

	if event.OrganizerID != organizerID {
		return nil, domain.ErrUnauthorizedAccess
	}

	if event.Status == domain.EventStatusCancelled {
		return nil, domain.ErrEventAlreadyCancelled
	}

	now := time.Now()
	_, err = tx.Exec(`UPDATE events SET status = 'published', updated_at = $1 WHERE id = $2`, now, eventID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	event.Status = domain.EventStatusPublished
	event.UpdatedAt = now
	return &event, nil
}

func (s *EventService) GetEventForOrganizer(organizerID, eventID string) (*domain.Event, error) {
	query := `SELECT id, organizer_id, name, starts_at, location, capacity, price_cents, status, created_at, updated_at FROM events WHERE id = $1`
	var e domain.Event
	err := s.db.QueryRow(query, eventID).Scan(
		&e.ID, &e.OrganizerID, &e.Name, &e.StartsAt, &e.Location,
		&e.Capacity, &e.PriceCents, &e.Status, &e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) || e.OrganizerID != organizerID {
		return nil, domain.ErrUnauthorizedAccess
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *EventService) ListEventsForOrganizer(organizerID string) ([]*domain.Event, error) {
	query := `SELECT id, organizer_id, name, starts_at, location, capacity, price_cents, status, created_at, updated_at FROM events WHERE organizer_id = $1 ORDER BY created_at DESC`
	rows, err := s.db.Query(query, organizerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*domain.Event
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(&e.ID, &e.OrganizerID, &e.Name, &e.StartsAt, &e.Location, &e.Capacity, &e.PriceCents, &e.Status, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, nil
}

func (s *EventService) ListPublishedEvents() ([]*domain.Event, error) {
	query := `SELECT id, organizer_id, name, starts_at, location, capacity, price_cents, status, created_at, updated_at FROM events WHERE status = 'published' ORDER BY starts_at ASC`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*domain.Event
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(&e.ID, &e.OrganizerID, &e.Name, &e.StartsAt, &e.Location, &e.Capacity, &e.PriceCents, &e.Status, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, nil
}

func (s *EventService) GetAvailableSeats(eventID string) (int, error) {
	var capacity int
	var status domain.EventStatus
	err := s.db.QueryRow(`SELECT capacity, status FROM events WHERE id = $1`, eventID).Scan(&capacity, &status)
	if err != nil {
		return 0, err
	}

	// R05: Em evento cancelado, são zero
	if status == domain.EventStatusCancelled {
		return 0, nil
	}

	var occupied int
	err = s.db.QueryRow(`SELECT COUNT(*) FROM tickets WHERE event_id = $1 AND status IN ('pending', 'confirmed')`, eventID).Scan(&occupied)
	if err != nil {
		return 0, err
	}

	avail := capacity - occupied
	if avail < 0 {
		return 0, nil
	}
	return avail, nil
}
