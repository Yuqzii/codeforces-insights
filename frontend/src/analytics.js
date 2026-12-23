import { SolvedTags, SolvedRatings, RatingHistory, hideLoader, showLoader, getRatingColor } from "./charts.js";
import { getPercentile, getPerformance, getRatingHistory, getSubmissions, getUserInfo } from "./api.js";
import { showError, toggleContentVisibility } from "./error.js"
import { recommendProblems, markProblemsStale, clearProblemContainer, setMinRating, setMaxRating, problemContainerRoot } from "./rating-range.svelte.js";

const toggleOtherTags = document.getElementById("toggle-other-tags");
const toggle800Probs = document.getElementById("toggle-800-rating");
export const solvedTags = new SolvedTags(toggleOtherTags);
export const solvedRatings = new SolvedRatings(toggle800Probs);
export const ratingHistory = new RatingHistory();

const userDetailsEl = document.getElementById("user-details");
const solvedTagsEl = document.getElementById("solved-tags");
const solvedRatingsEl = document.getElementById("solved-ratings");
const ratingHistoryEl = document.getElementById("rating-history");

document.addEventListener("DOMContentLoaded", () => {
	solvedTags.updateChart();
	solvedRatings.updateChart();
	ratingHistory.updateChart();

	toggleOtherTags.addEventListener("click", () => {
		solvedTags.toggleOther();
	});

	toggle800Probs.addEventListener("click", () => {
		solvedRatings.toggle800Rating();
	});
});

export async function updateAnalytics(handle, signal) {
	// Set charts to loading
	solvedTags.loading = true;
	toggleOtherTags.style.display = "none";
	solvedTags.updateChart();
	solvedRatings.loading = true;
	toggle800Probs.style.display = "none";
	solvedRatings.updateChart();

	toggleContentVisibility(solvedTagsEl, true);
	toggleContentVisibility(solvedRatingsEl, true);
	toggleContentVisibility(ratingHistoryEl, true);

	ratingHistory.loading = true;
	ratingHistory.updateChart();
	showLoader(userDetailsEl);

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
		handleUserInfo(info, signal);
		toggleContentVisibility(userDetailsEl, true);
	}).catch(err => {
		if (err.name === "AbortError") throw err;
		toggleContentVisibility(userDetailsEl, false);
		showError(err, userDetailsEl);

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
		toggleContentVisibility(solvedRatingsEl, false);
		showError(err, solvedRatingsEl);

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

function handleUserInfo(userInfo, signal) {
	const rating = document.getElementById("user-rating");
	const peakRating = document.getElementById("user-peak-rating");
	const percentileElem = document.getElementById("user-percentile");
	if (userInfo.rating != undefined) {
		getPercentile(userInfo.rating, signal).then(percentile => {
			percentileElem.textContent = `${(percentile * 100).toFixed(2)}%`;
		}).catch(err => {
			if (err.name === "AbortError") return;
			showError(err, userDetailsEl);
		});
		percentileElem.classList.add("glow-text", "weight-600");

		rating.textContent = userInfo.rating;
		rating.style.setProperty("--text-color", getRatingColor(userInfo.rating));
		rating.classList.add("glow-color", "weight-450");

		peakRating.textContent = userInfo.maxRating;
		peakRating.style.setProperty("--text-color", getRatingColor(userInfo.maxRating));
		peakRating.classList.add("glow-color", "weight-450");

		// Update rating range for recommended problems
		const maxRatingDiff = 150;
		const maxRating = Math.max(1100, userInfo.rating + maxRatingDiff); // Recommend at least [800, 1100]
		setMinRating(userInfo.rating - maxRatingDiff);
		setMaxRating(maxRating);
	} else {
		percentileElem.textContent = "-";
		percentileElem.classList.remove("glow-text", "weight-600");

		rating.textContent = "-";
		rating.classList.remove("glow-color", "weight-450");

		peakRating.textContent = "-";
		peakRating.classList.remove("glow-color", "weight-450");

		// Recommend low rated problems for user without rating.
		setMinRating(800);
		setMaxRating(1100);
	}

	hideLoader(userDetailsEl);
	document.getElementById("user-title-photo").src = userInfo.titlePhoto;
	document.getElementById("username").textContent = userInfo.handle;
	document.getElementById("username").href = "https://codeforces.com/profile/" + userInfo.handle;
	document.getElementById("user-country").textContent = userInfo.country || "-";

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
	solvedRatings.updateData(ratingCnts);
	solvedRatings.loading = false;
	toggle800Probs.style.display = "inline";
	solvedRatings.updateChart();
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
