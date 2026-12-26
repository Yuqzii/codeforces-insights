package codeforces

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnmarshalContest(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Contest
	}{
		{
			name: "no div",
			input: `{
				"id": 2067,
				"name": "Test Contest",
				"startTimeSeconds": 1770984000,
				"durationSeconds": 7200,
				"phase": "FINISHED",
				"type": "ICPC"
			}`,
			want: Contest{
				ID:        2067,
				Name:      "Test Contest",
				StartTime: time.Date(2026, time.February, 13, 12, 0, 0, 0, time.UTC),
				Duration:  7200,
				Phase:     "FINISHED",
				Type:      ContestTypeICPC,
			},
		}, {
			name: "single div",
			input: `{
				"id": 1420,
				"name": "Codeforces Round 1000 (Div. 2)"
			}`,
			want: Contest{
				ID:   1420,
				Name: "Codeforces Round 1000 (Div. 2)",
				Div:  2,
			},
		}, {
			name: "multiple divs",
			input: `{
				"id": 2069,
				"name": "Codeforces Round 1069 (Div. 1 + Div. 2)"
			}`,
			want: Contest{
				ID:   2069,
				Name: "Codeforces Round 1069 (Div. 1 + Div. 2)",
				Div:  2,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got Contest
			err := json.Unmarshal([]byte(test.input), &got)
			require.Nil(t, err)

			assert.EqualExportedValues(t, test.want, got)
		})
	}
}

func TestMergeRatingsWithStandings(t *testing.T) {
	tests := []struct {
		name      string
		ratings   []RatingChange
		standings []Contestant
		want      []Contestant
	}{
		{
			name: "missing from standings",
			ratings: []RatingChange{
				{Handle: "a", Rank: 1, OldRating: 1500, NewRating: 1550},
				{Handle: "b", Rank: 2, OldRating: 1400, NewRating: 1410},
				{Handle: "c", Rank: 3, OldRating: 0, NewRating: 350},
			},
			standings: []Contestant{
				{Rank: 1, Points: new(5.0), MemberHandles: []string{"b"}},
			},
			want: []Contestant{
				{Rank: 2, OldRating: 1400, NewRating: 1410, Points: new(5.0), MemberHandles: []string{"b"}},
				{Rank: 1, OldRating: 1500, NewRating: 1550, MemberHandles: []string{"a"}},
				{Rank: 3, OldRating: 0, NewRating: 350, MemberHandles: []string{"c"}},
			},
		}, {
			name: "unrated in standings",
			ratings: []RatingChange{
				{Handle: "b", Rank: 1, OldRating: 1400, NewRating: 1450},
			},
			standings: []Contestant{
				{Rank: 1, Points: new(6.0), MemberHandles: []string{"a"}},
				{Rank: 2, Points: new(5.0), MemberHandles: []string{"b"}},
			},
			want: []Contestant{
				{Rank: 1, OldRating: 1400, NewRating: 1450, Points: new(5.0), MemberHandles: []string{"b"}},
			},
		}, {
			name: "team uses highest rated member",
			ratings: []RatingChange{
				{Handle: "a", Rank: 1, OldRating: 1500, NewRating: 1550},
				{Handle: "b", Rank: 1, OldRating: 1900, NewRating: 1920},
			},
			standings: []Contestant{
				{Rank: 1, Points: new(5.0), MemberHandles: []string{"a", "b"}},
			},
			want: []Contestant{
				{Rank: 1, OldRating: 1900, NewRating: 1920, Points: new(5.0), MemberHandles: []string{"a", "b"}},
			},
		}, {
			name: "negative rating",
			ratings: []RatingChange{
				{Handle: "a", Rank: 1, OldRating: -30, NewRating: 20},
			},
			standings: []Contestant{
				{Rank: 1, Points: new(1.0), MemberHandles: []string{"a"}},
			},
			want: []Contestant{
				{Rank: 1, OldRating: -30, NewRating: 20, Points: new(1.0), MemberHandles: []string{"a"}},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := MergeRatingsWithStandings(test.ratings, test.standings)
			assert.Equal(t, test.want, got)
		})
	}
}
