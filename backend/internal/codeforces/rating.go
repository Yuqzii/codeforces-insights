package codeforces

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type RatingChange struct {
	ContestID   int    `json:"contestId"`
	ContestName string `json:"contestName"`
	Rank        int    `json:"rank"`
	Timestamp   int    `json:"ratingUpdateTimeSeconds"`
	OldRating   int    `json:"oldRating"`
	NewRating   int    `json:"newRating"`
	Handle      string `json:"handle"`
}

var ErrNoRating = errors.New("user does not have rating")
var ErrRatingChangesUnavailable = errors.New("rating changes are unavailable for this contest")

func (c *client) GetRatingChanges(ctx context.Context, handle string) ([]RatingChange, error) {
	endpoint := "user.rating?"
	params := url.Values{}
	params.Set("handle", handle)

	apiResp, err := fetch[[]RatingChange](ctx, c, endpoint+params.Encode(), "rating")
	if err != nil {
		return nil, err
	}

	if err := apiResp.failure(); err != nil {
		return nil, err
	}

	if len(apiResp.Result) == 0 {
		return nil, ErrNoRating
	}

	return apiResp.Result, nil
}

func (c *client) GetContestRatingChanges(ctx context.Context, id int) ([]RatingChange, error) {
	endpoint := "contest.ratingChanges?"
	params := url.Values{}
	params.Set("contestId", strconv.Itoa(id))

	apiResp, err := fetch[[]RatingChange](ctx, c, endpoint+params.Encode(), "contest rating changes")
	if err != nil {
		return nil, err
	}

	if apiResp.Status != "OK" {
		if strings.Contains(apiResp.Comment, "Rating changes are unavailable for this contest") {
			return nil, fmt.Errorf("%w: %w", ErrCodeforcesReturnedFail, ErrRatingChangesUnavailable)
		}
		return nil, apiResp.failure()
	}

	return apiResp.Result, nil
}
