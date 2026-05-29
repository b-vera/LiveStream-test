package database

import (
	"database/sql"
	"fmt"
	"livestream/models"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB

func InitDB(dbPath string) error {
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	if err = db.Ping(); err != nil {
		return err
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = db.Exec(createTableSQL)
	return err
}

func Close() {
	if db != nil {
		db.Close()
	}
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func VerifyPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func CreateUser(nombre, email, password string) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}

	query := `INSERT INTO users (nombre, email, password_hash) VALUES (?, ?, ?)`
	_, err = db.Exec(query, nombre, email, hash)
	return err
}

func GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	query := `SELECT id, nombre, email, password_hash FROM users WHERE email = ?`
	err := db.QueryRow(query, email).Scan(&user.ID, &user.Nombre, &user.Email, &user.Password)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("usuario no encontrado")
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func EmailExists(email string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM users WHERE email = ?`
	err := db.QueryRow(query, email).Scan(&count)
	return count > 0, err
}
