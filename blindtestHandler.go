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

	var category string
	var maxRounds int
	err := DB.QueryRow(`SELECT category, max_rounds FROM rooms WHERE code = ?;`, code).Scan(&category, &maxRounds)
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
	}
	tmpl.Execute(w, data)
}
