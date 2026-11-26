package database

import (
	"database/sql"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func Seed(db *sql.DB) error {
	log.Println("Seeding database...")

	// Hash default password
	hash, err := bcrypt.GenerateFromPassword([]byte("senha123"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	hashStr := string(hash)

	users := []struct {
		ID    string
		Name  string
		Email string
		Role  string
	}{
		{"usr_org_a", "Organizador A", "org_a@catraca.local", "organizer"},
		{"usr_org_b", "Organizador B", "org_b@catraca.local", "organizer"},
		{"usr_part_1", "Participante Seed", "user@catraca.local", "participant"},
	}

	for _, u := range users {
		query := `
			INSERT INTO users (id, name, email, password_hash, role)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (email) DO UPDATE 
			SET name = EXCLUDED.name, role = EXCLUDED.role;
		`
		if _, err := db.Exec(query, u.ID, u.Name, u.Email, hashStr, u.Role); err != nil {
			return fmt.Errorf("failed to seed user %s: %w", u.Email, err)
		}
	}

	apiKeyQuery := `
		INSERT INTO api_keys (key, owner_name)
		VALUES ($1, $2)
		ON CONFLICT (key) DO NOTHING;
	`
	if _, err := db.Exec(apiKeyQuery, "catraca_partner_secret_key", "Default Partner"); err != nil {
		return fmt.Errorf("failed to seed api key: %w", err)
	}

	log.Println("Database seeded successfully.")
	return nil
}
