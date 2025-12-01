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

func CreateSalle1(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("createsalle1.html")
	if err != nil {
		return
	}
	tmpl.Execute(w, r)
}

func JoinSalle1(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("joinsalle1.html")
	if err != nil {
		return
	}
	tmpl.Execute(w, r)
}

func CreateSalle2(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("createsalle2.html")
	if err != nil {
		return
	}
	tmpl.Execute(w, r)
}

func JoinSalle2(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("joinsalle2.html")
	if err != nil {
		return
	}
	tmpl.Execute(w, r)
}

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", Home)

	http.HandleFunc("/createsalle1", CreateSalle1)

	http.HandleFunc("/joinsalle1", JoinSalle1)

	http.HandleFunc("/createsalle2", CreateSalle2)

	http.HandleFunc("/joinsalle2", JoinSalle2)

	http.ListenAndServe(":8083", nil)
}
