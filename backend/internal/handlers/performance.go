package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/performance"
	"github.com/yuqzii/codeforces-insights/internal/stats"
)

const maxPerfRequestSize = 1 << 16 // 65536 bytes

type PerformanceProvider interface {
	Calculate(ctx context.Context, handle string, ratings []codeforces.RatingChange) (
		[]performance.Result, error)
}

type perfReq struct {
	Handle  string                    `json:"handle"`
	Ratings []codeforces.RatingChange `json:"ratingHistory"`
}

func (h *Handler) HandlePerformance(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPerfRequestSize)
	defer r.Body.Close() //nolint:errcheck
	body, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Error reading performance request: %v\n", err)
		return
	}

	var data perfReq
	if err = json.Unmarshal(body, &data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err = data.validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	perf, err := h.perf.Calculate(r.Context(), data.Handle, data.Ratings)
	if err != nil {
		if r.Context().Err() != nil && errors.Is(err, r.Context().Err()) {
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Error getting performance: %v\n", err)
		return
	}

	j, err := json.Marshal(perf)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Error marshalling performance: %v\n", err)
		return
	}

	if _, err = w.Write(j); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Error writing performance: %v\n", err)
		return
	}
}

func (r *perfReq) validate() error {
	for _, rating := range r.Ratings {
		if rating.OldRating < stats.MinPerformanceRating ||
			rating.OldRating > stats.MaxPerformanceRating {

			return errors.New("oldRating is out of range")
		}
	}

	return nil
}
