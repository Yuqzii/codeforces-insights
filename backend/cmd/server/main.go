package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/yuqzii/codeforces-insights/internal/auth"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/db"
	"github.com/yuqzii/codeforces-insights/internal/handlers"
	"github.com/yuqzii/codeforces-insights/internal/performance"
	"github.com/yuqzii/codeforces-insights/internal/recommender"
	"github.com/yuqzii/codeforces-insights/internal/stats"
	"github.com/yuqzii/codeforces-insights/internal/store"
)

const (
	dbHost string = "postgres"
	dbPort uint16 = 5432

	perfJobsBuffer int = 1000
	perfWorkerCnt  int = 10
)

func main() {
	log.Println("Connecting to database...")
	dbName := os.Getenv("POSTGRES_DB")
	dbUser := os.Getenv("POSTGRES_USER")
	dbPswd := os.Getenv("POSTGRES_PASSWORD")
	db, err := db.New(context.Background(), dbHost, dbUser, dbPswd, dbName, dbPort)
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	log.Println("Connected to database")
	defer db.Close()

	log.Println("Setting up Codeforces client")
	cfClient := codeforces.NewClient(
		http.DefaultClient,
		"https://codeforces.com/api/",
		codeforces.WithIntervals(2*time.Second, 10*time.Second),
	)

	store := store.New(cfClient, db)

	log.Println("Calculating percentiles")
	cfUsers, err := cfClient.GetActiveUsers(context.Background())
	if err != nil {
		log.Fatalf("Could not get active Codeforces users: %v\n", err)
	}
	percentile := stats.NewPercentile(cfUsers)

	log.Println("Setting up performance coordinator")
	perf := performance.New(store, perfJobsBuffer, perfWorkerCnt)

	log.Println("Setting up recommender")
	rec := recommender.New(db)

	log.Println("Setting up API handler")

	h := handlers.New(perf, percentile, rec)

	log.Println("Setting up server")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /performance", h.HandlePerformance)
	mux.HandleFunc("GET /percentile/{rating}", h.HandlePercentile)
	mux.HandleFunc("POST /recommend", h.HandleRecommend)

	if authCfg, ok := auth.ConfigFromEnv(); ok {
		handlers.NewAuth(auth.New(authCfg, db), authCfg.FrontendURL).Register(mux)
	} else {
		log.Println("Login is disabled due to missing environment variables")
	}

	handler := handlers.WithCORS(mux)

	log.Println("Server listening on port 8080")
	log.Fatalln(http.ListenAndServe(":8080", handler))
}
