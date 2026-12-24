import { getRecommendedProblems } from "./api.js";
import { RequestState } from "./request-state.svelte.js";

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

// Marks problems as loading until recommendProblems is called with the new user's submissions.
export function startProblems() {
	controller.abort();
	solvedSubs = undefined;
	problemState.start();
}

export function recommendProblems(solved) {
	solvedSubs = solved;
	refreshProblems();
}

// Recommends problems for the current user again, using the current rating range.
export function refreshProblems() {
	if (solvedSubs === undefined)
		return;

	controller.abort();
	controller = new AbortController();

	problemState.start();
	getRecommendedProblems(PROBLEM_COUNT, ratingRange, CONTEST_LOOKBACK, solvedSubs, controller.signal)
		.then(problems => {
			// Extract only the problem field, originally has both score and problem.
			problemState.succeed(problems.map(p => p.problem));
		}).catch(err => {
			if (err.name === "AbortError") return;
			problemState.fail(err);
		});
}
