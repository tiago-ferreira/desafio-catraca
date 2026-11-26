package service

import (
	"database/sql"
	"log"
	"math/rand"
	"os"
	"time"

	"catraca/internal/domain"
)

type PaymentGateway struct {
	db       *sql.DB
	fastMode bool
}

func NewPaymentGateway(db *sql.DB) *PaymentGateway {
	fast := os.Getenv("GATEWAY_FAST_MODE") == "true"
	return &PaymentGateway{
		db:       db,
		fastMode: fast,
	}
}

func (g *PaymentGateway) SetFastMode(fast bool) {
	g.fastMode = fast
}

func (g *PaymentGateway) DetermineDelayAndOutcome(cardNumber string) (time.Duration, domain.TicketStatus) {
	suffix := ""
	if len(cardNumber) >= 4 {
		suffix = cardNumber[len(cardNumber)-4:]
	}

	var d time.Duration
	var outcome domain.TicketStatus

	switch suffix {
	case "0001":
		// Aprovado, com resposta entre 2 e 5 segundos
		ms := 2000 + rand.Intn(3001)
		d = time.Duration(ms) * time.Millisecond
		outcome = domain.TicketStatusConfirmed
	case "0002":
		// Recusado, com resposta entre 2 e 5 segundos
		ms := 2000 + rand.Intn(3001)
		d = time.Duration(ms) * time.Millisecond
		outcome = domain.TicketStatusDeclined
	case "0003":
		// Aprovado, com resposta entre 30 e 40 segundos
		ms := 30000 + rand.Intn(10001)
		d = time.Duration(ms) * time.Millisecond
		outcome = domain.TicketStatusConfirmed
	case "0004":
		// Recusado, com resposta entre 30 e 40 segundos
		ms := 30000 + rand.Intn(10001)
		d = time.Duration(ms) * time.Millisecond
		outcome = domain.TicketStatusDeclined
	default:
		// Qualquer outro final: recusado, com resposta entre 2 e 5 segundos
		ms := 2000 + rand.Intn(3001)
		d = time.Duration(ms) * time.Millisecond
		outcome = domain.TicketStatusDeclined
	}

	if g.fastMode {
		d = time.Duration(float64(d) * 0.01) // 100x mais rápido para testes
	}

	return d, outcome
}

func (g *PaymentGateway) ProcessAsync(ticketID, cardNumber string) {
	delay, outcome := g.DetermineDelayAndOutcome(cardNumber)

	go func() {
		time.Sleep(delay)

		// R08 e R11: Atualiza o status APENAS se o ingresso ainda estiver 'pending'.
		// Se o evento foi cancelado no intervalo, R11 já alterou o ingresso para
		// 'cancelled' ou 'refunded', logo 0 linhas serão afetadas e o status não será alterado.
		query := `
			UPDATE tickets 
			SET status = $1, updated_at = NOW() 
			WHERE id = $2 AND status = 'pending'
		`
		if g.db == nil {
			return
		}
		res, err := g.db.Exec(query, outcome, ticketID)
		if err != nil {
			log.Printf("PaymentGateway: erro ao atualizar ticket %s: %v", ticketID, err)
			return
		}
		rows, _ := res.RowsAffected()
		if rows > 0 {
			log.Printf("PaymentGateway: ticket %s atualizado para %s (delay %v)", ticketID, outcome, delay)
		} else {
			log.Printf("PaymentGateway: resposta para ticket %s descartada pois o ingresso não está mais pendente", ticketID)
		}
	}()
}
