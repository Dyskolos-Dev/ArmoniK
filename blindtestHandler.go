package main

import (
	"html/template"
	"net/http"
)

func BlindTest(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Code de room manquant", http.StatusBadRequest)
		return
	}

	cookie, err := r.Cookie("session_id")
	username := ""
	if err == nil {
		username = sessionUsers[cookie.Value]
	}

	var category string
	var maxRounds int
	var hostname string
	err = DB.QueryRow(`SELECT category, max_rounds, hostname FROM rooms WHERE code = ?;`, code).Scan(&category, &maxRounds, &hostname)
	if err != nil {
		http.Error(w, "Room introuvable", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/blindtest.html")
	if err != nil {
		http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Category":  category,
		"MaxRounds": maxRounds,
		"Code":      code,
		"IsHost":    username == hostname,
		"Username":  username,
	}
	tmpl.Execute(w, data)
}
