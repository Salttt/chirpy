package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Salttt/chirpy/internal/auth"
)

func (cfg *apiConfig) refreshHandler(w http.ResponseWriter, r *http.Request) {

	type responsePayload struct {
		Token string `json:"token"`
	}

	tokenSecret, err := auth.GetBearerToken(r.Header)

	if err != nil {
		fmt.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "Something went wrong")
		return
	}

	databaseRefreshToken, err := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), tokenSecret)
	if err != nil {
		fmt.Printf("Error getting refresh token from database: %s", err)
		respondWithError(w, 401, "Invalid refresh token")
		return
	}

	createdRefreshToken, err := auth.MakeJWT(databaseRefreshToken.ID, cfg.jwtSecret, 3600*time.Second)
	if err != nil {
		fmt.Printf("Error creating JWT: %s", err)
		respondWithError(w, 500, "Something went wrong")
		return
	}

	response := responsePayload{
		Token: createdRefreshToken,
	}

	respondWithJSON(w, 200, response)
}
