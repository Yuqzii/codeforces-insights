package handlers

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/recommender"
)

type RecommendationProvider interface {
	Recommend(ctx context.Context, req recommender.Request) ([]*recommender.ProbWithScore, error)
}

type recommendReq struct {
	Count        int                     `json:"count"`
	MinRating    int                     `json:"minRating"`
	MaxRating    int                     `json:"maxRating"`
	Lookback     int                     `json:"lookback"`
	AcceptedSubs []codeforces.Submission `json:"submissions"`
}

// The endpoint expects json on the format specified in the data struct.
func (h *Handler) HandleRecommend(w http.ResponseWriter, r *http.Request) {
	const (
		maxRequestSize = 1 << 20 // 1 MiB
		maxRequestBody = 1 << 23 // 8 MiB
	)

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestSize)
	defer r.Body.Close() //nolint:errcheck

	var reader io.Reader = r.Body

	if r.Header.Get("Content-Encoding") == "gzip" {
		gz, err := gzip.NewReader(r.Body)
		if err != nil {
			http.Error(w, "Invalid gzip", http.StatusBadRequest)
			return
		}
		defer gz.Close() // nolint:errcheck

		reader = http.MaxBytesReader(w, gz, maxRequestBody)
	}

	var data recommendReq
	decoder := json.NewDecoder(reader)
	if err := decoder.Decode(&data); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "Couldn't read request", http.StatusBadRequest)
		log.Printf("Error reading recommend request: %v\n", err)
		return
	}

	if err := data.validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	recs, err := h.rec.Recommend(r.Context(), recommender.Request{
		Count:               data.Count,
		MinRating:           data.MinRating,
		MaxRating:           data.MaxRating,
		Lookback:            data.Lookback,
		AcceptedSubmissions: data.AcceptedSubs,
	})
	if err != nil {
		switch {
		case errors.Is(err, recommender.ErrHashSolvedProblems):
			http.Error(w, "Failure hashing solved problems", http.StatusInternalServerError)
			log.Printf("Error hashing solved problems: %v\n", err)
		case errors.Is(err, recommender.ErrInvalidIndices):
			http.Error(w, "Invalid indices in recent solved problems", http.StatusBadRequest)
		case errors.Is(err, recommender.ErrFindUnsolvedProblems):
			http.Error(w, "Could not find unsolved problems", http.StatusInternalServerError)
			log.Printf("Error in recommend request: %v", err)
		case errors.Is(err, recommender.ErrNoUnsolvedProblems):
			http.Error(w, "Failure finding unsolved problems", http.StatusInternalServerError)
			log.Println("Recommend request failed due to inability to find unsolved problems")
		default:
			http.Error(w, "Failure recommending problems", http.StatusInternalServerError)
			log.Printf("Error recommending %d problems: %v\n", data.Count, err)
		}
		return
	}

	j, err := json.Marshal(recs)
	if err != nil {
		http.Error(w, "Failure creating response", http.StatusInternalServerError)
		log.Printf("Error marshalling recommendations: %v\n", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if _, err = w.Write(j); err != nil {
		log.Printf("Error writing recommendations: %v\n", err)
	}
}

func (r *recommendReq) validate() error {
	if r.Count > 10 || r.Count < 0 {
		return errors.New("count must be between 0 and 10")
	}

	if r.Lookback < 0 {
		return errors.New("lookback must be non-negative")
	}

	if len(r.AcceptedSubs) == 0 {
		return errors.New("submissions cannot be empty")
	}

	return nil
}
