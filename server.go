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
func main() {
	http.HandleFunc("/", Home)
	http.ListenAndServe(":8080", nil)
}
