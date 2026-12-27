package codeforces

import (
	"context"
	"net/url"
)

type Submission struct {
	ID                  int     `json:"id"`
	ContestID           int     `json:"contestId"`
	Verdict             string  `json:"verdict"`
	Problem             Problem `json:"problem"`
	Author              Party   `json:"author"`
	ProgrammingLanguage string  `json:"programmingLanguage"`
	Timestamp           int     `json:"creationTimeSeconds"`
	RelativeTime        int     `json:"relativeTimeSeconds"` // Seconds since the party's start.
	PassedTestCount     int     `json:"passedTestCount"`
	Points              float32 `json:"points"` // Only set for IOI type contests.
}

type Party struct {
	ParticipantType string `json:"participantType"`
	StartTime       int    `json:"startTimeSeconds"` // When the contest started for the party.
}

func (c *client) GetSubmissions(ctx context.Context, handle string) ([]Submission, error) {
	endpoint := "user.status?"
	params := url.Values{}
	params.Set("handle", handle)
	params.Set("from", "1")           // Get submissions starting from most recent
	params.Set("count", "1000000000") // Max allowed from Codeforces

	apiResp, err := fetch[[]Submission](ctx, c, endpoint+params.Encode(), "submissions")
	if err != nil {
		return nil, err
	}

	if err := apiResp.failure(); err != nil {
		return nil, err
	}

	return apiResp.Result, nil
}
