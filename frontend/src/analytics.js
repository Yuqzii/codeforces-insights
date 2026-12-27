import { getPerformance, getRatingHistory, getSubmissions, getUserInfo } from "./api.js";
import {
	problemState,
	recommendProblems,
	resetProblems,
	setRatingRangeForUser,
	startProblems,
} from "./recommendation.svelte.js";
import {
	performanceState,
	ratingState,
	solvedStats,
	submissionState,
	toPerformanceRequest,
} from "./chart-state.svelte.js";
import { user } from "./user.svelte.js";

let controller = new AbortController();

export function resetAnalytics() {
	controller.abort();
	for (const state of [user, submissionState, solvedStats, ratingState, performanceState])
		state.reset();
	resetProblems();
}

// Loads everything about the user. Returns the requests that other data depends on,
// and the signal aborting them all.
export function updateAnalytics(handle) {
	controller.abort();
	controller = new AbortController();
	const { signal } = controller;

	user.start();
	submissionState.start();
	solvedStats.start();
	ratingState.start();
	performanceState.reset();
	startProblems();

	const userInfoTask = getUserInfo(handle, signal).then(info => {
		user.succeed(info);
		setRatingRangeForUser(info.rating);
		return info;
	}).catch(err => {
		if (err.name === "AbortError") throw err;
		user.fail(err);
		throw err;
	});

	const submissionTask = getSubmissions(handle, signal).then(submissions => {
		submissionState.succeed(submissions);
		solvedStats.succeed(submissions);
		return solvedStats.data;
	}).catch(err => {
		if (err.name === "AbortError") throw err;
		submissionState.fail(err);
		solvedStats.fail(err);
		throw err;
	});

	const ratingTask = getRatingHistory(handle, signal);
	ratingTask.then(ratings => {
		ratingState.succeed(ratings);
		performanceState.start();

		return getPerformance(handle, toPerformanceRequest(ratings), signal).then(perf => {
			performanceState.succeed(perf);
		}).catch(err => {
			if (err.name === "AbortError") return;
			performanceState.fail(err);
		});
	}).catch(err => {
		if (err.name === "AbortError") return;
		ratingState.fail(err);
	});

	// Recommend problems after we have user's rating and submissions.
	Promise.all([userInfoTask, submissionTask]).then(([, solved]) => {
		recommendProblems(solved);
	}).catch(err => {
		if (err.name === "AbortError") return;
		problemState.reset(); // Never show the previous user's problems again.
		problemState.fail(err);
	});

	return { signal, userInfoTask, submissionTask, ratingTask };
}
