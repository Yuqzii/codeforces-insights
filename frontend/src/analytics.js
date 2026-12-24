import { getPerformance, getRatingHistory, getSubmissions, getUserInfo } from "./api.js";
import { showError } from "./error.js"
import { recommendProblems, markProblemsStale, clearProblemContainer, setMinRating, setMaxRating, problemContainerRoot } from "./rating-range.svelte.js";
import { solvedStats, ratingState, performanceState } from "./chart-state.svelte.js";
import { user } from "./user.svelte.js";
import { mount } from "svelte";
import UserInfoCard from "./components/UserInfoCard.svelte";
import SolvedRatingsCard from "./components/SolvedRatingsCard.svelte";
import SolvedTagsCard from "./components/SolvedTagsCard.svelte";
import RatingHistoryCard from "./components/RatingHistoryCard.svelte";

const userInfoRoot = document.getElementById("user-info-root");
mount(UserInfoCard, { target: userInfoRoot });

const solvedRatingsRoot = document.getElementById("solved-ratings-root");
mount(SolvedRatingsCard, { target: solvedRatingsRoot });

const solvedTagsRoot = document.getElementById("solved-tags-root");
mount(SolvedTagsCard, { target: solvedTagsRoot });

const ratingHistoryRoot = document.getElementById("rating-history-root");
mount(RatingHistoryCard, { target: ratingHistoryRoot });

export async function updateAnalytics(handle, signal) {
	user.start();
	solvedStats.start();
	ratingState.start();
	performanceState.reset();

	markProblemsStale();

	// Remove all previous error messages.
	const errorElems = document.querySelectorAll(".error-container");
	errorElems.forEach(el => {
		el.remove();
	});

	const userInfoTask = getUserInfo(handle, signal).then(info => {
		user.succeed(info);

		handleUserInfo(info);
	}).catch(err => {
		if (err.name === "AbortError") throw err;
		user.fail(err);
		throw err;
	});

	const submissionTask = getSubmissions(handle, signal).then(submissions => {
		const solved = filterSolved(submissions);
		handleSolved(solved);

		return solved;
	}).catch(err => {
		if (err.name === "AbortError") throw err;

		solvedStats.fail(err);

		throw err;
	});

	getRatingHistory(handle, signal).then(ratings => {
		handleRatingHistory(handle, ratings, signal);
	}).catch(err => {
		if (err.name === "AbortError") return;
		ratingState.fail(err);
	});

	// Recommend problems after we have user's rating and submissions.
	Promise.all([userInfoTask, submissionTask]).then(([, solved]) => {
		recommendProblems(solved);
	}).catch(err => {
		if (err.name === "AbortError") return;
		clearProblemContainer();
		showError(err, problemContainerRoot);
	});
}

function handleSolved(solved) {
	solved.sort((a, b) => {
		return a.creationTimeSeconds - b.creationTimeSeconds;
	});

	solvedStats.succeed(solved);
}

function handleRatingHistory(handle, ratings, signal) {
	ratingState.succeed(ratings);
	performanceState.start();

	const perfRequestData = new Array();
	ratings.forEach(rating => {
		perfRequestData.push({
			contestId: rating.contestId,
			oldRating: rating.oldRating,
			rank: rating.rank,
			ratingUpdateTimeSeconds: rating.ratingUpdateTimeSeconds,
		});
	});

	getPerformance(handle, perfRequestData, signal).then(perf => {
		updatePerformance(perf)
	}).catch(err => {
		if (err.name === "AbortError") return;
		performanceState.fail(err);
	});
}

function handleUserInfo(userInfo) {
	if (userInfo.rating === undefined) {
		// Recommend low rated problems for user without rating.
		setMinRating(800);
		setMaxRating(1100);
	} else {
		const maxRatingDiff = 150;
		const maxRating = Math.max(1100, userInfo.rating + maxRatingDiff); // Recommend at least [800, 1100]
		setMinRating(userInfo.rating - maxRatingDiff);
		setMaxRating(maxRating);
	}

}

function filterSolved(submissions) {
	const solved = new Array();
	submissions.forEach(sub => {
		if (sub.verdict === "OK") {
			sub.problemId = sub.contestId + sub.problem.index;
			solved.push(sub);
		}
	});

	solved.sort((a, b) => a.problemId.localeCompare(b.problemId));
	const uniqueSolved = new Array();
	solved.forEach(sub => {
		if ((uniqueSolved.length == 0) || (sub.problemId != uniqueSolved.at(-1).problemId)) {
			uniqueSolved.push(sub)
		}
	});
	return uniqueSolved;
}

function updatePerformance(performance) {
	performance.sort((a, b) => a.timestamp - b.timestamp);

	performanceState.succeed(performance);
}
