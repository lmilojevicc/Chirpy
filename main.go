package main

import (
	"log"
	"net/http"
)

func main() {
	const filepathRoot = "."
	conf := newApiConfig()

	const port = "8080"
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir(filepathRoot))
	mux.Handle("/app/", conf.middlewareMetricsIncrement(http.StripPrefix("/app", fs)))
	mux.HandleFunc("GET /admin/metrics", conf.handleMetrics)
	mux.HandleFunc("POST /admin/reset", conf.handleReset)
	mux.HandleFunc("GET /api/healthz", handleHealth)

	server := http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(server.ListenAndServe())
}
