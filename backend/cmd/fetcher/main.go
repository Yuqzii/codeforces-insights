package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/yuqzii/codeforces-insights/internal/codeforces"
	"github.com/yuqzii/codeforces-insights/internal/db"
	"github.com/yuqzii/codeforces-insights/internal/fetcher"
)

const (
	dbHost string = "postgres"
	dbPort uint16 = 5432
)

func main() {
	log.Println("Connecting to database...")
	dbName := os.Getenv("POSTGRES_DB")
	dbUser := os.Getenv("POSTGRES_USER")
	dbPswd := os.Getenv("POSTGRES_PASSWORD")
	db, err := db.New(context.Background(), dbHost, dbUser, dbPswd, dbName, dbPort)
	if err != nil {
		log.Fatalf("Could not connect to database: %v\n", err)
	}
	log.Println("Connected to database")
	defer db.Close()

	cfClient := codeforces.NewClient(
		http.DefaultClient,
		"https://codeforces.com/api/",
		codeforces.WithIntervals(2*time.Second, 1*time.Minute),
	)

	f := fetcher.New(cfClient, db, cfClient, db, db)

	fetchContests := flag.Bool("contests", false, "Should we fetch contests?")
	fetchProblems := flag.Bool("problems", false, "Should we fetch problems?")
	maxContestsAge := flag.Duration("maxContestAge", time.Since(time.Time{}),
		"Past what age should contests be re-fetched? Default is no maximum.")
	maxContestUpdates := flag.Int("maxContestUpdates", -1,
		"Maximum allowed contests to update. Default is no maximum")
	retryCount := flag.Int("retryCount", 5,
		"How many times should we retry fetching a contest if it gives an error?")
	contestIDToFetch := flag.Int("contestID", -1, "Fetch this specific contest. Used for debugging.")
	flag.Parse()

	if *fetchContests {
		res, err := f.RunContests(context.Background(), fetcher.ContestRunOptions{
			MaxContestAge:     *maxContestsAge,
			MaxContestUpdates: *maxContestUpdates,
			ContestID:         *contestIDToFetch,
			RetryCount:        *retryCount,
		})
		if err != nil {
			os.Exit(1)
		}
		log.Printf("Fetched %d/%d contests", res.Total-res.Failed, res.Total)
	}

	if *fetchProblems {
		log.Println("Fetching problems...")

		count, err := f.FetchProblems(context.TODO())
		if err != nil {
			log.Printf("Failed to fetch problems: %s", err)
		} else {
			log.Printf("Successfully fetched and updated %d problems\n", count)
		}
	}
}
