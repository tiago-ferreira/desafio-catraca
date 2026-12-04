package handler

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"catraca/internal/domain"
	"catraca/internal/service"
)

func parsePriceReaisToCents(priceStr, priceCentsStr string) (int, error) {
	priceStr = strings.TrimSpace(priceStr)
	if priceStr != "" {
		normalized := strings.ReplaceAll(priceStr, ",", ".")
		val, err := strconv.ParseFloat(normalized, 64)
		if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
			return 0, domain.ErrInvalidPrice
		}
		return int(math.Round(val * 100)), nil
	}
	if strings.TrimSpace(priceCentsStr) != "" {
		cents, err := strconv.Atoi(strings.TrimSpace(priceCentsStr))
		if err != nil {
			return 0, domain.ErrInvalidPrice
		}
		return cents, nil
	}
	return 0, domain.ErrInvalidPrice
}

func formatBRL(cents int) string {
	return strings.ReplaceAll(fmt.Sprintf("%.2f", float64(cents)/100.0), ".", ",")
}

func formatPriceInput(cents int) string {
	return fmt.Sprintf("%.2f", float64(cents)/100.0)
}

type OrganizerHandler struct {
	authService       *service.AuthService
	eventService      *service.EventService
	operationsService *service.OperationsService
}

func NewOrganizerHandler(authService *service.AuthService, eventService *service.EventService, operationsService *service.OperationsService) *OrganizerHandler {
	return &OrganizerHandler{
		authService:       authService,
		eventService:      eventService,
		operationsService: operationsService,
	}
}

func (h *OrganizerHandler) getOrganizer(r *http.Request) (*domain.User, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return nil, domain.ErrUnauthorizedAccess
	}
	user, err := h.authService.GetUserBySession(cookie.Value)
	if err != nil || user.Role != domain.RoleOrganizer {
		return nil, domain.ErrUnauthorizedAccess
	}
	return user, nil
}

func (h *OrganizerHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `
			<!DOCTYPE html>
			<html><head><title>Login do Organizador</title></head>
			<body>
				<h1>Login do Organizador</h1>
				<form method="POST" action="/organizer/login">
					<label>Email: <input type="email" name="email" required></label><br>
					<label>Senha: <input type="password" name="password" required></label><br>
					<button type="submit">Entrar</button>
				</form>
			</body></html>
		`)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	user, token, err := h.authService.Authenticate(email, password)
	if err != nil || user.Role != domain.RoleOrganizer {
		http.Error(w, "Credenciais inválidas ou acesso não autorizado", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
	})

	http.Redirect(w, r, "/organizer/events", http.StatusSeeOther)
}

func (h *OrganizerHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil {
		h.authService.Logout(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/organizer/login", http.StatusSeeOther)
}

func (h *OrganizerHandler) HandleListEvents(w http.ResponseWriter, r *http.Request) {
	user, err := h.getOrganizer(r)
	if err != nil {
		http.Redirect(w, r, "/organizer/login", http.StatusSeeOther)
		return
	}

	events, err := h.eventService.ListEventsForOrganizer(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl := `
	<!DOCTYPE html>
	<html><head><title>Meus Eventos</title></head>
	<body>
		<h1>Eventos de {{.User.Name}}</h1>
		<p><a href="/organizer/events/new">Criar Novo Evento</a> | <a href="/organizer/logout">Sair</a></p>
		<ul>
		{{range .Events}}
			<li>
				<strong>{{.Name}}</strong> - Status: {{.Status}} - Início: {{.StartsAt}}
				<a href="/organizer/events/{{.ID}}">Gerenciar</a>
			</li>
		{{else}}
			<li>Nenhum evento criado ainda.</li>
		{{end}}
		</ul>
	</body></html>
	`
	t := template.Must(template.New("list").Parse(tmpl))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t.Execute(w, map[string]interface{}{"User": user, "Events": events})
}

func (h *OrganizerHandler) HandleCreateEvent(w http.ResponseWriter, r *http.Request) {
	user, err := h.getOrganizer(r)
	if err != nil {
		http.Redirect(w, r, "/organizer/login", http.StatusSeeOther)
		return
	}

	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `
			<!DOCTYPE html>
			<html><head><title>Novo Evento</title></head>
			<body>
				<h1>Criar Evento</h1>
				<form method="POST" action="/organizer/events/new">
					<label>Nome: <input type="text" name="name" required></label><br>
					<label>Data/Hora Início (YYYY-MM-DDTHH:MM): <input type="datetime-local" name="startsAt" required></label><br>
					<label>Local: <input type="text" name="location" required></label><br>
					<label>Lotação: <input type="number" name="capacity" min="1" required></label><br>
					<label>Preço (R$): <input type="text" name="price" placeholder="100,00" required></label><br>
					<button type="submit">Salvar Rascunho</button>
				</form>
				<p><a href="/organizer/events">Voltar</a></p>
			</body></html>
		`)
		return
	}

	name := r.FormValue("name")
	location := r.FormValue("location")
	startsAtStr := r.FormValue("startsAt")
	capacity, _ := strconv.Atoi(r.FormValue("capacity"))
	priceCents, err := parsePriceReaisToCents(r.FormValue("price"), r.FormValue("priceCents"))
	if err != nil {
		http.Error(w, "Erro ao criar evento: "+err.Error(), http.StatusBadRequest)
		return
	}

	var startsAt time.Time
	if t, err := time.Parse("2006-01-02T15:04", startsAtStr); err == nil {
		startsAt = t
	} else if t, err := time.Parse(time.RFC3339, startsAtStr); err == nil {
		startsAt = t
	} else {
		http.Error(w, "Formato de data inválido", http.StatusBadRequest)
		return
	}

	event, err := h.eventService.CreateEvent(user.ID, name, startsAt, location, capacity, priceCents)
	if err != nil {
		http.Error(w, "Erro ao criar evento: "+err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/organizer/events/"+event.ID, http.StatusSeeOther)
}

func (h *OrganizerHandler) HandleManageEvent(w http.ResponseWriter, r *http.Request) {
	user, err := h.getOrganizer(r)
	if err != nil {
		http.Error(w, "Acesso proibido", http.StatusForbidden)
		return
	}

	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		http.NotFound(w, r)
		return
	}
	eventID := pathParts[2]

	event, err := h.eventService.GetEventForOrganizer(user.ID, eventID)
	if err != nil {
		http.Error(w, "Acesso negado a este evento", http.StatusForbidden)
		return
	}

	var metrics *service.DashboardMetrics
	if h.operationsService != nil {
		metrics, _ = h.operationsService.GetEventDashboard(user.ID, event.ID)
	}
	if metrics == nil {
		metrics = &service.DashboardMetrics{}
	}

	checkInMsg := r.URL.Query().Get("msg")

	tmpl := `
	<!DOCTYPE html>
	<html><head><title>Gestão: {{.Event.Name}}</title></head>
	<body>
		<h1>Gestão do Evento: {{.Event.Name}}</h1>
		<p>Status: <strong>{{.Event.Status}}</strong></p>
		<p>Data de Início: {{.Event.StartsAt}}</p>
		<p>Local: {{.Event.Location}}</p>
		<p>Lotação: {{.Event.Capacity}}</p>
		<p>Preço Vigente: R$ {{formatBRL .Event.PriceCents}}</p>

		<hr>
		<h2>Painel de Métricas (R12)</h2>
		<ul>
			<li><strong>Confirmados:</strong> {{.Dashboard.Confirmed}}</li>
			<li><strong>Pendentes:</strong> {{.Dashboard.Pending}}</li>
			<li><strong>Check-ins:</strong> {{.Dashboard.CheckIns}}</li>
			<li><strong>Vagas disponíveis:</strong> {{.Dashboard.AvailableSeats}}</li>
			<li><strong>Receita:</strong> R$ {{formatBRL .Dashboard.RevenueCents}}</li>
			<li><strong>Estornados:</strong> {{.Dashboard.Refunded}}</li>
		</ul>

		<hr>
		<h2>Check-in (R10)</h2>
		{{if eq .Event.Status "cancelled"}}
			<p style="color:red; font-weight:bold;">Evento cancelado</p>
		{{end}}
		{{if .CheckInMsg}}
			<p style="padding:10px; background:#f0f0f0; border:1px solid #ccc; font-weight:bold;">Resultado: {{.CheckInMsg}}</p>
		{{end}}
		<form method="POST" action="/organizer/events/{{.Event.ID}}/checkin">
			<label>Código do Ingresso: <input type="text" name="code" required></label>
			<button type="submit">Validar Entrada</button>
		</form>

		<hr>
		<h2>Ações do Evento</h2>
		{{if eq .Event.Status "draft"}}
		<form method="POST" action="/organizer/events/{{.Event.ID}}/publish" style="margin-bottom:10px;">
			<button type="submit">Publicar Evento</button>
		</form>
		{{end}}

		{{if eq .Event.Status "published"}}
		<form method="POST" action="/organizer/events/{{.Event.ID}}/cancel" style="margin-bottom:10px;" onsubmit="return confirm('Deseja realmente cancelar o evento? Esta ação é irreversível.');">
			<button type="submit" style="background:red; color:white;">Cancelar Evento</button>
		</form>
		{{end}}

		{{if ne .Event.Status "cancelled"}}
		<h3>Editar Evento</h3>
		<form method="POST" action="/organizer/events/{{.Event.ID}}/edit">
			<label>Nome: <input type="text" name="name" value="{{.Event.Name}}" required></label><br>
			<label>Data/Hora Início: <input type="text" name="startsAt" value="{{.Event.StartsAt.Format "2006-01-02T15:04:05Z07:00"}}" required></label><br>
			<label>Local: <input type="text" name="location" value="{{.Event.Location}}" required></label><br>
			<label>Lotação: <input type="number" name="capacity" value="{{.Event.Capacity}}" required></label><br>
			<label>Preço (R$): <input type="text" name="price" value="{{formatPriceInput .Event.PriceCents}}" required></label><br>
			<button type="submit">Atualizar</button>
		</form>
		{{else}}
		<p style="color:red;"><strong>Evento cancelado não pode ser editado nem republicado.</strong></p>
		{{end}}

		<p><a href="/organizer/events">Voltar para a lista</a></p>
	</body></html>
	`
	funcMap := template.FuncMap{
		"formatBRL":        formatBRL,
		"formatPriceInput": formatPriceInput,
	}
	t := template.Must(template.New("manage").Funcs(funcMap).Parse(tmpl))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t.Execute(w, map[string]interface{}{
		"Event":      event,
		"Dashboard":  metrics,
		"CheckInMsg": checkInMsg,
	})
}

func (h *OrganizerHandler) HandleCheckIn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user, err := h.getOrganizer(r)
	if err != nil {
		http.Error(w, "Acesso proibido", http.StatusForbidden)
		return
	}

	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 4 {
		http.NotFound(w, r)
		return
	}
	eventID := pathParts[2]
	code := strings.TrimSpace(r.FormValue("code"))

	msg, err := h.operationsService.CheckIn(user.ID, eventID, code)
	if err != nil {
		http.Error(w, "Erro no check-in: "+err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/organizer/events/%s?msg=%s", eventID, url.QueryEscape(msg)), http.StatusSeeOther)
}

func (h *OrganizerHandler) HandleCancelEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user, err := h.getOrganizer(r)
	if err != nil {
		http.Error(w, "Acesso proibido", http.StatusForbidden)
		return
	}

	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 4 {
		http.NotFound(w, r)
		return
	}
	eventID := pathParts[2]

	err = h.operationsService.CancelEvent(user.ID, eventID)
	if err != nil {
		http.Error(w, "Erro ao cancelar evento: "+err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/organizer/events/"+eventID, http.StatusSeeOther)
}

func (h *OrganizerHandler) HandlePublishEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user, err := h.getOrganizer(r)
	if err != nil {
		http.Error(w, "Acesso proibido", http.StatusForbidden)
		return
	}

	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 4 {
		http.NotFound(w, r)
		return
	}
	eventID := pathParts[2]

	_, err = h.eventService.PublishEvent(user.ID, eventID)
	if err != nil {
		http.Error(w, "Erro ao publicar: "+err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/organizer/events/"+eventID, http.StatusSeeOther)
}

func (h *OrganizerHandler) HandleEditEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user, err := h.getOrganizer(r)
	if err != nil {
		http.Error(w, "Acesso proibido", http.StatusForbidden)
		return
	}

	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 4 {
		http.NotFound(w, r)
		return
	}
	eventID := pathParts[2]

	name := r.FormValue("name")
	location := r.FormValue("location")
	startsAtStr := r.FormValue("startsAt")
	capacity, _ := strconv.Atoi(r.FormValue("capacity"))
	priceCents, err := parsePriceReaisToCents(r.FormValue("price"), r.FormValue("priceCents"))
	if err != nil {
		http.Error(w, "Erro ao editar evento: "+err.Error(), http.StatusBadRequest)
		return
	}

	var startsAt time.Time
	if t, err := time.Parse(time.RFC3339, startsAtStr); err == nil {
		startsAt = t
	} else if t, err := time.Parse("2006-01-02T15:04", startsAtStr); err == nil {
		startsAt = t
	} else {
		http.Error(w, "Formato de data inválido", http.StatusBadRequest)
		return
	}

	_, err = h.eventService.UpdateEvent(user.ID, eventID, name, startsAt, location, capacity, priceCents)
	if err != nil {
		http.Error(w, "Erro ao editar evento: "+err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/organizer/events/"+eventID, http.StatusSeeOther)
}
