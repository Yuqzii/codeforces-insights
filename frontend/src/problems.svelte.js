import { getRecommendedProblems } from "./api.js";
import { ratingRange } from "./rating-range.svelte.js";
import { RequestState } from "./request-state.svelte.js";

const PROBLEM_COUNT = 6;
const CONTEST_LOOKBACK = 5;

export const problemState = new RequestState();

let solvedSubs;
let controller = new AbortController();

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
