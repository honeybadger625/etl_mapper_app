package main

import (
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gocarina/gocsv"
)

type EtlFlow struct {
	SourceType         string `csv:"Source Type"`
	SourceDbType       string `csv:"Source Database Type"`
	SourceDbName       string `csv:"Source Database Name"`
	SourceDbTable      string `csv:"Source Database Table"`
	SourceDbColumns    string `csv:"Source Database Columns"`
	SourceAPI          string `csv:"Source API Name"`
	SourceFilepath     string `csv:"Source Filepath"`
	IngestionType      string `csv:"Ingestion Type"`
	IngestionDbType    string `csv:"Ingestion Database Type"`
	IngestionDbName    string `csv:"Ingestion Database Name"`
	IngestionDbTable   string `csv:"Ingestion Database Table"`
	IngestionDbColumns string `csv:"Ingestion Database Columns"`
	IngestionFilepath  string `csv:"Ingestion Filepath"`
	TransformationCode string `csv:"Transformation Code"`
	TransformationType string `csv:"Transformation Types"`
	StorageType        string `csv:"Storage Type"`
	StorageDbType      string `csv:"Storage Database Type"`
	StorageDbName      string `csv:"Storage Database Name"`
	StorageDbTable     string `csv:"Storage Database Table"`
	StorageDbColumns   string `csv:"Storage Database Columns"`
	StorageAPI         string `csv:"Storage API Name"`
	StorageFilepath    string `csv:"Storage Filepath"`
	ConsumeType        string `csv:"Consume Type"`
	ConsumeName        string `csv:"Consume Name"`
}

type FlowView struct {
	SourceType     string
	SourceIcon     string
	IngestionType  string
	IngestionIcon  string
	StorageType    string
	StorageIcon    string
	ConsumeType    string
	ConsumeIcon    string
	Transformation string
}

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

	latestPath := filepath.Join(tempDir, "latest.csv")
	tempFile, err := os.Create(latestPath)
	if err != nil {
		log.Printf("Error creating temp file: %v", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer tempFile.Close()

	log.Printf("Saved uploaded file to: %s", latestPath)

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

	http.Redirect(w, r, "/mapper", http.StatusSeeOther)
}

func ReadCsv(path string) []*EtlFlow {
	csvFile, csvFileError := os.Open(path)
	if csvFileError != nil {
		log.Printf("Error opening CSV file %s: %v", path, csvFileError)
		return nil
	}
	defer csvFile.Close()

	var dataflow []*EtlFlow
	if unmarshalError := gocsv.UnmarshalFile(csvFile, &dataflow); unmarshalError != nil {
		log.Printf("Error parsing CSV file %s: %v", path, unmarshalError)
		return nil
	}

	return dataflow
}

func buildFlowViews(flows []*EtlFlow) []FlowView {
	views := make([]FlowView, 0, len(flows))

	for _, flow := range flows {
		if flow == nil {
			continue
		}

		sourceType := flow.SourceType
		ingestionType := flow.IngestionType
		storageType := flow.StorageType
		consumeType := flow.ConsumeType
		transformation := flow.TransformationCode

		views = append(views, FlowView{
			SourceType:     sourceType,
			SourceIcon:     iconFor(sourceType),
			IngestionType:  ingestionType,
			IngestionIcon:  iconFor(ingestionType),
			Transformation: transformation,
			StorageType:    storageType,
			StorageIcon:    iconFor(storageType),
			ConsumeType:    consumeType,
			ConsumeIcon:    iconFor(consumeType),
		})
	}

	return views
}

func iconFor(kind string) string {
	switch kind {
	case "Database", "DB", "database", "db":
		return "database"
	case "API", "api":
		return "api"
	case "File", "file", "CSV", "csv":
		return "file"
	default:
		return "default"
	}
}

func main() {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl.Execute(w, nil)
	})

	tmpl_mapper := template.Must(template.ParseFiles("templates/mapper.html"))
	http.HandleFunc("/mapper", func(w http.ResponseWriter, r *http.Request) {
		csvPath := filepath.Join("temp", "latest.csv")
		if _, err := os.Stat(csvPath); err != nil {
			csvPath = "Data Flow Template.csv"
		}

		flows := ReadCsv(csvPath)
		views := buildFlowViews(flows)

		data := map[string]interface{}{
			"Views": views,
		}

		tmpl_mapper.Execute(w, data)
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
