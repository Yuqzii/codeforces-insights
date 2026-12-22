package codeforces

import (
	"context"
	"errors"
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

var ErrUserNotFound = errors.New("could not find a user with that handle")

func (c *client) GetUser(ctx context.Context, handle string) (*User, error) {
	endpoint := "user.info?"
	params := url.Values{}
	params.Set("handles", handle)

	apiResp, err := fetch[[]User](ctx, c, endpoint+params.Encode(), "user")
	if err != nil {
		return nil, err
	}

	if err := apiResp.failure(); err != nil {
		return nil, err
	}

	if len(apiResp.Result) == 0 {
		return nil, ErrUserNotFound
	}

	return &apiResp.Result[0], nil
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
