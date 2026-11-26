package service

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"catraca/internal/domain"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	db       *sql.DB
	sessions map[string]string // sessionToken -> userID
	mu       sync.RWMutex
}

func NewAuthService(db *sql.DB) *AuthService {
	return &AuthService{
		db:       db,
		sessions: make(map[string]string),
	}
}

func (s *AuthService) RegisterParticipant(name, email, password string) (*domain.User, error) {
	if name == "" || email == "" || len(password) < 4 {
		return nil, errors.New("dados inválidos para cadastro")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar hash: %w", err)
	}

	user := &domain.User{
		ID:           "usr_" + uuid.New().String()[:8],
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		Role:         domain.RoleParticipant,
		CreatedAt:    time.Now(),
	}

	query := `
		INSERT INTO users (id, name, email, password_hash, role, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err = s.db.Exec(query, user.ID, user.Name, user.Email, user.PasswordHash, user.Role, user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("erro ao cadastrar usuário: %w", err)
	}

	return user, nil
}

func (s *AuthService) Authenticate(email, password string) (*domain.User, string, error) {
	query := `SELECT id, name, email, password_hash, role, created_at FROM users WHERE email = $1`
	row := s.db.QueryRow(query, email)

	var u domain.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, "", errors.New("credenciais inválidas")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, "", errors.New("credenciais inválidas")
	}

	sessionToken := uuid.New().String()
	s.mu.Lock()
	s.sessions[sessionToken] = u.ID
	s.mu.Unlock()

	return &u, sessionToken, nil
}

func (s *AuthService) GetUserBySession(token string) (*domain.User, error) {
	if token == "" {
		return nil, errors.New("não autenticado")
	}

	s.mu.RLock()
	userID, ok := s.sessions[token]
	s.mu.RUnlock()
	if !ok {
		return nil, errors.New("sessão inválida")
	}

	query := `SELECT id, name, email, password_hash, role, created_at FROM users WHERE id = $1`
	var u domain.User
	err := s.db.QueryRow(query, userID).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, errors.New("usuário não encontrado")
	}

	return &u, nil
}

func (s *AuthService) Logout(token string) {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}
