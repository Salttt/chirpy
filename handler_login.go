package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"time"

	"github.com/Salttt/chirpy/internal/auth"
	"github.com/Salttt/chirpy/internal/database"
	"github.com/google/uuid"
)

func (cfg *apiConfig) loginHandler(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type responsePayload struct {
		ID           uuid.UUID `json:"id"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
		Email        string    `json:"email"`
		Token        string    `json:"token"`
		RefreshToken string    `json:"refresh_token"`
		IsChirpyRed  bool      `json:"is_chirpy_red"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)

	if err != nil {
		fmt.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "Something went wrong")
		return
	}

	databaseUser, err := cfg.dbQueries.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		fmt.Printf("Error getting user by email: %s", err)
		respondWithError(w, 401, "Incorrect email or password")
		return
	}

	valid_password, err := auth.CheckPasswordHash(params.Password, databaseUser.HashedPassword)
	if err != nil {
		fmt.Printf("Error checking password: %s", err)
		respondWithError(w, 401, "Incorrect email or password")
		return
	}

	if !valid_password {
		respondWithError(w, 401, "Incorrect email or password")
		return
	}

	timeoutDuration := time.Duration(3600) * time.Second

	refreshToken, err := auth.MakeRefreshToken()
	if err != nil {
		fmt.Printf("Error creating refresh token: %s", err)
		respondWithError(w, 500, "Something went wrong")
		return
	}

	_, err = cfg.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    databaseUser.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour), // 60 days
	})
	if err != nil {
		fmt.Printf("Error creating refresh token in database: %s", err)
		respondWithError(w, 500, "Something went wrong")
		return
	}

	token, err := auth.MakeJWT(databaseUser.ID, cfg.jwtSecret, timeoutDuration)
	if err != nil {
		fmt.Printf("Error creating JWT: %s", err)
		respondWithError(w, 500, "Something went wrong")
		return
	}

	resp := responsePayload{
		ID:           databaseUser.ID,
		CreatedAt:    databaseUser.CreatedAt,
		UpdatedAt:    databaseUser.UpdatedAt,
		Email:        databaseUser.Email,
		Token:        token,
		RefreshToken: refreshToken,
		IsChirpyRed:  databaseUser.IsChirpyRed,
	}

	respondWithJSON(w, 200, resp)

}
