import { getRecommendedProblems } from "../api.js";
import { RequestState } from "./request-state.svelte.js";

export const MIN_RATING = 800;
export const MAX_RATING = 3500;

const PROBLEM_COUNT = 6;
const CONTEST_LOOKBACK = 5;
const INPUT_WAIT = 300; // Time in ms.

export const problemState = new RequestState();
export const ratingRange = $state({ min: 1200, max: 1400 });
export const rangeReason = $state({ text: "" });

let solvedSubs;
let controller = new AbortController();
let refreshTimer;

export function setMinRating(rating) {
	ratingRange.min = Math.min(Math.max(MIN_RATING, rating), ratingRange.max);
}

export function setMaxRating(rating) {
	ratingRange.max = Math.max(Math.min(MAX_RATING, rating), ratingRange.min);
}

function setRatingRange(min, max) {
	ratingRange.min = MIN_RATING; // So the old range can't limit the new one.
	setMaxRating(max);
	setMinRating(min);
}

// Recommends problems around the user's rating, and at least [800, 1100].
export function setRatingRangeForUser(rating) {
	if (rating === undefined) {
		// Recommend low rated problems for user without rating.
		setRatingRange(800, 1100);
		return;
	}
	const maxRatingDiff = 150;
	setRatingRange(rating - maxRatingDiff, Math.max(1100, rating + maxRatingDiff));
}

export function practiceFromAnalytics({ rating, performance, solved }) {
	if (rating !== undefined && performance?.length) {
		const recent = performance.slice(-CONTEST_LOOKBACK).map(contest => contest.rating);
		const average = averageRating(recent);
		const contests = recent.length === 1 ? "contest" : "contests";
		setRatingRangeForUser(Math.round((rating + average) / 2));
		rangeReason.text = `Based on a current rating of ${rating} and an average performance of ${average} over the last ${recent.length} ${contests}.`;
	} else if (rating !== undefined) {
		setRatingRangeForUser(rating);
		rangeReason.text = `Based on a current rating of ${rating}.`;
	} else {
		setUnratedPracticeRange(solved);
	}
	refreshProblems();
}

function setUnratedPracticeRange(solved) {
	const recent = solved.map(sub => sub.problem.rating).filter(rating => rating !== undefined).slice(-20);
	if (recent.length) {
		const average = averageRating(recent);
		setRatingRange(average - 100, Math.max(1100, average + 200));
		rangeReason.text = `This handle is unrated. Recently solved problems averaged ${average}.`;
	} else {
		setRatingRangeForUser(undefined);
		rangeReason.text = "No rating or rated solves yet. Starting with 800–1100 problems.";
	}
}

function averageRating(ratings) {
	return Math.round(ratings.reduce((sum, rating) => sum + rating, 0) / ratings.length);
}

export function adjustRatingRange(debounce = false) {
	rangeReason.text = "";
	clearTimeout(refreshTimer);
	if (debounce) refreshTimer = setTimeout(refreshProblems, INPUT_WAIT);
	else refreshProblems();
}

// Marks problems as loading until recommendProblems is called with the new user's submissions.
export function startProblems() {
	clearTimeout(refreshTimer);
	controller.abort();
	solvedSubs = undefined;
	rangeReason.text = "";
	problemState.start();
}

export function resetProblems() {
	clearTimeout(refreshTimer);
	controller.abort();
	solvedSubs = undefined;
	rangeReason.text = "";
	problemState.reset();
}

export function recommendProblems(solved) {
	solvedSubs = solved;
	refreshProblems();
}

// Combines the new recommendations with the currently shown problems. The backend returns
// them in arbitrary order, so they are sorted by score first. Problems that are recommended
// again keep their position in the grid, and new problems fill the empty slots, best first.
function mergeProblems(oldProblems, newRecs) {
	const sorted = [...newRecs].sort((a, b) => b.score - a.score).map(rec => rec.problem);
	const keyOf = problem => `${problem.contestId}${problem.index}`;

	const merged = new Array(sorted.length);
	const placed = new Array(sorted.length).fill(false);

	oldProblems.forEach((problem, i) => {
		if (i >= merged.length) return;
		const j = sorted.findIndex(p => keyOf(p) === keyOf(problem));
		if (j !== -1 && !placed[j]) {
			merged[i] = sorted[j];
			placed[j] = true;
		}
	});

	const rest = sorted.filter((_, j) => !placed[j]);
	for (let i = 0; i < merged.length; i++) {
		merged[i] ??= rest.shift();
	}

	return merged.filter(Boolean);
}

// Recommends problems for the current user again, using the current rating range.
function refreshProblems() {
	clearTimeout(refreshTimer);
	if (solvedSubs === undefined) return;

	controller.abort();
	controller = new AbortController();

	problemState.start();
	getRecommendedProblems(PROBLEM_COUNT, ratingRange, CONTEST_LOOKBACK, solvedSubs, controller.signal)
		.then(problems => {
			problemState.succeed(mergeProblems(problemState.data ?? [], problems));
		}).catch(err => {
			if (err.name === "AbortError") return;
			problemState.fail(err);
		});
}
