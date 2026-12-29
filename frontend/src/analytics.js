import { getPerformance, getRatingHistory, getSubmissions, getUserInfo } from "./api.js";
import {
	problemState,
	recommendProblems,
	setRatingRangeForUser,
	startProblems,
} from "./recommendation.svelte.js";
import {
	performanceState,
	ratingState,
	solvedStats,
	toPerformanceRequest,
} from "./chart-state.svelte.js";
import { user } from "./user.svelte.js";

export async function updateAnalytics(handle, signal) {
	user.start();
	solvedStats.start();
	ratingState.start();
	performanceState.reset();
	startProblems();

	const userInfoTask = getUserInfo(handle, signal).then(info => {
		user.succeed(info);
		setRatingRangeForUser(info.rating);
	}).catch(err => {
		if (err.name === "AbortError") throw err;
		user.fail(err);
		throw err;
	});

	const submissionTask = getSubmissions(handle, signal).then(submissions => {
		solvedStats.succeed(submissions);
		return { solved: solvedStats.data, submissions };
	}).catch(err => {
		if (err.name === "AbortError") throw err;
		solvedStats.fail(err);
		throw err;
	});

	getRatingHistory(handle, signal).then(ratings => {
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
	Promise.all([userInfoTask, submissionTask]).then(([, { solved, submissions }]) => {
		recommendProblems(solved, submissions);
	}).catch(err => {
		if (err.name === "AbortError") return;
		problemState.reset(); // Never show the previous user's problems again.
		problemState.fail(err);
	});
}
