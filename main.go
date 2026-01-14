package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func newApiConfig() apiConfig {
	return apiConfig{}
}

func (conf *apiConfig) middlewareMetricsIncrement(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conf.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (conf *apiConfig) handleReset(w http.ResponseWriter, r *http.Request) {
	conf.fileserverHits.Store(0)
	w.WriteHeader(200)
}

func (conf *apiConfig) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	fmt.Fprintf(w, "Hits: %d", int(conf.fileserverHits.Load()))
}

func main() {
	const filepathRoot = "."
	conf := newApiConfig()

	const port = "8080"
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir(filepathRoot))
	mux.Handle("/app/", conf.middlewareMetricsIncrement(http.StripPrefix("/app", fs)))
	mux.HandleFunc("GET /api/metrics", conf.handleMetrics)
	mux.HandleFunc("POST /api/reset", conf.handleReset)
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	server := http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(server.ListenAndServe())
}
