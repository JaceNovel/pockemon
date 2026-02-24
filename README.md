# MyPokéPack (TP Go)

Application web en Go : inscription/connexion, dashboard, ouverture de packs de 3 cartes, et découverte de Pokémon via l’API externe PokeAPI.
```bash
cd /home/tilisateur/pockemon
go run .
```

Puis ouvrir : http://localhost:8080

- La base SQLite est un fichier local : `mypokepack.db` 
- Le CSS est servi en statique : `/static/style.css`.

## 2) Pages / routes

- `GET /register` : page inscription
- `POST /register` : crée un utilisateur (mot de passe hashé)
- `GET /login` : page connexion
- `POST /login` : connecte l’utilisateur
- `POST /logout` : déconnecte
- `GET /dashboard` : dashboard (protégé)
- `POST /open-pack` : ouvre un pack de 3 cartes (protégé)
- `GET /pokemon?id=25` : récupère et affiche un Pokémon depuis l’API (protégé, ne sauvegarde pas en DB)

## 3) Comment ça marche (explications simples)

### A) Authentification (inscription / connexion)

- À l’inscription, le serveur récupère `username`, `email`, `password`.
- Le mot de passe n’est **jamais** stocké en clair.
  - On le transforme en **hash bcrypt** (voir `hashPassword` dans [auth.go](auth.go)).
- On stocke l’utilisateur dans la table `users`.

À la connexion :
- On cherche l’utilisateur par `email` **ou** `username`.
- On compare le mot de passe avec le hash bcrypt (voir `checkPassword`).

### B) Sessions (rester connecté)

Après une connexion réussie :
- On crée un token de session aléatoire (ex: 64 caractères hexadécimaux).
- On stocke ce token dans la table `sessions` avec une date d’expiration.
- On envoie un cookie HTTP `session_token` au navigateur.

Ensuite, sur les pages protégées, on lit ce cookie et on vérifie qu’une session valide existe.

### C) Dashboard (collection personnelle)

Sur [templates/dashboard.html](templates/dashboard.html) :
- Affiche le total de cartes possédées.
- Affiche un bouton “Ouvrir un pack”.
- Affiche la collection **uniquement** de l’utilisateur connecté.

### D) Ouvrir un pack (3 cartes)

Quand l’utilisateur clique “Ouvrir un pack” :
- Le serveur tire 3 IDs aléatoires.
- Pour chaque ID, il appelle l’API :
  - `https://pokeapi.co/api/v2/pokemon/{id}`
- Il récupère :
  - nom
  - type(s)
  - image (sprite)
- Il enregistre chaque carte dans la table `cards`.
- Il affiche les 3 cartes obtenues (page [templates/pack.html](templates/pack.html)).

### E) Découvrir un Pokémon (API externe)

La route `GET /pokemon?id=...` :
- Appelle l’API PokeAPI
- Affiche le Pokémon
- **Ne sauvegarde pas** dans la collection (c’est juste pour “découvrir”).

## 4) Base de données (SQLite)

Le schéma est créé automatiquement au démarrage (voir [db.go](db.go)).

### Table `users`
- `id`
- `username` (unique)
- `email` (unique)
- `password_hash`
- `created_at`

### Table `sessions`
- `id`
- `user_id` (clé étrangère vers `users`)
- `token` (unique)
- `expires_at`
- `created_at`

### Table `cards`
- `id`
- `user_id` (clé étrangère vers `users`)
- `pokemon_id`
- `name`
- `types` (texte, ex: "electric" ou "fire, flying")
- `image_url`
- `obtained_at`

## 5) Fichiers importants

- [main.go](main.go) : démarre le serveur, déclare les routes
- [db.go](db.go) : connexion DB + migrations (création tables)
- [auth.go](auth.go) : hash bcrypt + sessions
- [store.go](store.go) : requêtes DB (users/cartes)
- [pokeapi.go](pokeapi.go) : appel à l’API externe
- [handlers.go](handlers.go) : logique des pages (register/login/dashboard/open-pack)
- [templates/](templates/) : pages HTML
- [static/style.css](static/style.css) : CSS (séparé du HTML)
