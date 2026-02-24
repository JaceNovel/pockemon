package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"
)

type TemplateData struct {
	Error string

	User       *User
	TotalCards int
	Cards      []Card

	Pack []Pokemon

	LookupID int
	Pokemon  *Pokemon
}

func (app *App) render(w http.ResponseWriter, name string, data TemplateData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := app.Templates.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (app *App) handleHome(w http.ResponseWriter, r *http.Request) {
	user, _ := app.getUserFromRequest(r)
	if user != nil {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (app *App) handleRegister(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		app.render(w, "register.html", TemplateData{})
		return
	case http.MethodPost:
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		app.render(w, "register.html", TemplateData{Error: "Formulaire invalide"})
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if username == "" || email == "" || password == "" {
		app.render(w, "register.html", TemplateData{Error: "Tous les champs sont obligatoires"})
		return
	}

	hash, err := hashPassword(password)
	if err != nil {
		app.render(w, "register.html", TemplateData{Error: "Erreur lors du hash du mot de passe"})
		return
	}

	userID, err := createUser(app.DB, username, email, hash)
	if err != nil {
		msg := "Impossible de créer l'utilisateur"
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			msg = "Username ou email déjà utilisé"
		}
		app.render(w, "register.html", TemplateData{Error: msg})
		return
	}

	if err := app.createSession(w, userID); err != nil {
		app.render(w, "register.html", TemplateData{Error: "Erreur de session"})
		return
	}

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (app *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		app.render(w, "login.html", TemplateData{})
		return
	case http.MethodPost:
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		app.render(w, "login.html", TemplateData{Error: "Formulaire invalide"})
		return
	}

	identifier := strings.TrimSpace(r.FormValue("identifier"))
	password := r.FormValue("password")
	if identifier == "" || password == "" {
		app.render(w, "login.html", TemplateData{Error: "Tous les champs sont obligatoires"})
		return
	}

	u, err := findUserForLogin(app.DB, identifier)
	if err != nil {
		app.render(w, "login.html", TemplateData{Error: "Erreur serveur"})
		return
	}
	if u == nil || !checkPassword(u.PasswordHash, password) {
		app.render(w, "login.html", TemplateData{Error: "Identifiants invalides"})
		return
	}

	if err := app.createSession(w, u.ID); err != nil {
		app.render(w, "login.html", TemplateData{Error: "Erreur de session"})
		return
	}

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (app *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	app.deleteSession(r)
	app.clearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (app *App) handleDashboard(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	total, err := countCardsByUser(app.DB, user.ID)
	if err != nil {
		app.render(w, "dashboard.html", TemplateData{User: user, Error: "Erreur DB"})
		return
	}
	cards, err := listCardsByUser(app.DB, user.ID)
	if err != nil {
		app.render(w, "dashboard.html", TemplateData{User: user, Error: "Erreur DB"})
		return
	}

	app.render(w, "dashboard.html", TemplateData{User: user, TotalCards: total, Cards: cards})
}

func (app *App) handleOpenPack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	user := userFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	const maxPokemonID = 1025

	var pack []Pokemon
	for len(pack) < 3 {
		id, err := randomID(maxPokemonID)
		if err != nil {
			app.render(w, "pack.html", TemplateData{User: user, Error: "Erreur random"})
			return
		}

		p, err := app.Poke.GetPokemon(id)
		if err != nil {
			continue
		}
		if p.ImageURL == "" {
			continue
		}

		if err := insertCard(app.DB, user.ID, p); err != nil {
			app.render(w, "pack.html", TemplateData{User: user, Error: "Erreur DB"})
			return
		}

		pack = append(pack, p)
	}

	app.render(w, "pack.html", TemplateData{User: user, Pack: pack})
}

func (app *App) handlePokemonLookup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	user := userFromContext(r.Context())

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		app.render(w, "pokemon.html", TemplateData{User: user, Error: "Donne un id dans l'URL: /pokemon?id=25"})
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		app.render(w, "pokemon.html", TemplateData{User: user, Error: "ID invalide"})
		return
	}

	p, err := app.Poke.GetPokemon(id)
	if err != nil {
		app.render(w, "pokemon.html", TemplateData{User: user, Error: fmt.Sprintf("Impossible de récupérer le Pokémon %d", id)})
		return
	}

	app.render(w, "pokemon.html", TemplateData{User: user, LookupID: id, Pokemon: &p})
}

func randomID(max int) (int, error) {
	if max <= 0 {
		return 0, fmt.Errorf("max invalide")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(n.Int64()) + 1, nil
}
