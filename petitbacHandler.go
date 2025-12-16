package main

import (
	"html/template"
	"log"
	"net/http"
)

func PetitbacHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/petitbac.html")
	if err != nil {
		log.Fatal(err)
	}
	tmpl.Execute(w, nil)
}
