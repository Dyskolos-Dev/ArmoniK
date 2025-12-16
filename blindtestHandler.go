package main

import (
	"html/template"
	"net/http"
)

func BlindTest(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/blindtest.html")
	if err != nil {
		http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}
