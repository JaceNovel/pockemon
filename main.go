package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	db, err := openDB("./mypokepack.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := migrate(db); err != nil {
		log.Fatal(err)
	}

	tmpl, err := parseTemplates()
	if err != nil {
		log.Fatal(err)
	}

	app := &App{
		DB:        db,
		Templates: tmpl,
		Poke:      newPokeClient(6 * time.Second),
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	mux.HandleFunc("/", app.handleHome)
	mux.HandleFunc("/register", app.handleRegister)
	mux.HandleFunc("/login", app.handleLogin)
	mux.HandleFunc("/logout", app.handleLogout)
	mux.HandleFunc("/dashboard", app.withAuth(app.handleDashboard))
	mux.HandleFunc("/open-pack", app.withAuth(app.handleOpenPack))
	mux.HandleFunc("/pokemon", app.withAuth(app.handlePokemonLookup))

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("MyPokéPack écoute sur http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
