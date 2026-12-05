package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/Salttt/chirpy/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) redFlagChirpHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("webhook handler hit")
	type userIDs struct {
		UserID string `json:"user_id"`
	}

	type parameters struct {
		Event string  `json:"event"`
		Data  userIDs `json:"data"`
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		fmt.Printf("GetAPIKey failed: %v\n", err)
		respondWithError(w, 401, "Unauthorized")
		return
	}
	if apiKey != cfg.polkaKey {
		fmt.Printf("key mismatch: got %q, want %q\n", apiKey, cfg.polkaKey)
		respondWithError(w, 401, "Unauthorized")
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Something went wrong")
		return
	}

	if params.Event != "user.upgraded" {
		w.WriteHeader(204)
		return
	}
	parsedID, err := uuid.Parse(params.Data.UserID)
	if err != nil {
		respondWithError(w, 400, "Invalid user ID")
		return
	}

	_, err = cfg.dbQueries.UpgradeUserToChirpyRed(r.Context(), parsedID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, 404, "User not found")
		return
	} else if err != nil {
		respondWithError(w, 500, "Something went wrong")
		return
	}

	w.WriteHeader(204)
}
