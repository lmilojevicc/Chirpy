package main

import (
	"encoding/json"
	"fmt"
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
	w.Header().Add("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(200)
	html := fmt.Sprintf(
		`
<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>
		`,
		conf.fileserverHits.Load(),
	)
	fmt.Fprint(w, html)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	w.Write([]byte("OK"))
}

type validateChirpyRequest struct {
	Body string `json:"body"`
}

func handleValidateChirpy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	decoder := json.NewDecoder(r.Body)
	chirpyRequest := validateChirpyRequest{}
	if err := decoder.Decode(&chirpyRequest); err != nil {
		w.WriteHeader(400)
		w.Write([]byte("Bad request"))
		return
	}
}
