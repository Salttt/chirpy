package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Salttt/chirpy/internal/auth"
	"github.com/Salttt/chirpy/internal/database"
)

func (cfg *apiConfig) updateUserHandler(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type responsePayload struct {
		ID          string    `json:"id"`
		Email       string    `json:"email"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
		IsChirpyRed bool      `json:"is_chirpy_red"`
	}

	userToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		fmt.Printf("Error getting bearer token: %s", err)
		respondWithError(w, 401, "Unauthorized")
		return
	}

	id, err := auth.ValidateJWT(userToken, cfg.jwtSecret)
	if err != nil {
		fmt.Printf("Error validating JWT: %s", err)
		respondWithError(w, 401, "Unauthorized")
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		fmt.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "Something went wrong")
		return
	}

	hashPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		fmt.Printf("Error hashing password: %s", err)
		respondWithError(w, 500, "Internal Server Error")
		return
	}

	user, err := cfg.dbQueries.UpdateUserPassword(r.Context(), database.UpdateUserPasswordParams{
		ID:             id,
		HashedPassword: hashPassword,
		Email:          params.Email,
	})
	if err != nil {
		fmt.Printf("Error updating user password: %s", err)
		respondWithError(w, 500, "Internal Server Error")
		return
	}

	resp := responsePayload{
		ID:          user.ID.String(),
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}

	respondWithJSON(w, 200, resp)
}
