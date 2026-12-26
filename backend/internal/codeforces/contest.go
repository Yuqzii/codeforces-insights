package codeforces

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

type ProblemResult struct {
	Points                    float64 `json:"points"`
	RejectedAttemptCount      int     `json:"rejectedAttemptCount"`
	BestSubmissionTimeSeconds int     `json:"bestSubmissionTimeSeconds"`
}

type Contestant struct {
	Rank           int
	ContestID      int
	Penalty        *int // nil if unknown.
	OldRating      int
	NewRating      int
	ID             uint64
	Points         *float64 // nil if unknown.
	Type           string
	MemberHandles  []string
	ProblemResults []ProblemResult
}

// ContestType is the scoring system used by a contest.
type ContestType string

const (
	ContestTypeCF   ContestType = "CF"
	ContestTypeICPC ContestType = "ICPC"
	ContestTypeIOI  ContestType = "IOI"
)

type Contest struct {
	ID              int
	Div             int `db:"div"`
	Duration        int
	ScoringDuration int // Duration used for CF point decay, inferred from standings.
	StartTime       time.Time
	Name            string
	Phase           string
	Type            ContestType
}

type Standings struct {
	Contestants []Contestant `json:"rows"`
	Contest     Contest      `json:"contest"`
	Problems    []Problem    `json:"problems"`
}

var (
	ErrNoStandings     = errors.New("could not find standings")
	ErrContestNotFound = errors.New("contest not found")

	contestNotFoundRegex = regexp.MustCompile(`Contest with id \d+ not found`)
)

func (c *client) GetContestStandings(ctx context.Context, id int) (*Standings, error) {
	endpoint := "contest.standings?"
	params := url.Values{}
	params.Set("contestId", strconv.Itoa(id))

	apiResp, err := fetch[Standings](ctx, c, endpoint+params.Encode(), "contest standings")
	if err != nil {
		return nil, err
	}

	if apiResp.Status != "OK" {
		if contestNotFoundRegex.MatchString(apiResp.Comment) {
			return nil, fmt.Errorf("%w: %w: %s", ErrCodeforcesReturnedFail,
				ErrContestNotFound, apiResp.Comment,
			)
		}

		return nil, apiResp.failure()
	}

	return &apiResp.Result, nil
}

func (c *client) GetContests(ctx context.Context) ([]Contest, error) {
	endpoint := "contest.list"

	apiResp, err := fetch[[]Contest](ctx, c, endpoint, "contest list")
	if err != nil {
		return nil, err
	}

	if err := apiResp.failure(); err != nil {
		return nil, err
	}

	return apiResp.Result, nil
}

// Combines the standings with rating changes to get all rated contestants with correct ratings.
// The standings can both be missing rated contestants and include unrated ones, making the ranks
// incorrect as well. The rating changes therefore decide who is included and what rank they have.
// NOTE: Contestants missing from the standings only get the data available in the rating changes,
// leaving their points and penalty as nil.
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

// Infers the contest duration in seconds used for CF problem point decay from the standings.
// Extended CF rounds often keep their original scoring clock, so durationSeconds alone can be
// too large. Returns 0 if the scoring duration cannot be inferred.
func (s *Standings) InferScoringDuration() int {
	if s.Contest.Type != "" && s.Contest.Type != ContestTypeCF {
		return 0
	}

	minDur, maxDur := 0, math.MaxInt
	found := false

	for i := range s.Contestants {
		results := s.Contestants[i].ProblemResults
		if len(results) != len(s.Problems) {
			continue
		}
		for j, pr := range results {
			lo, hi, ok := scoringDurationBounds(int(s.Problems[j].Points), pr)
			if !ok {
				continue
			}
			minDur = max(minDur, lo)
			maxDur = min(maxDur, hi)
			found = true
		}
	}

	if !found || minDur > maxDur {
		return 0
	}
	if s.Contest.Duration >= minDur && s.Contest.Duration <= maxDur {
		return s.Contest.Duration
	}
	if wholeMinute := (maxDur / 60) * 60; wholeMinute >= minDur {
		return wholeMinute
	}
	return maxDur
}

// Returns the inclusive [min, max] scoring duration in seconds consistent with a single CF
// problem result, or ok=false if the result cannot constrain it.
func scoringDurationBounds(maxPoints int, pr ProblemResult) (minDur, maxDur int, ok bool) {
	if maxPoints <= 0 || pr.Points <= 0 || pr.BestSubmissionTimeSeconds < 60 {
		return 0, 0, false
	}
	if pr.Points <= float64(maxPoints*3/10) {
		return 0, 0, false
	}

	decay := maxPoints - int(pr.Points) - 50*pr.RejectedAttemptCount
	if decay <= 0 {
		return 0, 0, false
	}

	minutes := pr.BestSubmissionTimeSeconds / 60
	// CF decay is floor(maxPoints * minutes * 7200 / (250 * D)), so:
	//   250 * D * decay <= maxPoints * minutes * 7200 < 250 * D * (decay + 1)
	scaled := int64(maxPoints) * int64(minutes) * 7200
	minDur = int(scaled/(250*int64(decay+1))) + 1
	maxDur = int(scaled / (250 * int64(decay)))
	return minDur, maxDur, minDur <= maxDur
}

func (c *Contestant) UnmarshalJSON(data []byte) error {
	type rawContestant struct {
		Rank           int             `json:"rank"`
		Points         float64         `json:"points"`
		Penalty        int             `json:"penalty"`
		ProblemResults []ProblemResult `json:"problemResults"`
		Party          struct {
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
	c.Points = &raw.Points
	c.Penalty = &raw.Penalty
	c.ID = raw.Party.ParticipantID
	c.Type = raw.Party.ParticipantType
	c.ProblemResults = raw.ProblemResults

	for _, member := range raw.Party.Members {
		c.MemberHandles = append(c.MemberHandles, member.Handle)
	}

	return nil
}

var divRegex *regexp.Regexp = regexp.MustCompile(`Div\.?\s*(\d+)`)

func (c *Contest) UnmarshalJSON(data []byte) error {
	type rawContest struct {
		ID        int         `json:"id"`
		Name      string      `json:"name"`
		StartTime int64       `json:"startTimeSeconds"`
		Duration  int         `json:"durationSeconds"`
		Phase     string      `json:"phase"`
		Type      ContestType `json:"type"`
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
	c.Type = raw.Type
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
