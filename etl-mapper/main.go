package main

import (
	"html/template"
	"net/http"
)

func main() {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl.Execute(w, nil)
	})

	tmpl_mapper := template.Must(template.ParseFiles("templates/mapper.html"))
	http.HandleFunc("/mapper", func(w http.ResponseWriter, r *http.Request) {
		tmpl_mapper.Execute(w, nil)
	})

	tmpl_catalog := template.Must(template.ParseFiles("templates/catalog.html"))
	http.HandleFunc("/catalog", func(w http.ResponseWriter, r *http.Request) {
		tmpl_catalog.Execute(w, nil)
	})

	fs := http.FileServer(http.Dir("static/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.ListenAndServe(":8080", nil)

}
