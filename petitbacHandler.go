package main

import (
	"html/template"
	"log"
	"net/http"
)

func PetitbacHandler(w http.ResponseWriter, r *http.Request) {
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

	var hostname string
	err = DB.QueryRow(`SELECT hostname FROM rooms WHERE code = ?;`, code).Scan(&hostname)
	if err != nil {
		http.Error(w, "Room introuvable", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/petitbac.html")
	if err != nil {
		log.Fatal(err)
	}

	data := map[string]interface{}{
		"Code":     code,
		"IsHost":   username == hostname,
		"Username": username,
	}
	tmpl.Execute(w, data)
}
