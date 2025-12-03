package main

import (
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"time"
)

func Home(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		return
	}
	tmpl.Execute(w, r)
}

func CreateSalle(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("createsalle.html")
	if err != nil {
		return
	}
	tmpl.Execute(w, r)
}

func JoinSalle(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("joinsalle.html")
	if err != nil {
		return
	}
	tmpl.Execute(w, r)
}

func BlindTest(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("blindtest.html")
	if err != nil {
		http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", Home)
	http.HandleFunc("/createsalle", CreateSalle)
	http.HandleFunc("/joinsalle", JoinSalle)
	http.HandleFunc("/blindtest", BlindTest)

	// API pour le blind test
	http.HandleFunc("/api/blindtest/categories", GetCategoriesHandler)
	http.HandleFunc("/api/blindtest/tracks", GetBlindTestTracksHandler)

	log.Println("🎵 Serveur démarré sur http://localhost:8083")
	log.Fatal(http.ListenAndServe(":8083", nil))
}
