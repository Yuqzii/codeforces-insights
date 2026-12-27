package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

type PercentileProvider interface {
	GetPercentile(rating int) float64
}

type Handler struct {
	perf       PerformanceProvider
	percentile PercentileProvider
	rec        RecommendationProvider
	virtual    VirtualProvider
	contests   ContestDetailsProvider
}

func New(
	perf PerformanceProvider,
	percentile PercentileProvider,
	rec RecommendationProvider,
	virtual VirtualProvider,
	contests ContestDetailsProvider,
) *Handler {
	return &Handler{
		perf:       perf,
		percentile: percentile,
		rec:        rec,
		virtual:    virtual,
		contests:   contests,
	}
}

func (h *Handler) HandlePercentile(w http.ResponseWriter, r *http.Request) {
	rating, err := strconv.Atoi(r.PathValue("rating"))
	if err != nil {
		http.Error(w, "rating must be a number", http.StatusBadRequest)
		return
	}

	percentile := h.percentile.GetPercentile(rating)

	j, err := json.Marshal(percentile)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Error marshalling percentile json: %v", err)
		return
	}

	if _, err = w.Write(j); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Error writing percentile: %v", err)
		return
	}
}
