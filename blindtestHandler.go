package main

import (
	"html/template"
	"net/http"
)

func BlindTest(w http.ResponseWriter, r *http.Request) {
	if len(categories) == 0 {
		if err := loadCategories(); err != nil {
			http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
			return
		}
	}

	tmpl, err := template.ParseFiles("templates/blindtest.html")
	if err != nil {
		http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Categories": categories,
	}
	tmpl.Execute(w, data)
}
