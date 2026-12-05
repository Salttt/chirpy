package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Salttt/chirpy/internal/database"
	"github.com/google/uuid"

	_ "github.com/lib/pq"
)

type chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	User_ID   uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) getChirpsHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("author_id")
	sortOrder := strings.ToLower(r.URL.Query().Get("sort"))
	if sortOrder != "asc" && sortOrder != "desc" && sortOrder != "" {
		respondWithError(w, 400, "Invalid sort parameter")
		return
	}
	var dbChirps []database.Chirp
	var err error
	if query != "" {
		parsedQuery, err := uuid.Parse(query)
		if err != nil {
			respondWithError(w, 400, "Invalid author_id")
			return
		}
		dbChirps, err = cfg.dbQueries.GetChirpByUserId(r.Context(), parsedQuery)
	} else {
		dbChirps, err = cfg.dbQueries.GetChirps(r.Context())
	}
	if err != nil {
		fmt.Printf("Error getting chirps: %s", err)
		respondWithError(w, 500, "Something went wrong")
		return
	}

	chirps := []chirp{}
	for _, dbChirp := range dbChirps {
		chirps = append(chirps, chirp{
			ID:        dbChirp.ID,
			CreatedAt: dbChirp.CreatedAt,
			UpdatedAt: dbChirp.UpdatedAt,
			Body:      dbChirp.Body,
			User_ID:   dbChirp.UserID,
		})
	}

	sort.Slice(chirps, func(i, j int) bool {
		if sortOrder == "desc" {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		}
		return chirps[i].CreatedAt.Before(chirps[j].CreatedAt)
	})

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(chirps)
}
func (cfg *apiConfig) getChirpByIdHandler(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("ID")
	parsedID, err := uuid.Parse(idString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp ID")
		return
	}
	item, err := cfg.dbQueries.GetChirpById(r.Context(), parsedID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp not found")
		return
	}

	respondWithJSON(w, http.StatusOK, chirp{
		ID:        item.ID,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
		Body:      item.Body,
		User_ID:   item.UserID,
	})
}
