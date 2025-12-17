package main

import (
	"encoding/json"
	"html/template"
	"net/http"
)

func CreateSalle(w http.ResponseWriter, r *http.Request) {
	if len(categories) == 0 {
		if err := loadCategories(); err != nil {
			http.Error(w, "Erreur chargement catégories", http.StatusInternalServerError)
			return
		}
	}

	tmpl, err := template.ParseFiles("templates/createsalle.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Categories": categories,
	}
	tmpl.Execute(w, data)
}

func JoinSalle(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/joinsalle.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

func CreateRoomHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}
	username, ok := sessionUsers[cookie.Value]
	if !ok {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}

	jeu := r.FormValue("jeu")
	maxPlayers := r.FormValue("max_players")
	category := r.FormValue("category")
	maxRounds := r.FormValue("max_rounds")

	if jeu == "" || maxPlayers == "" || maxRounds == "" {
		http.Error(w, "Champs manquants", http.StatusBadRequest)
		return
	}

	if jeu == "blindtest" && category == "" {
		http.Error(w, "Catégorie requise pour le blindtest", http.StatusBadRequest)
		return
	}

	code := CodeRandom()

	_, err = DB.Exec(`INSERT INTO rooms (code, hostname, jeu, max_rounds, category, max_players) VALUES (?, ?, ?, ?, ?, ?)`, code, username, jeu, maxRounds, category, maxPlayers)
	if err != nil {
		http.Error(w, "Erreur création room", http.StatusInternalServerError)
		return
	}

	_, err = DB.Exec(`INSERT INTO rooms_User (code_rooms, username_rooms) VALUES (?, ?)`, code, username)
	if err != nil {
		http.Error(w, "Erreur ajout joueur", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"code": code,
		"host": username,
	})
}

func Lobby(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/lobby.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func JoinRoomHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}
	username, ok := sessionUsers[cookie.Value]
	if !ok {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}
	code := r.FormValue("code")
	if code == "" {
		http.Error(w, "Code manquant", http.StatusBadRequest)
		return
	}

	var RoomVerif string
	err = DB.QueryRow(`SELECT code FROM rooms WHERE code = ?;`, code).Scan(&RoomVerif)
	if err != nil {
		http.Error(w, "Room introuvable", http.StatusNotFound)
		return
	}

	_, err = DB.Exec(`INSERT INTO rooms_User (code_rooms, username_rooms) VALUES(?, ?);`, code, username)
	if err != nil {
		http.Error(w, "Erreur ajout joueur", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/lobby?code="+code, http.StatusFound)
}
