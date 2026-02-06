package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/lmilojevicc/chirpy/internal/database"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("error loading .env file")
		return
	}

	dbURL := os.Getenv("POSTGRES_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	polkaSecret := os.Getenv("POLKA_KEY")

	const filepathRoot = "."

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("couldn't connect to db: %v", err)
		return
	}

	err = db.Ping()
	if err != nil {
		log.Fatalf("error connecting to database: %v", err)
	}

	dbQueries := database.New(db)

	conf := apiConfig{
		db:          db,
		dbQueries:   dbQueries,
		jwtSecret:   jwtSecret,
		polkaAPIKey: polkaSecret,
	}

	port := os.Getenv("PORT")
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir(filepathRoot))
	mux.Handle("/app/", conf.middlewareMetricsIncrement(http.StripPrefix("/app", fs)))
	mux.HandleFunc("GET /admin/metrics", conf.handleMetrics)
	mux.HandleFunc("POST /admin/reset", conf.handleReset)
	mux.HandleFunc("GET /api/healthz", handleHealth)
	mux.HandleFunc("POST /api/users", conf.handleCreateUser)
	mux.HandleFunc("PUT /api/users", conf.handleUpdateUser)
	mux.HandleFunc("POST /api/login", conf.handleLogin)
	mux.HandleFunc("POST /api/refresh", conf.handleRefresh)
	mux.HandleFunc("POST /api/revoke", conf.handleRevoke)
	mux.HandleFunc("POST /api/chirps", conf.handleCreateChirp)
	mux.HandleFunc("POST /api/polka/webhooks", conf.handlePolkaWebhook)
	mux.HandleFunc("GET /api/chirps", conf.handleGetAllChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", conf.handleGetChirp)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", conf.handleDeleteChirp)

	server := http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(server.ListenAndServe())
}
