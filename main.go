package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"

	"github.com/lmilojevicc/chirpy/internal/database"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	const filepathRoot = "."

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Errorf("couldn't connect to db: %v", err)
		return
	}
	dbQueries := database.New(db)

	conf := apiConfig{
		dbQueries: dbQueries,
	}

	const port = "8080"
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir(filepathRoot))
	mux.Handle("/app/", conf.middlewareMetricsIncrement(http.StripPrefix("/app", fs)))
	mux.HandleFunc("GET /admin/metrics", conf.handleMetrics)
	mux.HandleFunc("POST /admin/reset", conf.handleReset)
	mux.HandleFunc("GET /api/healthz", handleHealth)
	mux.HandleFunc("POST /api/validate_chirp", handleValidateChirpy)

	server := http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(server.ListenAndServe())
}
