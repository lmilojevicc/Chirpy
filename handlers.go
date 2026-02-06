package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/lmilojevicc/chirpy/internal/auth"
	"github.com/lmilojevicc/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *sql.DB
	dbQueries      *database.Queries
	jwtSecret      string
	polkaAPIKey    string
}

func (conf *apiConfig) middlewareMetricsIncrement(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conf.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (conf *apiConfig) handleReset(w http.ResponseWriter, r *http.Request) {
	conf.dbQueries.Reset(r.Context())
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

func respondWithError(w http.ResponseWriter, status int, message string) {
	type errorResponse struct {
		Error string `json:"error"`
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse{Error: message})
}

func respondWithJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func getCleanedBody(body string) string {
	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}

	words := strings.Split(body, " ")
	for i, word := range words {
		loweredWord := strings.ToLower(word)
		if _, ok := badWords[loweredWord]; ok {
			words[i] = "****"
		}
	}
	cleaned := strings.Join(words, " ")
	return cleaned
}

type UserResponse struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}

func convertToUserResponse(user database.User) UserResponse {
	return UserResponse{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed.Bool,
	}
}

func (conf *apiConfig) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	type payload struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if r.ContentLength == 0 {
		respondWithError(w, 400, "Bad request")
		return
	}

	decoder := json.NewDecoder(r.Body)
	createUserRequest := payload{}
	if err := decoder.Decode(&createUserRequest); err != nil {
		respondWithError(w, 500, "Something went wrong")
		return
	}

	email, err := mail.ParseAddress(createUserRequest.Email)
	if err != nil {
		respondWithError(w, 400, "Invalid email format")
		return
	}

	hash, err := auth.HashPassword(createUserRequest.Password)
	if err != nil {
		respondWithError(w, 500, "Failed to create user")
		return
	}

	dbUser, err := conf.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          email.Address,
		HashedPassword: hash,
	})
	if err != nil {
		respondWithError(w, 500, "Failed to create user")
		return
	}

	userResponse := convertToUserResponse(dbUser)

	respondWithJSON(w, 201, userResponse)
}

func (conf *apiConfig) handleCreateChirp(w http.ResponseWriter, r *http.Request) {
	type payload struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}

	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if r.ContentLength == 0 {
		respondWithError(w, http.StatusBadRequest, "Bad request - empty body")
		return
	}

	decoder := json.NewDecoder(r.Body)
	chirpPayload := payload{}

	if err := decoder.Decode(&chirpPayload); err != nil {
		respondWithError(w, http.StatusBadRequest, "Bad request - invalid JSON")
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT")
		return
	}

	userID, err := auth.ValidateJWT(token, conf.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Token invalid or expired")
		log.Printf("token: %v\nerror: %v", token, err)
		return
	}

	if chirpPayload.Body == "" {
		respondWithError(w, http.StatusBadRequest, "Bad request - missing or empty 'body' field")
		return
	}

	if len(chirpPayload.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	cleaned := getCleanedBody(chirpPayload.Body)

	chirp, err := conf.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{Body: cleaned, UserID: userID})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating chirp")
		log.Printf("error creating chirp: %v", err)
		return
	}

	chirpResponse := convertToChirpResponse(chirp)

	respondWithJSON(w, http.StatusCreated, chirpResponse)
}

type ChirpResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func convertToChirpResponse(chirp database.Chirp) ChirpResponse {
	return ChirpResponse{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}
}

func (conf *apiConfig) handleGetAllChirps(w http.ResponseWriter, r *http.Request) {
	authorIDStr := r.URL.Query().Get("author_id")
	sortStr := r.URL.Query().Get("sort")

	authorUUID, err := uuid.Parse(authorIDStr)
	hasAuthor := authorIDStr != "" && err == nil

	dbQueryArgs := database.GetChirpsParams{
		HasAuthorID: hasAuthor,
		AuthorID:    authorUUID,
		SortDesc:    sortStr == "desc",
	}

	chirps, err := conf.dbQueries.GetChirps(r.Context(), dbQueryArgs)
	if err != nil {
		respondWithError(w, 500, "Couldn't get chirps")
		return
	}

	resp := make([]ChirpResponse, len(chirps))
	for i, chirp := range chirps {
		resp[i] = convertToChirpResponse(chirp)
	}

	respondWithJSON(w, http.StatusOK, resp)
}

func (conf *apiConfig) handleGetChirp(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("chirpID")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "id is not valid uuid")
		return
	}

	chirp, err := conf.dbQueries.GetChirp(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, fmt.Sprintf("chirp with id %s doesn't exist", id.String()))
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("couldn't get chirp with id: %s", id.String()))
		return
	}

	chirpResponse := convertToChirpResponse(chirp)

	respondWithJSON(w, http.StatusOK, chirpResponse)
}

func (conf *apiConfig) handleLogin(w http.ResponseWriter, r *http.Request) {
	type payload struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if r.ContentLength == 0 {
		respondWithError(w, http.StatusBadRequest, "Bad request - empty body")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var loginRequest payload
	if err := decoder.Decode(&loginRequest); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Server error")
		return
	}

	dbUser, err := conf.dbQueries.GetUserByEmail(r.Context(), loginRequest.Email)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, fmt.Sprintf("User with %s email doesn't exist", loginRequest.Email))
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Server error")
		return
	}

	match, err := auth.CheckPasswordHash(loginRequest.Password, dbUser.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Server error")
		return
	}

	if !match {
		respondWithError(w, http.StatusUnauthorized, "Wrong credentials")
		return
	}

	token, err := auth.MakeJWT(dbUser.ID, conf.jwtSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create token")
		return
	}

	refreshToken, err := auth.MakeRefreshToken()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create token")
		return
	}

	_, err = conf.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    dbUser.ID,
		ExpiresAt: time.Now().Add(24 * 60 * time.Hour),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create refresh token")
		return
	}

	userResponse := convertToUserResponse(dbUser)

	respondWithJSON(w, http.StatusOK, struct {
		UserResponse
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}{
		UserResponse: userResponse,
		Token:        token,
		RefreshToken: refreshToken,
	})
}

func (conf *apiConfig) handleRefresh(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > 0 {
		http.Error(w, "no request body allowed", http.StatusBadRequest)
		return
	}

	if r.ContentLength == -1 {
		buf := make([]byte, 1)
		n, _ := r.Body.Read(buf)
		if n > 0 {
			http.Error(w, "no request body allowed", http.StatusBadRequest)
			return
		}
	}

	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	refreshTokenData, err := conf.dbQueries.GetTokenByToken(r.Context(), refreshToken)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusUnauthorized, "Refresh token doesn't exist")
		log.Printf("refresh token doesn't exist: %v\n", err)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get refresh token")
		return
	}

	if refreshTokenData.ExpiresAt.Before(time.Now()) {
		respondWithError(w, http.StatusUnauthorized, "Expired refresh token")
		return
	}

	if refreshTokenData.RevokedAt.Valid {
		respondWithError(w, http.StatusUnauthorized, "Revoked token")
	}

	newRefreshToken, err := auth.MakeRefreshToken()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create new refresh token")
		return
	}

	tx, err := conf.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal Error")
		log.Printf("error strating transaction: %v\n", err)
		return
	}
	defer tx.Rollback()

	txQueries := conf.dbQueries.WithTx(tx)

	_, err = txQueries.RevokeToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Coludn't revoke old token")
		return
	}

	newTokenExpiry := time.Now().Add(60 * 24 * time.Hour)
	_, err = txQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     newRefreshToken,
		UserID:    refreshTokenData.UserID,
		ExpiresAt: newTokenExpiry,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create new token")
		log.Printf("error creating new token: %v\n", err)
		return
	}

	err = tx.Commit()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create new token")
		log.Printf("error commiting transaction: %v\n", err)
		return
	}

	accessToken, err := auth.MakeJWT(refreshTokenData.UserID, conf.jwtSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create access token")
	}

	respondWithJSON(w, http.StatusOK, struct {
		Token string `json:"token"`
	}{
		Token: accessToken,
	})
}

func (conf *apiConfig) handleRevoke(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > 0 {
		respondWithError(w, http.StatusBadRequest, "no body allowed")
		return
	}

	if r.ContentLength == -1 {
		buf := make([]byte, 1)
		n, _ := r.Body.Read(buf)
		if n > 0 {
			respondWithError(w, http.StatusBadRequest, "no body allowed")
			return
		}
	}

	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	dbToken, err := conf.dbQueries.GetTokenByToken(r.Context(), refreshToken)
	if err == sql.ErrNoRows {
		http.Error(w, "Invalid token", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	if dbToken.RevokedAt.Valid {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	_, err = conf.dbQueries.RevokeToken(r.Context(), dbToken.Token)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't revoke token")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (conf *apiConfig) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	type payload struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	authToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	userID, err := auth.ValidateJWT(authToken, conf.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid or expired token")
		return
	}

	decoder := json.NewDecoder(r.Body)
	var updateCredentialsRequest payload
	if err := decoder.Decode(&updateCredentialsRequest); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	hashedPassword, err := auth.HashPassword(updateCredentialsRequest.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	updatedUser, err := conf.dbQueries.UpdateUserCredentials(r.Context(), database.UpdateUserCredentialsParams{
		Email:          updateCredentialsRequest.Email,
		HashedPassword: hashedPassword,
		ID:             userID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	respondWithJSON(w, http.StatusOK, UserResponse{
		ID:          updatedUser.ID,
		Email:       updatedUser.Email,
		CreatedAt:   updatedUser.CreatedAt,
		UpdatedAt:   updatedUser.UpdatedAt,
		IsChirpyRed: updatedUser.IsChirpyRed.Bool,
	})
}

func (conf *apiConfig) handleDeleteChirp(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("chirpID")
	chirpID, err := uuid.Parse(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Not a UUID")
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	userID, err := auth.ValidateJWT(token, conf.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusForbidden, "Invalid or expired token")
		return
	}

	chirp, err := conf.dbQueries.GetChirp(r.Context(), chirpID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "chirp doesn't exist")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	if chirp.UserID != userID {
		respondWithError(w, http.StatusForbidden, "you are not allowed to delete this chirp")
		return
	}

	_, err = conf.dbQueries.DeleteChirpById(r.Context(), database.DeleteChirpByIdParams{
		ID:     chirpID,
		UserID: userID,
	})

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "chirp doesn't exist")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (conf *apiConfig) handlePolkaWebhook(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	if apiKey != conf.polkaAPIKey {
		respondWithError(w, http.StatusUnauthorized, "Invalid api key")
		return
	}

	type payload struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var req payload
	if err := decoder.Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Event != "user.upgraded" {
		w.WriteHeader(204)
		return
	}

	_, err = conf.dbQueries.UpgradeUserAccount(r.Context(), req.Data.UserID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "User not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
