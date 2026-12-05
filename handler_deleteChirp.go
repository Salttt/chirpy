package main

import (
	"fmt"
	"net/http"

	"github.com/Salttt/chirpy/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) deleteChirpByIdHandler(w http.ResponseWriter, r *http.Request) {

	idString := r.PathValue("ID")
	parsedID, err := uuid.Parse(idString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp ID")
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

	item, err := cfg.dbQueries.GetChirpById(r.Context(), parsedID)
	if err != nil {
		respondWithError(w, 404, "Chirp not found")
		return
	}
	if item.UserID != validatedUserID {
		respondWithError(w, 403, "Forbidden: You can only delete your own chirps")
		return
	}

	err = cfg.dbQueries.DeleteChirpById(r.Context(), parsedID)
	if err != nil {
		fmt.Printf("Error deleting chirp: %s", err)
		respondWithError(w, 403, "Chirp not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)

}
