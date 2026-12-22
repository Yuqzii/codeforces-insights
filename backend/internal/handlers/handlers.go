package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
)

type ContestResultsProvider interface {
	GetContestResults(ctx context.Context, id int) (
		[]codeforces.Contestant, *codeforces.Contest, error)
	GetContestResultsFromHandle(ctx context.Context, handle string) (
		[]codeforces.Contestant, error)
}

type PercentileProvider interface {
	GetPercentile(rating int) float64
}

type Handler struct {
	crp        ContestResultsProvider
	perf       perfManager
	percentile PercentileProvider
	rec        RecommendationProvider
}

func New(crp ContestResultsProvider, percentile PercentileProvider, rec RecommendationProvider,
	perfJobsBuffer int, perfWorkers int) *Handler {
	h := &Handler{
		crp: crp,
		perf: perfManager{
			jobs: make(chan perfJob, perfJobsBuffer),
			crp:  crp,
		},
		percentile: percentile,
		rec:        rec,
	}

	for range perfWorkers {
		go h.perf.worker()
	}

	return h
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
