import { getPerformance, getRatingHistory, getSubmissions, getUserInfo } from "./api.js";
import {
	problemState,
	recommendProblems,
	resetProblems,
	setRatingRangeForUser,
	startProblems,
} from "./state/recommendation.svelte.js";
import {
	contestState,
	performanceState,
	ratingState,
	solvedStats,
	submissionState,
	toPerformanceRequest,
} from "./state/chart-state.svelte.js";
import { user } from "./state/user.svelte.js";

let controller = new AbortController();

export function resetAnalytics() {
	controller.abort();
	for (const state of [
		user, submissionState, solvedStats, ratingState, performanceState, contestState,
	])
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

	const userInfoTask = loadUserInfo(handle, signal);
	const submissionTask = loadSubmissions(handle, signal);
	const ratingTask = getRatingHistory(handle, signal);
	loadRatingsAndPerformance(handle, ratingTask, signal);
	recommendWhenLoaded(userInfoTask, submissionTask);

	return { signal, userInfoTask, submissionTask, ratingTask };
}

async function loadUserInfo(handle, signal) {
	try {
		const info = await getUserInfo(handle, signal);
		user.succeed(info);
		setRatingRangeForUser(info.rating);
		return info;
	} catch (err) {
		if (err.name !== "AbortError") user.fail(err);
		throw err;
	}
}

// Returns the solved submissions.
async function loadSubmissions(handle, signal) {
	try {
		const submissions = await getSubmissions(handle, signal);
		submissionState.succeed(submissions);
		solvedStats.succeed(submissions);
		return solvedStats.data;
	} catch (err) {
		if (err.name !== "AbortError") {
			submissionState.fail(err);
			solvedStats.fail(err);
		}
		throw err;
	}
}

async function loadRatingsAndPerformance(handle, ratingTask, signal) {
	let ratings;
	try {
		ratings = await ratingTask;
		ratingState.succeed(ratings);
	} catch (err) {
		if (err.name !== "AbortError") ratingState.fail(err);
		return;
	}

	// The performance is calculated from the ratings.
	performanceState.start();
	try {
		const performance = await getPerformance(handle, toPerformanceRequest(ratings), signal);
		performanceState.succeed(performance);
	} catch (err) {
		if (err.name !== "AbortError") performanceState.fail(err);
	}
}

// The recommendations depend on both the user's rating and submissions.
async function recommendWhenLoaded(userInfoTask, submissionTask) {
	try {
		const [, solved] = await Promise.all([userInfoTask, submissionTask]);
		recommendProblems(solved);
	} catch (err) {
		if (err.name === "AbortError") return;
		problemState.reset(); // Never show the previous user's problems again.
		problemState.fail(err);
	}
}
