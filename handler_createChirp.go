package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Salttt/chirpy/internal/auth"
	"github.com/Salttt/chirpy/internal/database"
	"github.com/google/uuid"

	_ "github.com/lib/pq"
)

func profanityCheck(body string) string {
	blockedWords := map[string]bool{
		"kerfuffle": true,
		"fornax":    true,
		"sharbert":  true,
	}

	words := strings.Split(body, " ")

	for i, word := range words {
		if blockedWords[strings.ToLower(word)] {
			words[i] = "****"
		}
	}
	return strings.Join(words, " ")

}

func (cfg *apiConfig) createChirpHandler(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	type responsePayload struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		User_ID   uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		fmt.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "Something went wrong")
		return
	}

	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		fmt.Printf("Error getting bearer token: %s", err)
		respondWithError(w, 401, "Unauthorized")
		return
	}

	validatedUserID, err := auth.ValidateJWT(tokenString, cfg.jwtSecret)
	if err != nil {
		fmt.Printf("Error validating JWT: %s", err)
		respondWithError(w, 401, "Unauthorized")
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	chirp, err := cfg.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{Body: profanityCheck(params.Body), UserID: validatedUserID})

	if err != nil {
		fmt.Printf("Error creating chirp: %s", err)
		respondWithError(w, 500, "Something went wrong")
		return
	}

	resp := responsePayload{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		User_ID:   chirp.UserID,
	}

	respondWithJSON(w, 201, resp)

}
