import { SolvedTags, RatingHistory, } from "./charts.js";
import { getPerformance, getRatingHistory, getSubmissions, getUserInfo } from "./api.js";
import { showError, toggleContentVisibility } from "./error.js"
import { recommendProblems, markProblemsStale, clearProblemContainer, setMinRating, setMaxRating, problemContainerRoot } from "./rating-range.svelte.js";
import { solvedStats } from "./chart-state.svelte.js";
import { user } from "./user.svelte.js";
import { mount } from "svelte";
import UserInfoCard from "./components/UserInfoCard.svelte";
import SolvedRatingsCard from "./components/SolvedRatingsCard.svelte";

const toggleOtherTags = document.getElementById("toggle-other-tags");
export const solvedTags = new SolvedTags(toggleOtherTags);
export const ratingHistory = new RatingHistory();

const userInfoRoot = document.getElementById("user-info-root");
mount(UserInfoCard, { target: userInfoRoot });

const solvedRatingsRoot = document.getElementById("solved-ratings-root");
mount(SolvedRatingsCard, { target: solvedRatingsRoot });

const solvedTagsEl = document.getElementById("solved-tags");
const ratingHistoryEl = document.getElementById("rating-history");

document.addEventListener("DOMContentLoaded", () => {
	solvedTags.updateChart();
	ratingHistory.updateChart();

	toggleOtherTags.addEventListener("click", () => {
		solvedTags.toggleOther();
	});
});

export async function updateAnalytics(handle, signal) {
	// Set charts to loading
	solvedTags.loading = true;
	toggleOtherTags.style.display = "none";
	solvedTags.updateChart();

	solvedStats.loading = true;

	toggleContentVisibility(solvedTagsEl, true);
	toggleContentVisibility(ratingHistoryEl, true);

	ratingHistory.loading = true;
	ratingHistory.updateChart();
	user.loading = true;

	markProblemsStale();

	// Prevent displaying stale data.
	ratingHistory.updatePerfomanceData([]);
	ratingHistory.updateRatingData([]);
	ratingHistory.updateSolvedData([]);

	// Remove all previous error messages.
	const errorElems = document.querySelectorAll(".error-container");
	errorElems.forEach(el => {
		el.remove();
	});

	const userInfoTask = getUserInfo(handle, signal).then(info => {
		user.info = info;
		user.loading = false;

		handleUserInfo(info);
	}).catch(err => {
		if (err.name === "AbortError") throw err;
		user.error = err;
		user.loading = false;
		throw err;
	});

	const submissionTask = getSubmissions(handle, signal).then(submissions => {
		const solved = filterSolved(submissions);
		handleSolved(solved);

		return solved;
	}).catch(err => {
		if (err.name === "AbortError") throw err;
		toggleContentVisibility(solvedTagsEl, false);
		showError(err, solvedTagsEl);

		solvedStats.loading = false;
		solvedStats.error = err;

		// Show error without hiding entire chart, as the rating history fetch can still succeed.
		showError(err, ratingHistoryEl);

		throw err;
	});

	getRatingHistory(handle, signal).then(ratings => {
		handleRatingHistory(handle, ratings, signal);
	}).catch(err => {
		if (err.name === "AbortError") return;
		toggleContentVisibility(ratingHistoryEl, false);
		showError(err, ratingHistoryEl);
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

	// Get count of each tag and rating
	const tagCnt = {}, ratingCnt = {};
	const solvedTime = new Array();
	solved.forEach(sub => {
		sub.problem.tags.forEach(tag => {
			tagCnt[tag] = (tagCnt[tag] || 0) + 1;
		});

		if (sub.problem.rating != undefined) {
			ratingCnt[sub.problem.rating] = (ratingCnt[sub.problem.rating] || 0) + 1;
			solvedTime.push({ timestamp: sub.creationTimeSeconds, rating: sub.problem.rating });
		}
	});

	const sortedTagCnt = Object.entries(tagCnt)
		.sort((a, b) => b[1] - a[1]);

	updateTags(sortedTagCnt);
	updateSolvedRatings(ratingCnt);
	updateSolvedRatingsTime(solvedTime);
}

function handleRatingHistory(handle, ratings, signal) {
	updateRatingChanges(ratings);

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
		// Show error without hiding the other content, as we still have some information to display.
		showError(err, ratingHistoryEl);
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

function updateTags(tagCnts) {
	solvedTags.updateData(tagCnts);
	solvedTags.loading = false;
	toggleOtherTags.style.display = "inline";
	solvedTags.updateChart();
}

function updateSolvedRatings(ratingCnts) {
	solvedStats.ratings = ratingCnts;
	solvedStats.loading = false;
}

function updateRatingChanges(ratingChanges) {
	ratingHistory.updateRatingData(ratingChanges);
	ratingHistory.loading = false;
	ratingHistory.updateChart();
}

function updateSolvedRatingsTime(ratingsTime) {
	ratingHistory.updateSolvedData(ratingsTime);
	ratingHistory.loading = false;
	ratingHistory.updateChart();
}

function updatePerformance(performance) {
	performance.sort((a, b) => a.timestamp - b.timestamp);

	ratingHistory.updatePerfomanceData(performance);
	ratingHistory.loading = false;
	ratingHistory.updateChart();
}
