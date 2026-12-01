package handler

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"catraca/internal/domain"
	"catraca/internal/service"
)

type StorefrontHandler struct {
	authService   *service.AuthService
	eventService  *service.EventService
	ticketService *service.TicketService
}

func NewStorefrontHandler(authService *service.AuthService, eventService *service.EventService, ticketService *service.TicketService) *StorefrontHandler {
	return &StorefrontHandler{
		authService:   authService,
		eventService:  eventService,
		ticketService: ticketService,
	}
}

func (h *StorefrontHandler) getParticipant(r *http.Request) *domain.User {
	cookie, err := r.Cookie("participant_token")
	if err != nil {
		return nil
	}
	user, err := h.authService.GetUserBySession(cookie.Value)
	if err != nil || user.Role != domain.RoleParticipant {
		return nil
	}
	return user
}

func (h *StorefrontHandler) HandleVitrine(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	user := h.getParticipant(r)
	events, err := h.eventService.ListPublishedEvents()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type EventItem struct {
		Event          *domain.Event
		AvailableSeats int
		SoldOut        bool
	}

	var items []EventItem
	for _, e := range events {
		avail, _ := h.eventService.GetAvailableSeats(e.ID)
		items = append(items, EventItem{
			Event:          e,
			AvailableSeats: avail,
			SoldOut:        avail == 0,
		})
	}

	tmpl := `
	<!DOCTYPE html>
	<html><head><title>Catraca - Vitrine de Eventos</title></head>
	<body>
		<header>
			<h1>Catraca - Eventos</h1>
			{{if .User}}
				<p>Olá, {{.User.Name}}! | <a href="/my-tickets">Meus Ingressos</a> | <a href="/logout">Sair</a></p>
			{{else}}
				<p><a href="/login">Entrar</a> | <a href="/register">Cadastre-se</a> | <a href="/organizer/login">Área do Organizador</a></p>
			{{end}}
		</header>
		<hr>
		<h2>Eventos Disponíveis</h2>
		{{range .Items}}
			<div style="border:1px solid #ccc; padding:10px; margin-bottom:10px;">
				<h3>{{.Event.Name}}</h3>
				<p>Data: {{.Event.StartsAt}} | Local: {{.Event.Location}}</p>
				<p>Preço: R$ {{printf "%.2f" (div .Event.PriceCents 100.0)}}</p>
				{{if .SoldOut}}
					<p style="color:red; font-weight:bold;">Ingressos esgotados</p>
				{{else}}
					<p>Vagas disponíveis: {{.AvailableSeats}}</p>
					{{if $.User}}
						<form method="POST" action="/events/{{.Event.ID}}/buy">
							<label>Número do Cartão (16 dígitos): <input type="text" name="cardNumber" value="4000000000000001" required></label>
							<button type="submit">Comprar Ingresso</button>
						</form>
					{{else}}
						<p><a href="/login">Faça login para comprar</a></p>
					{{end}}
				{{end}}
			</div>
		{{else}}
			<p>Nenhum evento disponível no momento.</p>
		{{end}}
	</body></html>
	`
	funcMap := template.FuncMap{
		"div": func(a int, b float64) float64 { return float64(a) / b },
	}
	t := template.Must(template.New("vitrine").Funcs(funcMap).Parse(tmpl))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t.Execute(w, map[string]interface{}{
		"User":  user,
		"Items": items,
	})
}

func (h *StorefrontHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `
			<!DOCTYPE html>
			<html><head><title>Criar Conta de Participante</title></head>
			<body>
				<h1>Cadastro de Participante</h1>
				<form method="POST" action="/register">
					<label>Nome: <input type="text" name="name" required></label><br>
					<label>Email: <input type="email" name="email" required></label><br>
					<label>Senha: <input type="password" name="password" required></label><br>
					<button type="submit">Cadastrar</button>
				</form>
				<p>Já tem conta? <a href="/login">Entrar</a></p>
			</body></html>
		`)
		return
	}

	name := r.FormValue("name")
	email := r.FormValue("email")
	password := r.FormValue("password")

	_, err := h.authService.RegisterParticipant(name, email, password)
	if err != nil {
		http.Error(w, "Erro no cadastro: "+err.Error(), http.StatusBadRequest)
		return
	}

	_, token, err := h.authService.Authenticate(email, password)
	if err == nil {
		http.SetCookie(w, &http.Cookie{
			Name:     "participant_token",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
		})
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *StorefrontHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `
			<!DOCTYPE html>
			<html><head><title>Login do Participante</title></head>
			<body>
				<h1>Login do Participante</h1>
				<form method="POST" action="/login">
					<label>Email: <input type="email" name="email" required></label><br>
					<label>Senha: <input type="password" name="password" required></label><br>
					<button type="submit">Entrar</button>
				</form>
				<p>Não tem conta? <a href="/register">Cadastre-se</a></p>
			</body></html>
		`)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	user, token, err := h.authService.Authenticate(email, password)
	if err != nil || user.Role != domain.RoleParticipant {
		http.Error(w, "Credenciais inválidas", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "participant_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *StorefrontHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("participant_token")
	if err == nil {
		h.authService.Logout(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "participant_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *StorefrontHandler) HandleBuyTicket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := h.getParticipant(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		http.NotFound(w, r)
		return
	}
	eventID := parts[1]

	cardNumber := r.FormValue("cardNumber")
	_, err := h.ticketService.CreatePurchase(eventID, &user.ID, user.Email, cardNumber)
	if errors.Is(err, domain.ErrSoldOut) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusConflict)
		fmt.Fprintf(w, `<h1>Ingressos esgotados</h1><p><a href="/">Voltar à vitrine</a></p>`)
		return
	}
	if err != nil {
		http.Error(w, "Erro ao realizar compra: "+err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/my-tickets", http.StatusSeeOther)
}

func (h *StorefrontHandler) HandleMyTickets(w http.ResponseWriter, r *http.Request) {
	user := h.getParticipant(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	tickets, err := h.ticketService.ListTicketsByUser(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl := `
	<!DOCTYPE html>
	<html><head><title>Meus Ingressos</title></head>
	<body>
		<h1>Meus Ingressos - {{.User.Name}}</h1>
		<p><a href="/">Voltar à Vitrine</a> | <a href="/logout">Sair</a></p>
		<hr>
		<ul>
		{{range .Tickets}}
			<li style="margin-bottom:15px; border-bottom:1px solid #ddd; padding-bottom:5px;">
				<p>Evento: <strong>{{if .EventName}}{{.EventName}}{{else}}{{.EventID}}{{end}}</strong></p>
				<p>Status: <span style="font-weight:bold;">{{statusLabel .Status}}</span></p>
				<p>Código do Ingresso: <code>{{.Code}}</code></p>
			</li>
		{{else}}
			<li>Você ainda não possui ingressos.</li>
		{{end}}
		</ul>
	</body></html>
	`
	funcMap := template.FuncMap{
		"statusLabel": ticketStatusLabel,
	}
	t := template.Must(template.New("myTickets").Funcs(funcMap).Parse(tmpl))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t.Execute(w, map[string]interface{}{
		"User":    user,
		"Tickets": tickets,
	})
}

func ticketStatusLabel(status domain.TicketStatus) string {
	switch status {
	case domain.TicketStatusPending:
		return "pendente"
	case domain.TicketStatusConfirmed:
		return "confirmado"
	case domain.TicketStatusDeclined:
		return "recusado"
	case domain.TicketStatusCancelled:
		return "cancelado"
	case domain.TicketStatusRefunded:
		return "estornado"
	default:
		return string(status)
	}
}
