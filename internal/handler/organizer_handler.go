package handler

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"catraca/internal/domain"
	"catraca/internal/service"
)

type OrganizerHandler struct {
	authService  *service.AuthService
	eventService *service.EventService
}

func NewOrganizerHandler(authService *service.AuthService, eventService *service.EventService) *OrganizerHandler {
	return &OrganizerHandler{
		authService:  authService,
		eventService: eventService,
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
					<label>Preço em centavos (ex: 10000 para R$100,00): <input type="number" name="priceCents" min="1" required></label><br>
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
	priceCents, _ := strconv.Atoi(r.FormValue("priceCents"))

	// Parse date (support RFC3339 or HTML datetime-local)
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
		// R13: Participante ou visitante não acessam área de organizador
		http.Error(w, "Acesso proibido", http.StatusForbidden)
		return
	}

	// Extrair eventId da URL: /organizer/events/{id}
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		http.NotFound(w, r)
		return
	}
	eventID := pathParts[2]

	// R13: Organizador só vê e opera os próprios eventos
	event, err := h.eventService.GetEventForOrganizer(user.ID, eventID)
	if err != nil {
		// Não exibir nenhum dado do evento se pertencer a outro organizador!
		http.Error(w, "Acesso negado a este evento", http.StatusForbidden)
		return
	}

	avail, _ := h.eventService.GetAvailableSeats(event.ID)

	tmpl := `
	<!DOCTYPE html>
	<html><head><title>Gestão: {{.Event.Name}}</title></head>
	<body>
		<h1>Gestão do Evento: {{.Event.Name}}</h1>
		<p>Status: <strong>{{.Event.Status}}</strong></p>
		<p>Data de Início: {{.Event.StartsAt}}</p>
		<p>Local: {{.Event.Location}}</p>
		<p>Lotação: {{.Event.Capacity}} (Vagas disponíveis: {{.Available}})</p>
		<p>Preço: R$ {{printf "%.2f" (div .Event.PriceCents 100.0)}}</p>

		{{if eq .Event.Status "draft"}}
		<form method="POST" action="/organizer/events/{{.Event.ID}}/publish">
			<button type="submit">Publicar Evento</button>
		</form>
		{{end}}

		{{if ne .Event.Status "cancelled"}}
		<h3>Editar Evento</h3>
		<form method="POST" action="/organizer/events/{{.Event.ID}}/edit">
			<label>Nome: <input type="text" name="name" value="{{.Event.Name}}" required></label><br>
			<label>Data/Hora Início: <input type="text" name="startsAt" value="{{.Event.StartsAt.Format "2006-01-02T15:04:05Z07:00"}}" required></label><br>
			<label>Local: <input type="text" name="location" value="{{.Event.Location}}" required></label><br>
			<label>Lotação: <input type="number" name="capacity" value="{{.Event.Capacity}}" required></label><br>
			<label>Preço em centavos: <input type="number" name="priceCents" value="{{.Event.PriceCents}}" required></label><br>
			<button type="submit">Atualizar</button>
		</form>
		{{else}}
		<p style="color:red;"><strong>Evento cancelado não pode ser editado.</strong></p>
		{{end}}

		<p><a href="/organizer/events">Voltar para a lista</a></p>
	</body></html>
	`
	funcMap := template.FuncMap{
		"div": func(a, b float64) float64 { return a / b },
	}
	t := template.Must(template.New("manage").Funcs(funcMap).Parse(tmpl))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t.Execute(w, map[string]interface{}{
		"Event":     event,
		"Available": avail,
	})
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
	priceCents, _ := strconv.Atoi(r.FormValue("priceCents"))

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
