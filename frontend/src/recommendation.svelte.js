import { getRecommendedProblems } from "./api.js";
import { RequestState } from "./request-state.svelte.js";
import { excludeSpecialContests } from "./recommendation-filter.js";

export const MIN_RATING = 800;
export const MAX_RATING = 3500;

const PROBLEM_COUNT = 6;
const CONTEST_LOOKBACK = 5;

export const problemState = new RequestState();
export const ratingRange = $state({ min: 1200, max: 1400 });

let solvedSubs;
let controller = new AbortController();

export function setMinRating(rating) {
	ratingRange.min = Math.min(Math.max(MIN_RATING, rating), ratingRange.max);
}

export function setMaxRating(rating) {
	ratingRange.max = Math.max(Math.min(MAX_RATING, rating), ratingRange.min);
}

export function setRatingRange(min, max) {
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

// Marks problems as loading until recommendProblems is called with the new user's submissions.
export function startProblems() {
	controller.abort();
	solvedSubs = undefined;
	problemState.start();
}

export function recommendProblems(solved, submissions) {
	solvedSubs = excludeSpecialContests(solved, submissions);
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
export function refreshProblems() {
	if (solvedSubs === undefined)
		return;

	controller.abort();
	controller = new AbortController();

	problemState.start();
	if (solvedSubs.length === 0) {
		problemState.succeed([]);
		return;
	}

	getRecommendedProblems(PROBLEM_COUNT, ratingRange, CONTEST_LOOKBACK, solvedSubs, controller.signal)
		.then(problems => {
			problemState.succeed(mergeProblems(problemState.data ?? [], problems));
		}).catch(err => {
			if (err.name === "AbortError") return;
			problemState.fail(err);
		});
}
