package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/yuqzii/codeforces-insights/internal/auth"
	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/db"
	"github.com/yuqzii/codeforces-insights/internal/handlers"
	"github.com/yuqzii/codeforces-insights/internal/performance"
	"github.com/yuqzii/codeforces-insights/internal/recommender"
	"github.com/yuqzii/codeforces-insights/internal/stats"
	"github.com/yuqzii/codeforces-insights/internal/store"
	"github.com/yuqzii/codeforces-insights/internal/virtual"
)

const (
	dbHost string = "postgres"
	dbPort uint16 = 5432

	perfJobsBuffer int = 1000
	perfWorkerCnt  int = 10
)

func main() {
	authCfg := auth.Config{
		ClientID:     requireEnv("CF_OAUTH_CLIENT_ID"),
		ClientSecret: requireEnv("CF_OAUTH_CLIENT_SECRET"),
		RedirectURI:  requireEnv("CF_OAUTH_REDIRECT_URI"),
	}
	frontendURL := strings.TrimSuffix(requireEnv("FRONTEND_URL"), "/")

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

	log.Println("Setting up virtual tracker")
	tracker := virtual.NewTracker(cfClient, cfClient, db, store)

	log.Println("Setting up API handler")

	h := handlers.New(perf, percentile, rec, tracker, db)
	authHandler := handlers.NewAuth(auth.New(authCfg, db), frontendURL)

	log.Println("Setting up server")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /performance", h.HandlePerformance)
	mux.HandleFunc("GET /percentile/{rating}", h.HandlePercentile)
	mux.HandleFunc("POST /recommend", h.HandleRecommend)
	mux.HandleFunc("GET /virtual", authHandler.RequireUser(h.HandleVirtual))
	mux.HandleFunc("POST /contests", h.HandleContests)
	authHandler.Register(mux)

	handler := handlers.WithCORS(mux)

	log.Println("Server listening on port 8080")
	log.Fatalln(http.ListenAndServe(":8080", handler))
}

func requireEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("Environment variable %s must be set", key)
	}
	return val
}
