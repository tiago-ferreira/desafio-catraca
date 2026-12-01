package domain

import (
	"errors"
	"time"
)

type UserRole string

const (
	RoleOrganizer   UserRole = "organizer"
	RoleParticipant UserRole = "participant"
)

type User struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         UserRole  `json:"role"`
	CreatedAt    time.Time `json:"createdAt"`
}

type EventStatus string

const (
	EventStatusDraft     EventStatus = "draft"
	EventStatusPublished EventStatus = "published"
	EventStatusCancelled EventStatus = "cancelled"
)

type Event struct {
	ID          string      `json:"id"`
	OrganizerID string      `json:"organizerId"`
	Name        string      `json:"name"`
	StartsAt    time.Time   `json:"startsAt"`
	Location    string      `json:"location"`
	Capacity    int         `json:"capacity"`
	PriceCents  int         `json:"priceCents"`
	Status      EventStatus `json:"status"`
	CreatedAt   time.Time   `json:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
}

type TicketStatus string

const (
	TicketStatusPending   TicketStatus = "pending"
	TicketStatusConfirmed TicketStatus = "confirmed"
	TicketStatusDeclined  TicketStatus = "declined"
	TicketStatusCancelled TicketStatus = "cancelled"
	TicketStatusRefunded  TicketStatus = "refunded"
)

type Ticket struct {
	ID         string       `json:"id"`
	EventID    string       `json:"eventId"`
	EventName  string       `json:"eventName,omitempty"`
	UserID     *string      `json:"userId,omitempty"`
	BuyerEmail string       `json:"buyerEmail"`
	PriceCents int          `json:"priceCents"`
	Code       string       `json:"code"`
	Status     TicketStatus `json:"status"`
	CheckedIn  bool         `json:"checkedIn"`
	CreatedAt  time.Time    `json:"createdAt"`
	UpdatedAt  time.Time    `json:"updatedAt"`
}

var (
	ErrInvalidPastDate        = errors.New("a data de início precisa estar no futuro")
	ErrInvalidCapacity        = errors.New("a lotação deve ser de no mínimo 1")
	ErrInvalidPrice           = errors.New("o preço deve ser maior que zero")
	ErrCapacityBelowOccupied  = errors.New("a lotação não pode ser menor que as vagas ocupadas")
	ErrUnauthorizedAccess     = errors.New("acesso não autorizado a este evento")
	ErrEventNotAvailable      = errors.New("evento inexistente, rascunho ou cancelado")
	ErrSoldOut                = errors.New("ingressos esgotados")
	ErrTicketNotFound         = errors.New("ingresso não encontrado")
	ErrEventAlreadyCancelled  = errors.New("evento já cancelado não pode ser editado")
)
