package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

// ── Main ────────────────────────────────────
func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))

	http.HandleFunc("/{$}", home)
	http.HandleFunc("/blog", blog)
	http.HandleFunc("/projects", projects)
	http.HandleFunc("/", notFound)

	fmt.Println("Server is running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}

// ── Global Scope ────────────────────────────────────
func home(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "home.html")
}

func blog(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "blog.html")
}

func projects(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "projects.html")
}

func notFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	renderTemplate(w, "404.html")
}

func renderTemplate(w http.ResponseWriter, tmpl string) {
	t, err := template.ParseFiles("templates/" + tmpl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	t.Execute(w, nil)
}
