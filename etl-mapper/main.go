package main

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
)

func uploadFile(w http.ResponseWriter, r *http.Request) {
	log.Println("Uploading File")

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		log.Printf("Error parsing multipart form: %v", err)
		http.Error(w, "Invalid upload", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		log.Printf("Error retrieving the file: %v", err)
		http.Error(w, "File not found in upload", http.StatusBadRequest)
		return
	}
	defer file.Close()

	log.Printf("Uploaded file: %s", handler.Filename)
	log.Printf("File size: %d", handler.Size)
	log.Printf("MIME Header: %v", handler.Header)

	tempDir := "temp"
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		log.Printf("Error creating temp dir: %v", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	tempFile, err := os.CreateTemp(tempDir, "upload-*.csv")
	if err != nil {
		log.Printf("Error creating temp file: %v", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer tempFile.Close()

	log.Printf("Saved uploaded file to: %s", tempFile.Name())

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Error reading file: %v", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	if _, err := tempFile.Write(fileBytes); err != nil {
		log.Printf("Error writing to temp file: %v", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "Successfully Uploaded File\n")
}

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

	http.HandleFunc("/upload", uploadFile)

	fs := http.FileServer(http.Dir("static/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
