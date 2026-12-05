package main

import (
	"fmt"
	"net/http"

	"github.com/Salttt/chirpy/internal/auth"
)

func (cfg *apiConfig) revokeHandler(w http.ResponseWriter, r *http.Request) {

	tokenSecret, err := auth.GetBearerToken(r.Header)

	if err != nil {
		fmt.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "Something went wrong")
		return
	}

	err = cfg.dbQueries.RevokeRefreshToken(r.Context(), tokenSecret)
	if err != nil {
		fmt.Printf("Error revoking refresh token: %s", err)
		respondWithError(w, 500, "Something went wrong")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
