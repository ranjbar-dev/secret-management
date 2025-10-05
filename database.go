package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Database represents the SQLite database connection
type Database struct {
	conn *sql.DB
}

// NewDatabase creates a new database connection and initializes tables
func NewDatabase(dbPath string) (*Database, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	db := &Database{conn: conn}

	if err := db.initTables(); err != nil {
		return nil, fmt.Errorf("failed to initialize tables: %v", err)
	}

	return db, nil
}

// initTables creates the necessary database tables
func (db *Database) initTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			password_hash TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS secrets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			type TEXT NOT NULL,
			username TEXT,
			password TEXT,
			website TEXT,
			totp_secret TEXT,
			notes TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, query := range queries {
		if _, err := db.conn.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

// Close closes the database connection
func (db *Database) Close() error {
	return db.conn.Close()
}

// User management
func (db *Database) HasUser() (bool, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (db *Database) CreateUser(passwordHash string) error {
	_, err := db.conn.Exec("INSERT INTO users (password_hash) VALUES (?)", passwordHash)
	return err
}

func (db *Database) GetPasswordHash() (string, error) {
	var hash string
	err := db.conn.QueryRow("SELECT password_hash FROM users LIMIT 1").Scan(&hash)
	return hash, err
}

func (db *Database) UpdatePasswordHash(newHash string) error {
	_, err := db.conn.Exec("UPDATE users SET password_hash = ? WHERE id = (SELECT id FROM users LIMIT 1)", newHash)
	return err
}

// Secret management
type Secret struct {
	ID         int
	Name       string
	Type       string
	Username   string
	Password   string
	Website    string
	TOTPSecret string
	Notes      string
	CreatedAt  string
	UpdatedAt  string
}

func (db *Database) AddSecret(secret *Secret) error {
	// Check if name already exists
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM secrets WHERE name = ?", secret.Name).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check for duplicate name: %v", err)
	}
	if count > 0 {
		return fmt.Errorf("a secret with the name '%s' already exists", secret.Name)
	}

	query := `INSERT INTO secrets (name, type, username, password, website, totp_secret, notes)
			  VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err = db.conn.Exec(query, secret.Name, secret.Type, secret.Username,
		secret.Password, secret.Website, secret.TOTPSecret, secret.Notes)
	return err
}

func (db *Database) GetSecret(name string) (*Secret, error) {
	query := `SELECT id, name, type, username, password, website, totp_secret, notes, 
			  created_at, updated_at FROM secrets WHERE name = ?`

	secret := &Secret{}
	err := db.conn.QueryRow(query, name).Scan(
		&secret.ID, &secret.Name, &secret.Type, &secret.Username,
		&secret.Password, &secret.Website, &secret.TOTPSecret, &secret.Notes,
		&secret.CreatedAt, &secret.UpdatedAt,
	)

	if err == sql.ErrNoRows {

		return nil, fmt.Errorf("secret not found")
	}

	timeCreatedAt, err := time.Parse(time.RFC3339, secret.CreatedAt)
	if err != nil {

		return nil, err
	}
	timeUpdatedAt, err := time.Parse(time.RFC3339, secret.UpdatedAt)
	if err != nil {

		return nil, err
	}

	secret.CreatedAt = timeCreatedAt.Format(time.DateTime)
	secret.UpdatedAt = timeUpdatedAt.Format(time.DateTime)

	return secret, err
}

func (db *Database) ListSecrets() ([]*Secret, error) {
	query := `SELECT id, name, type, username, password, website, totp_secret, notes, 
			  created_at, updated_at FROM secrets ORDER BY name`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var secrets []*Secret
	for rows.Next() {
		secret := &Secret{}
		err := rows.Scan(
			&secret.ID, &secret.Name, &secret.Type, &secret.Username,
			&secret.Password, &secret.Website, &secret.TOTPSecret, &secret.Notes,
			&secret.CreatedAt, &secret.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		timeCreatedAt, err := time.Parse(time.RFC3339, secret.CreatedAt)
		if err != nil {

			return nil, err
		}
		timeUpdatedAt, err := time.Parse(time.RFC3339, secret.UpdatedAt)
		if err != nil {

			return nil, err
		}

		secret.CreatedAt = timeCreatedAt.Format(time.DateTime)
		secret.UpdatedAt = timeUpdatedAt.Format(time.DateTime)

		secrets = append(secrets, secret)
	}

	return secrets, nil
}

func (db *Database) UpdateSecret(secret *Secret) error {
	// Check if secret exists
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM secrets WHERE name = ?", secret.Name).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check if secret exists: %v", err)
	}
	if count == 0 {
		return fmt.Errorf("secret '%s' not found", secret.Name)
	}

	query := `UPDATE secrets SET type = ?, username = ?, password = ?, 
			  website = ?, totp_secret = ?, notes = ?, updated_at = CURRENT_TIMESTAMP
			  WHERE name = ?`

	_, err = db.conn.Exec(query, secret.Type, secret.Username, secret.Password,
		secret.Website, secret.TOTPSecret, secret.Notes, secret.Name)
	return err
}

func (db *Database) DeleteSecret(name string) error {
	result, err := db.conn.Exec("DELETE FROM secrets WHERE name = ?", name)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("secret not found")
	}

	return nil
}

// GetSecretNames returns all secret names for autocomplete
func (db *Database) GetSecretNames() ([]string, error) {
	rows, err := db.conn.Query("SELECT name FROM secrets ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}

	return names, nil
}
