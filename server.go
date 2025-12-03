package main

import (
	"html/template"
	"net/http"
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

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", Home)

	http.HandleFunc("/createsalle", CreateSalle)

	http.HandleFunc("/joinsalle", JoinSalle)

	http.ListenAndServe(":8083", nil)
}
