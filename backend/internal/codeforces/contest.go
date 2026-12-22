package codeforces

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

type Contestant struct {
	Rank          int
	ContestID     int
	Penalty       int
	OldRating     int
	NewRating     int
	ID            uint64
	Points        float64
	Type          string
	MemberHandles []string
}

type Contest struct {
	ID        int       `json:"id"`
	Div       int       `db:"div"`
	Duration  int       `json:"durationSeconds"`
	StartTime time.Time `json:"startTime"`
	Name      string    `json:"name"`
	Phase     string    `json:"phase"`
}

var (
	ErrNoStandings     = errors.New("could not find standings")
	ErrContestNotFound = errors.New("contest not found")

	contestNotFoundRegex = regexp.MustCompile(`Contest with id \d+ not found`)
)

func (c *client) GetContestStandings(ctx context.Context, id int) ([]Contestant, *Contest, error) {
	endpoint := "contest.standings?"
	params := url.Values{}
	params.Set("contestId", strconv.Itoa(id))

	resChan, err := c.makeRequest(ctx, endpoint+params.Encode())
	if err != nil {
		return nil, nil, fmt.Errorf("making request: %w", err)
	}

	var r requestResult
	select {
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	case r = <-resChan:
	}

	if r.err != nil {
		return nil, nil, fmt.Errorf("getting contest standings from Codeforces: %w", r.err)
	}

	// Special apiResponse struct as the Codeforces API returns an unusual json format for this endpoint.
	type apiResponse struct {
		Status string `json:"status"`
		Result struct {
			Contestants []Contestant `json:"rows"`
			Contest     Contest      `json:"contest"`
		} `json:"result"`
		Comment string `json:"comment,omitempty"`
	}
	var apiResp apiResponse
	if err := json.Unmarshal(r.body, &apiResp); err != nil {
		return nil, nil, err
	}

	if apiResp.Status != "OK" {
		if contestNotFoundRegex.MatchString(apiResp.Comment) {
			return nil, nil, fmt.Errorf("%w: %w: %s", ErrCodeforcesReturnedFail,
				ErrContestNotFound, apiResp.Comment,
			)
		}

		return nil, nil, fmt.Errorf("%w: %s", ErrCodeforcesReturnedFail, apiResp.Comment)
	}

	return apiResp.Result.Contestants, &apiResp.Result.Contest, nil
}

func (c *client) GetContests(ctx context.Context) ([]Contest, error) {
	endpoint := "contest.list"

	resChan, err := c.makeRequest(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}

	var r requestResult
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r = <-resChan:
	}

	if r.err != nil {
		return nil, fmt.Errorf("getting contest list from Codeforces: %w", r.err)
	}

	var apiResp apiResponse[Contest]
	if err := json.Unmarshal(r.body, &apiResp); err != nil {
		return nil, err
	}

	if apiResp.Status != "OK" {
		return nil, fmt.Errorf("%w: %s", ErrCodeforcesReturnedFail, apiResp.Comment)
	}

	return apiResp.Result, nil
}

// Combines the standings with rating changes to get all rated contestants with correct ratings.
// The standings can both be missing rated contestants and include unrated ones, making the ranks
// incorrect as well. The rating changes therefore decide who is included and what rank they have.
// NOTE: Contestants missing from the standings only get the data available in the rating changes.
func MergeRatingsWithStandings(ratings []RatingChange, standings []Contestant) []Contestant {
	ratingMap := make(map[string]*RatingChange)
	for i := range ratings {
		ratingMap[ratings[i].Handle] = &ratings[i]
	}

	contestants := make([]Contestant, 0, len(ratings))
	for _, c := range standings {
		var rating *RatingChange
		for _, handle := range c.MemberHandles {
			r, ok := ratingMap[handle]
			// Use rating of party member with maximum previous rating
			if ok && (rating == nil || r.OldRating > rating.OldRating) {
				rating = r
			}
			delete(ratingMap, handle)
		}

		if rating == nil {
			continue
		}

		c.Rank = rating.Rank
		c.OldRating = rating.OldRating
		c.NewRating = rating.NewRating
		contestants = append(contestants, c)
	}

	// Add rated contestants missing from the standings
	for _, r := range ratings {
		if _, ok := ratingMap[r.Handle]; ok {
			contestants = append(contestants, Contestant{
				Rank:          r.Rank,
				OldRating:     r.OldRating,
				NewRating:     r.NewRating,
				MemberHandles: []string{r.Handle},
			})
		}
	}

	return contestants
}

func (c *Contestant) UnmarshalJSON(data []byte) error {
	type rawContestant struct {
		Rank    int     `json:"rank"`
		Points  float64 `json:"points"`
		Penalty int     `json:"penalty"`
		Party   struct {
			ParticipantID   uint64 `json:"participantId"`
			ParticipantType string `json:"participantType"`
			Members         []struct {
				Handle string `json:"handle"`
			} `json:"members"`
		} `json:"party"`
	}

	var raw rawContestant
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	c.Rank = raw.Rank
	c.Points = raw.Points
	c.Penalty = raw.Penalty
	c.ID = raw.Party.ParticipantID
	c.Type = raw.Party.ParticipantType

	for _, member := range raw.Party.Members {
		c.MemberHandles = append(c.MemberHandles, member.Handle)
	}

	return nil
}

var divRegex *regexp.Regexp = regexp.MustCompile(`Div\.?\s*(\d+)`)

func (c *Contest) UnmarshalJSON(data []byte) error {
	type rawContest struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		StartTime int64  `json:"startTimeSeconds"`
		Duration  int    `json:"durationSeconds"`
		Phase     string `json:"phase"`
	}

	var raw rawContest
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	c.ID = raw.ID
	c.Name = raw.Name
	c.StartTime = time.Unix(raw.StartTime, 0)
	c.Duration = raw.Duration
	c.Phase = raw.Phase
	c.Div = getDiv(c.Name)

	return nil
}

func getDiv(name string) (res int) {
	matches := divRegex.FindAllStringSubmatchIndex(name, -1)
	if matches == nil {
		return 0
	}

	for _, m := range matches {
		divSubstr := name[m[2]:m[3]]
		div, err := strconv.Atoi(divSubstr)
		if err != nil {
			log.Printf("Failed parsing %s to number for contest div in name %s: %v\n",
				divSubstr, name, err)
			continue
		}
		res = max(res, div)
	}

	return res
}
