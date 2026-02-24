package main

import "time"

type User struct {
	ID        int
	Username  string
	Email     string
	CreatedAt time.Time
}

type Card struct {
	ID         int
	UserID     int
	PokemonID  int
	Name       string
	Types      string
	ImageURL   string
	ObtainedAt time.Time
}

type Pokemon struct {
	ID       int
	Name     string
	Types    []string
	ImageURL string
}
