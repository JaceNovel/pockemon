package main

import (
	"database/sql"
	"errors"
	"time"
)

type userWithHash struct {
	User
	PasswordHash string
}

func createUser(db *sql.DB, username, email, passwordHash string) (int, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := db.Exec(
		`INSERT INTO users(username, email, password_hash, created_at) VALUES (?, ?, ?, ?)`,
		username, email, passwordHash, now,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func findUserForLogin(db *sql.DB, identifier string) (*userWithHash, error) {
	row := db.QueryRow(
		`SELECT id, username, email, password_hash, created_at FROM users WHERE email = ? OR username = ?`,
		identifier, identifier,
	)

	var u userWithHash
	var createdAt string
	if err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if t, err := time.Parse(time.RFC3339, createdAt); err == nil {
		u.CreatedAt = t
	}
	return &u, nil
}

func countCardsByUser(db *sql.DB, userID int) (int, error) {
	row := db.QueryRow(`SELECT COUNT(*) FROM cards WHERE user_id = ?`, userID)
	var n int
	if err := row.Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func listCardsByUser(db *sql.DB, userID int) ([]Card, error) {
	rows, err := db.Query(`
		SELECT id, user_id, pokemon_id, name, types, image_url, obtained_at
		FROM cards
		WHERE user_id = ?
		ORDER BY id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []Card
	for rows.Next() {
		var c Card
		var obtainedAt string
		if err := rows.Scan(&c.ID, &c.UserID, &c.PokemonID, &c.Name, &c.Types, &c.ImageURL, &obtainedAt); err != nil {
			return nil, err
		}
		if t, err := time.Parse(time.RFC3339, obtainedAt); err == nil {
			c.ObtainedAt = t
		}
		cards = append(cards, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return cards, nil
}

func insertCard(db *sql.DB, userID int, p Pokemon) error {
	types := ""
	for i, t := range p.Types {
		if i > 0 {
			types += ", "
		}
		types += t
	}

	obtainedAt := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(
		`INSERT INTO cards(user_id, pokemon_id, name, types, image_url, obtained_at) VALUES (?, ?, ?, ?, ?, ?)`,
		userID, p.ID, p.Name, types, p.ImageURL, obtainedAt,
	)
	return err
}
