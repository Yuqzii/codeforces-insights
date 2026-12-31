package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/yuqzii/codeforces-insights/internal/db"
)

const maxContestsRequestSize = 1 << 16 // 65536 bytes

type ContestDetailsProvider interface {
	GetContestDetails(ctx context.Context, ids []int) ([]db.ContestDetails, error)
}

type contestsReq struct {
	IDs []int `json:"ids"`
}

// Responds with the names and problems of the requested contests, leaving out unknown ones.
func (h *Handler) HandleContests(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxContestsRequestSize)
	var data contestsReq
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	contests, err := h.contests.GetContestDetails(r.Context(), data.IDs)
	if err != nil {
		if r.Context().Err() != nil {
			return
		}
		http.Error(w, "Failure getting contests", http.StatusInternalServerError)
		log.Printf("Error getting contest details: %v\n", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(contests); err != nil {
		log.Printf("Error writing contest details: %v\n", err)
	}
}
