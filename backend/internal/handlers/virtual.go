package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/yuqzii/codeforces-insights/internal/db"
	"github.com/yuqzii/codeforces-insights/internal/virtual"
)

type VirtualProvider interface {
	CalculatePerformances(ctx context.Context, handle string) ([]virtual.VirtualPerformance, error)
}

// Responds with the logged in user's performance in their virtual contests. The handle must come
// from the session, as users should only be able to see their own virtual contests.
func (h *Handler) HandleVirtual(w http.ResponseWriter, r *http.Request, user *db.User) {
	perfs, err := h.virtual.CalculatePerformances(r.Context(), user.Handle)
	if err != nil {
		if r.Context().Err() != nil {
			return
		}
		http.Error(w, "Failure calculating virtual performance", http.StatusInternalServerError)
		log.Printf("Error calculating virtual performance: %v\n", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(perfs); err != nil {
		log.Printf("Error writing virtual performance: %v\n", err)
	}
}
