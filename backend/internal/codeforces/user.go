package codeforces

import (
	"context"
	"net/url"
)

type User struct {
	Handle     string `json:"handle"`
	Rating     int    `json:"rating"`
	MaxRating  int    `json:"maxRating"`
	Rank       string `json:"rank"`
	MaxRank    string `json:"maxRank"`
	TitlePhoto string `json:"titlePhoto"`
	FirstName  string `json:"firstName,omitempty"`
	LastName   string `json:"lastName,omitempty"`
	Country    string `json:"country,omitempty"`
}

func (c *client) GetActiveUsers(ctx context.Context) ([]User, error) {
	endpoint := "user.ratedList?"
	params := url.Values{}
	params.Set("activeOnly", "true")
	params.Set("includeRetired", "false")

	apiResp, err := fetch[[]User](ctx, c, endpoint+params.Encode(), "active users")
	if err != nil {
		return nil, err
	}

	if err := apiResp.failure(); err != nil {
		return nil, err
	}

	return apiResp.Result, nil
}
